package chain

import (
	"context"
	"fmt"
	"slices"

	"k8s.io/utils/ptr"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
)

const passwordCredentialType = "password"

// ObserveUser reads the e-mail verification, the required actions and the password credential of the user
// from Keycloak into the status, so consumers can see whether the user has completed the account setup.
type ObserveUser struct {
	kClient *keycloakapi.KeycloakClient
}

func NewObserveUser(kClient *keycloakapi.KeycloakClient) *ObserveUser {
	return &ObserveUser{kClient: kClient}
}

func (h *ObserveUser) Serve(
	ctx context.Context,
	user *keycloakApi.KeycloakRealmUser,
	realmName string,
	userCtx *UserContext,
) error {
	kcUser, _, err := h.kClient.Users.GetUser(ctx, realmName, userCtx.UserID)
	if err != nil {
		return fmt.Errorf("unable to get user: %w", err)
	}

	credentials, _, err := h.kClient.Users.GetUserCredentials(ctx, realmName, userCtx.UserID)
	if err != nil {
		return fmt.Errorf("unable to get user credentials: %w", err)
	}

	var requiredActions []string
	if kcUser.RequiredActions != nil && len(*kcUser.RequiredActions) > 0 {
		requiredActions = slices.Sorted(slices.Values(*kcUser.RequiredActions))
	}

	user.Status.EmailVerified = ptr.Deref(kcUser.EmailVerified, false)
	user.Status.RequiredActions = requiredActions
	user.Status.HasPassword = slices.ContainsFunc(credentials, func(c keycloakapi.CredentialRepresentation) bool {
		return ptr.Deref(c.Type, "") == passwordCredentialType
	})

	return nil
}
