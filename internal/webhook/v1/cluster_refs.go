package v1

import (
	"context"
	"errors"

	k8sErrors "k8s.io/apimachinery/pkg/api/errors"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakAlpha "github.com/epam/edp-keycloak-operator/api/v1alpha1"
	"github.com/epam/edp-keycloak-operator/pkg/clusterref"
)

// admitMissingReferent admits a reference to a cluster object that does not exist, or that the operator does
// not serve in namespaced mode; the controller reports both. Any other error rejects the request.
func admitMissingReferent(err error) error {
	if k8sErrors.IsNotFound(err) || errors.Is(err, clusterref.ErrClusterModeDisabled) {
		return nil
	}

	return err
}

// checkClusterKeycloakRef rejects a reference to a ClusterKeycloak whose spec.allowedNamespaces
// does not list namespace. Other kinds are not checked.
func checkClusterKeycloakRef(ctx context.Context, refs *clusterref.Resolver, ref common.KeycloakRef, namespace string) error {
	if ref.Kind != keycloakAlpha.ClusterKeycloakKind {
		return nil
	}

	_, err := refs.ClusterKeycloak(ctx, ref.Name, namespace)

	return admitMissingReferent(err)
}

// checkClusterRealmRef rejects a reference to a ClusterKeycloakRealm whose spec.allowedNamespaces
// does not list namespace. Other kinds are not checked.
func checkClusterRealmRef(ctx context.Context, refs *clusterref.Resolver, ref common.RealmRef, namespace string) error {
	if normalizeRealmKind(ref.Kind) != keycloakAlpha.ClusterKeycloakRealmKind {
		return nil
	}

	_, err := refs.ClusterKeycloakRealm(ctx, ref.Name, namespace)

	return admitMissingReferent(err)
}

func keycloakRefChanged(oldRef, newRef common.KeycloakRef) bool {
	return oldRef.Kind != newRef.Kind || oldRef.Name != newRef.Name
}

func realmRefChanged(oldRef, newRef common.RealmRef) bool {
	return normalizeRealmKind(oldRef.Kind) != normalizeRealmKind(newRef.Kind) || oldRef.Name != newRef.Name
}
