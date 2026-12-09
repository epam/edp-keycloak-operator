package chain

import (
	"context"
	"fmt"

	ctrl "sigs.k8s.io/controller-runtime"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1alpha1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/realmbuilder"
)

type AuthFlow struct {
}

func NewAuthFlow() *AuthFlow {
	return &AuthFlow{}
}

func (a AuthFlow) ServeRequest(ctx context.Context, realm *keycloakApi.ClusterKeycloakRealm, kClient *keycloakapi.KeycloakClient) error {
	log := ctrl.LoggerFrom(ctx)
	log.Info("Start configuring authentication flow")

	bindings := realmbuilder.BuildFlowBindingsFromV1Alpha1(realm)

	if err := realmbuilder.ApplyRealmFlowBindings(ctx, realm.Spec.RealmName, bindings, kClient.Realms); err != nil {
		return fmt.Errorf("setting realm authentication flows: %w", err)
	}

	log.Info("Authentication flow has been configured")

	return nil
}
