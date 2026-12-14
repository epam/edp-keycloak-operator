package watchnamespace

import (
	"context"
	"fmt"
	"strings"
	"time"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/rest"
	toolscache "k8s.io/client-go/tools/cache"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/apiutil"
)

// CacheOptions returns the manager cache options. A list of names uses a namespaced cache. Patterns and exclusions
// use a cluster-wide cache that hides objects of the given API groups outside the watched namespaces.
func (f *Filter) CacheOptions(scheme *runtime.Scheme, groups ...string) (cache.Options, cache.NewCacheFunc) {
	if names := f.Namespaces(); names != nil {
		namespaces := make(map[string]cache.Config, len(names))
		for _, name := range names {
			namespaces[name] = cache.Config{}
		}

		return cache.Options{DefaultNamespaces: namespaces}, nil
	}

	opts := cache.Options{DefaultNamespaces: map[string]cache.Config{cache.AllNamespaces: {}}}
	if f.All() {
		return opts, nil
	}

	return opts, func(config *rest.Config, opts cache.Options) (cache.Cache, error) {
		inner, err := cache.New(config, opts)
		if err != nil {
			return nil, err
		}

		return NewFilteringCache(inner, f, scheme, groups...), nil
	}
}

// NewFilteringCache hides namespaced objects of the given API groups that the filter does not match.
func NewFilteringCache(inner cache.Cache, filter *Filter, scheme *runtime.Scheme, groups ...string) cache.Cache {
	set := make(map[string]struct{}, len(groups))
	for _, group := range groups {
		set[group] = struct{}{}
	}

	return &filteringCache{Cache: inner, filter: filter, scheme: scheme, groups: set}
}

type filteringCache struct {
	cache.Cache
	filter *Filter
	scheme *runtime.Scheme
	groups map[string]struct{}
}

func (c *filteringCache) filtered(obj runtime.Object) (schema.GroupVersionKind, bool) {
	gvk, err := apiutil.GVKForObject(obj, c.scheme)
	if err != nil {
		return gvk, false
	}

	_, ok := c.groups[gvk.Group]

	return gvk, ok
}

func (c *filteringCache) Get(
	ctx context.Context,
	key client.ObjectKey,
	obj client.Object,
	opts ...client.GetOption,
) error {
	if gvk, ok := c.filtered(obj); ok && !c.filter.Match(key.Namespace) {
		return apierrors.NewNotFound(schema.GroupResource{Group: gvk.Group, Resource: strings.ToLower(gvk.Kind)}, key.Name)
	}

	return c.Cache.Get(ctx, key, obj, opts...)
}

func (c *filteringCache) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	if err := c.Cache.List(ctx, list, opts...); err != nil {
		return err
	}

	if _, ok := c.filtered(list); !ok {
		return nil
	}

	items, err := meta.ExtractList(list)
	if err != nil {
		return fmt.Errorf("unable to filter %T by namespace: %w", list, err)
	}

	kept := make([]runtime.Object, 0, len(items))

	for _, item := range items {
		if obj, ok := item.(metav1.Object); ok && !c.filter.Match(obj.GetNamespace()) {
			continue
		}

		kept = append(kept, item)
	}

	if len(kept) == len(items) {
		return nil
	}

	if err := meta.SetList(list, kept); err != nil {
		return fmt.Errorf("unable to filter %T by namespace: %w", list, err)
	}

	return nil
}

func (c *filteringCache) GetInformer(
	ctx context.Context,
	obj client.Object,
	opts ...cache.InformerGetOption,
) (cache.Informer, error) {
	informer, err := c.Cache.GetInformer(ctx, obj, opts...)
	if err != nil {
		return nil, err
	}

	if _, ok := c.filtered(obj); !ok {
		return informer, nil
	}

	return &filteringInformer{Informer: informer, filter: c.filter}, nil
}

func (c *filteringCache) GetInformerForKind(
	ctx context.Context,
	gvk schema.GroupVersionKind,
	opts ...cache.InformerGetOption,
) (cache.Informer, error) {
	informer, err := c.Cache.GetInformerForKind(ctx, gvk, opts...)
	if err != nil {
		return nil, err
	}

	if _, ok := c.groups[gvk.Group]; !ok {
		return informer, nil
	}

	return &filteringInformer{Informer: informer, filter: c.filter}, nil
}

type filteringInformer struct {
	cache.Informer
	filter *Filter
}

func (i *filteringInformer) AddEventHandler(
	handler toolscache.ResourceEventHandler,
) (toolscache.ResourceEventHandlerRegistration, error) {
	return i.Informer.AddEventHandler(i.wrap(handler))
}

func (i *filteringInformer) AddEventHandlerWithResyncPeriod(
	handler toolscache.ResourceEventHandler,
	resyncPeriod time.Duration,
) (toolscache.ResourceEventHandlerRegistration, error) {
	return i.Informer.AddEventHandlerWithResyncPeriod(i.wrap(handler), resyncPeriod)
}

func (i *filteringInformer) AddEventHandlerWithOptions(
	handler toolscache.ResourceEventHandler,
	options toolscache.HandlerOptions,
) (toolscache.ResourceEventHandlerRegistration, error) {
	return i.Informer.AddEventHandlerWithOptions(i.wrap(handler), options)
}

func (i *filteringInformer) wrap(handler toolscache.ResourceEventHandler) toolscache.ResourceEventHandler {
	return toolscache.FilteringResourceEventHandler{FilterFunc: i.match, Handler: handler}
}

func (i *filteringInformer) match(obj any) bool {
	if tombstone, ok := obj.(toolscache.DeletedFinalStateUnknown); ok {
		obj = tombstone.Obj
	}

	o, ok := obj.(metav1.Object)
	if !ok {
		return true
	}

	return i.filter.Match(o.GetNamespace())
}
