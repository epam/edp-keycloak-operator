package watchnamespace

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	toolscache "k8s.io/client-go/tools/cache"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
)

type stubCache struct {
	cache.Cache
	users    []keycloakApi.KeycloakRealmUser
	secrets  []corev1.Secret
	informer *stubInformer
}

func (c *stubCache) Get(_ context.Context, _ client.ObjectKey, _ client.Object, _ ...client.GetOption) error {
	return nil
}

func (c *stubCache) List(_ context.Context, list client.ObjectList, _ ...client.ListOption) error {
	switch l := list.(type) {
	case *keycloakApi.KeycloakRealmUserList:
		l.Items = append(l.Items, c.users...)
	case *corev1.SecretList:
		l.Items = append(l.Items, c.secrets...)
	}

	return nil
}

func (c *stubCache) GetInformer(
	_ context.Context,
	_ client.Object,
	_ ...cache.InformerGetOption,
) (cache.Informer, error) {
	return c.informer, nil
}

type stubInformer struct {
	cache.Informer
	handler toolscache.ResourceEventHandler
}

func (i *stubInformer) AddEventHandler(
	handler toolscache.ResourceEventHandler,
) (toolscache.ResourceEventHandlerRegistration, error) {
	i.handler = handler

	return nil, nil
}

type recordingHandler struct {
	added   []string
	deleted []string
}

func (h *recordingHandler) OnAdd(obj any, _ bool) {
	h.added = append(h.added, obj.(metav1.Object).GetNamespace())
}

func (h *recordingHandler) OnUpdate(_, _ any) {}

func (h *recordingHandler) OnDelete(obj any) {
	if tombstone, ok := obj.(toolscache.DeletedFinalStateUnknown); ok {
		obj = tombstone.Obj
	}

	h.deleted = append(h.deleted, obj.(metav1.Object).GetNamespace())
}

func newScheme(t *testing.T) *runtime.Scheme {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, keycloakApi.AddToScheme(scheme))

	return scheme
}

func user(namespace string) keycloakApi.KeycloakRealmUser {
	return keycloakApi.KeycloakRealmUser{ObjectMeta: metav1.ObjectMeta{Name: "u", Namespace: namespace}}
}

func secret(namespace string) corev1.Secret {
	return corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: "s", Namespace: namespace}}
}

func TestFilteringCache(t *testing.T) {
	t.Parallel()

	filter, err := Parse("!infra-*,!app-*")
	require.NoError(t, err)

	inner := &stubCache{
		users:    []keycloakApi.KeycloakRealmUser{user("keycloak"), user("app-tenant-a"), user("infra-tenant-a")},
		secrets:  []corev1.Secret{secret("keycloak"), secret("app-tenant-a")},
		informer: &stubInformer{},
	}
	c := NewFilteringCache(inner, filter, newScheme(t), keycloakApi.GroupVersion.Group)
	ctx := context.Background()

	t.Run("Get hides objects of other namespaces", func(t *testing.T) {
		t.Parallel()

		err := c.Get(ctx, client.ObjectKey{Namespace: "app-tenant-a", Name: "u"}, &keycloakApi.KeycloakRealmUser{})
		assert.True(t, apierrors.IsNotFound(err))

		require.NoError(t, c.Get(ctx, client.ObjectKey{Namespace: "keycloak", Name: "u"}, &keycloakApi.KeycloakRealmUser{}))
		require.NoError(t, c.Get(ctx, client.ObjectKey{Namespace: "app-tenant-a", Name: "s"}, &corev1.Secret{}))
	})

	t.Run("List drops objects of other namespaces", func(t *testing.T) {
		t.Parallel()

		users := &keycloakApi.KeycloakRealmUserList{}
		require.NoError(t, c.List(ctx, users))
		require.Len(t, users.Items, 1)
		assert.Equal(t, "keycloak", users.Items[0].Namespace)

		secrets := &corev1.SecretList{}
		require.NoError(t, c.List(ctx, secrets))
		assert.Len(t, secrets.Items, 2, "other API groups are not filtered")
	})

	t.Run("informer events of other namespaces are dropped", func(t *testing.T) {
		t.Parallel()

		informer, err := c.GetInformer(ctx, &keycloakApi.KeycloakRealmUser{})
		require.NoError(t, err)

		recorder := &recordingHandler{}
		_, err = informer.AddEventHandler(recorder)
		require.NoError(t, err)

		ownUser, foreignUser := user("keycloak"), user("infra-tenant-a")
		inner.informer.handler.OnAdd(&ownUser, false)
		inner.informer.handler.OnAdd(&foreignUser, false)
		inner.informer.handler.OnDelete(toolscache.DeletedFinalStateUnknown{Obj: &foreignUser})
		inner.informer.handler.OnDelete(toolscache.DeletedFinalStateUnknown{Obj: &ownUser})

		assert.Equal(t, []string{"keycloak"}, recorder.added)
		assert.Equal(t, []string{"keycloak"}, recorder.deleted)
	})
}

func TestCacheOptions(t *testing.T) {
	t.Parallel()

	scheme := newScheme(t)

	for _, tt := range []struct {
		value      string
		namespaces []string
		wrapped    bool
	}{
		{value: "", namespaces: []string{cache.AllNamespaces}},
		{value: "keycloak,infra-shared", namespaces: []string{"keycloak", "infra-shared"}},
		{value: "infra-*,app-*", namespaces: []string{cache.AllNamespaces}, wrapped: true},
		{value: "!infra-*,!app-*", namespaces: []string{cache.AllNamespaces}, wrapped: true},
	} {
		filter, err := Parse(tt.value)
		require.NoError(t, err)

		opts, newCache := filter.CacheOptions(scheme, keycloakApi.GroupVersion.Group)

		got := make([]string, 0, len(opts.DefaultNamespaces))
		for ns := range opts.DefaultNamespaces {
			got = append(got, ns)
		}

		assert.ElementsMatch(t, tt.namespaces, got, tt.value)
		assert.Equal(t, tt.wrapped, newCache != nil, tt.value)
	}
}
