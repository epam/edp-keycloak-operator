// Package clusterref resolves a ClusterKeycloak or ClusterKeycloakRealm for a namespaced referrer and
// enforces the spec.allowedNamespaces of the cluster object.
//
// Cluster-scoped referrers (a ClusterKeycloakRealm that references its ClusterKeycloak) do not use it.
// Reads go through the injected reader; pass an uncached reader to read the current list.
//
// Cluster mode is off by default: every lookup is denied before any read. Enable it with EnableClusterMode
// when the operator reconciles cluster-wide.
package clusterref

import (
	"context"
	"errors"
	"fmt"

	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	keycloakAlpha "github.com/epam/edp-keycloak-operator/api/v1alpha1"
)

// ErrNamespaceNotAllowed is wrapped by the error returned for a namespace outside spec.allowedNamespaces.
var ErrNamespaceNotAllowed = errors.New("namespace not allowed")

// ErrResolverRequired is returned by wiring that received a nil Resolver.
var ErrResolverRequired = errors.New("cluster reference resolver is required")

// ErrClusterModeDisabled is wrapped by the error returned when the operator runs without cluster reconciliation.
var ErrClusterModeDisabled = errors.New("cluster reconciliation is disabled")

// Resolver reads cluster kinds and checks the referrer namespace against their spec.allowedNamespaces.
type Resolver struct {
	client            client.Reader
	operatorNamespace string
	clusterMode       bool
}

// Option configures a Resolver.
type Option func(*Resolver)

// EnableClusterMode serves cluster kinds to namespaced referrers. Default: off; every lookup is denied.
func EnableClusterMode(enabled bool) Option {
	return func(r *Resolver) {
		r.clusterMode = enabled
	}
}

// New returns a Resolver. An unset spec.allowedNamespaces allows operatorNamespace only.
func New(c client.Reader, operatorNamespace string, opts ...Option) *Resolver {
	r := &Resolver{client: c, operatorNamespace: operatorNamespace}

	for _, opt := range opts {
		opt(r)
	}

	return r
}

func (r *Resolver) requireClusterMode(kind, name string) error {
	if r.clusterMode {
		return nil
	}

	return fmt.Errorf(
		"%w: %s %q is not served: the operator watches a list of namespaces (WATCH_NAMESPACE names them)",
		ErrClusterModeDisabled, kind, name,
	)
}

// ClusterKeycloak returns the named ClusterKeycloak when referrerNamespace is allowed.
// With cluster mode off it returns an error wrapping ErrClusterModeDisabled before any read.
// A read error wraps the client error, so apierrors.IsNotFound still matches.
// A denial wraps ErrNamespaceNotAllowed; an empty referrerNamespace is always denied.
func (r *Resolver) ClusterKeycloak(
	ctx context.Context,
	name, referrerNamespace string,
) (*keycloakAlpha.ClusterKeycloak, error) {
	if err := r.requireClusterMode(keycloakAlpha.ClusterKeycloakKind, name); err != nil {
		return nil, err
	}

	kc := &keycloakAlpha.ClusterKeycloak{}
	if err := r.client.Get(ctx, types.NamespacedName{Name: name}, kc); err != nil {
		return nil, fmt.Errorf("unable to get %s %q: %w", keycloakAlpha.ClusterKeycloakKind, name, err)
	}

	if !kc.AllowsNamespace(referrerNamespace, r.operatorNamespace) {
		return nil, denied(keycloakAlpha.ClusterKeycloakKind, name, referrerNamespace, kc.Spec.AllowedNamespaces == nil)
	}

	return kc, nil
}

// ClusterKeycloakRealm returns the named ClusterKeycloakRealm when referrerNamespace is allowed.
// With cluster mode off it returns an error wrapping ErrClusterModeDisabled before any read.
// A read error wraps the client error, so apierrors.IsNotFound still matches.
// A denial wraps ErrNamespaceNotAllowed; an empty referrerNamespace is always denied.
func (r *Resolver) ClusterKeycloakRealm(
	ctx context.Context,
	name, referrerNamespace string,
) (*keycloakAlpha.ClusterKeycloakRealm, error) {
	if err := r.requireClusterMode(keycloakAlpha.ClusterKeycloakRealmKind, name); err != nil {
		return nil, err
	}

	realm := &keycloakAlpha.ClusterKeycloakRealm{}
	if err := r.client.Get(ctx, types.NamespacedName{Name: name}, realm); err != nil {
		return nil, fmt.Errorf("unable to get %s %q: %w", keycloakAlpha.ClusterKeycloakRealmKind, name, err)
	}

	if !realm.AllowsNamespace(referrerNamespace, r.operatorNamespace) {
		return nil, denied(
			keycloakAlpha.ClusterKeycloakRealmKind, name, referrerNamespace, realm.Spec.AllowedNamespaces == nil,
		)
	}

	return realm, nil
}

func denied(kind, name, namespace string, listUnset bool) error {
	if listUnset {
		return fmt.Errorf(
			"%w: %s %q has spec.allowedNamespaces unset, which allows only the operator namespace; "+
				"namespace %q is not allowed",
			ErrNamespaceNotAllowed, kind, name, namespace,
		)
	}

	return fmt.Errorf(
		"%w: %s %q does not list namespace %q in spec.allowedNamespaces",
		ErrNamespaceNotAllowed, kind, name, namespace,
	)
}
