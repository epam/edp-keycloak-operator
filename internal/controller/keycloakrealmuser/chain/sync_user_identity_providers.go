package chain

import (
	"context"
	"fmt"
	"slices"

	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
)

type SyncUserIdentityProviders struct {
	kClient *keycloakapi.KeycloakClient
}

func NewSyncUserIdentityProviders(kClient *keycloakapi.KeycloakClient) *SyncUserIdentityProviders {
	return &SyncUserIdentityProviders{kClient: kClient}
}

func (h *SyncUserIdentityProviders) Serve(
	ctx context.Context,
	user *keycloakApi.KeycloakRealmUser,
	realmName string,
	userCtx *UserContext,
) error {
	if user.Spec.IdentityProviders == nil {
		return nil
	}

	log := ctrl.LoggerFrom(ctx)
	log.Info("Syncing user identity providers")

	providers := *user.Spec.IdentityProviders

	if len(providers) == 0 && user.IsReconciliationStrategyAddOnly() {
		log.Info("No identity providers specified (add-only), skipping")
		return nil
	}

	existing, _, err := h.kClient.Users.GetUserFederatedIdentities(ctx, realmName, userCtx.UserID)
	if err != nil {
		return fmt.Errorf("unable to get user federated identities: %w", err)
	}

	existingByAlias := make(map[string]struct{}, len(existing))

	for _, id := range existing {
		if id.IdentityProvider != nil {
			existingByAlias[*id.IdentityProvider] = struct{}{}
		}
	}

	// Add missing providers
	for _, provider := range providers {
		if _, exists := existingByAlias[provider]; exists {
			continue
		}

		// Check the identity provider exists in Keycloak before linking
		if _, _, err := h.kClient.IdentityProviders.GetIdentityProvider(ctx, realmName, provider); err != nil {
			if keycloakapi.IsNotFound(err) {
				return fmt.Errorf("identity provider %q does not exist", provider)
			}

			return fmt.Errorf("unable to check if identity provider %q exists: %w", provider, err)
		}

		_, err := h.kClient.Users.CreateUserFederatedIdentity(
			ctx,
			realmName,
			userCtx.UserID,
			provider,
			keycloakapi.FederatedIdentityRepresentation{
				IdentityProvider: ptr.To(provider),
				UserId:           ptr.To(userCtx.UserID),
				UserName:         ptr.To(user.Spec.Username),
			},
		)
		if err != nil {
			return fmt.Errorf("unable to add user to identity provider %q: %w", provider, err)
		}
	}

	if user.IsReconciliationStrategyAddOnly() {
		log.Info("User identity providers synced successfully (add-only)")
		return nil
	}

	// Remove providers no longer desired
	for alias := range existingByAlias {
		if !slices.Contains(providers, alias) {
			if _, err := h.kClient.Users.DeleteUserFederatedIdentity(ctx, realmName, userCtx.UserID, alias); err != nil {
				return fmt.Errorf("unable to remove user from identity provider %q: %w", alias, err)
			}
		}
	}

	log.Info("User identity providers synced successfully")

	return nil
}
