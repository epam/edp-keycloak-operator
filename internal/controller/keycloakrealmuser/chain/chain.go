package chain

import (
	"context"
	"fmt"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/objectmeta"
)

// UserContext holds data that is passed between chain handlers.
type UserContext struct {
	// UserID is the Keycloak user ID, set by CreateOrUpdateUser handler.
	UserID string

	// CreateOnly is set by the edp.epam.com/management-mode annotation: an existing user is not updated, and its
	// roles, groups and identity provider links are only added, never removed.
	CreateOnly bool

	// Existed tells that the user already existed in Keycloak before this reconcile.
	Existed bool
}

// addOnly tells whether memberships and links are only added, never removed.
func (c *UserContext) addOnly(user *keycloakApi.KeycloakRealmUser) bool {
	return user.IsReconciliationStrategyAddOnly() || (c != nil && c.CreateOnly)
}

// keepExisting tells whether the handler must leave an existing user unchanged.
func (c *UserContext) keepExisting() bool {
	return c != nil && c.CreateOnly && c.Existed
}

type RealmUserHandler interface {
	Serve(
		ctx context.Context,
		user *keycloakApi.KeycloakRealmUser,
		realmName string,
		userCtx *UserContext,
	) error
}

type Chain struct {
	handlers []RealmUserHandler
}

func (ch *Chain) Use(handlers ...RealmUserHandler) {
	ch.handlers = append(ch.handlers, handlers...)
}

func (ch *Chain) Serve(
	ctx context.Context,
	user *keycloakApi.KeycloakRealmUser,
	realmName string,
) error {
	log := ctrl.LoggerFrom(ctx)

	log.Info("Starting KeycloakRealmUser chain")

	userCtx := &UserContext{CreateOnly: objectmeta.IsCreateOnly(user)}

	for i := 0; i < len(ch.handlers); i++ {
		h := ch.handlers[i]

		err := h.Serve(ctx, user, realmName, userCtx)
		if err != nil {
			log.Info("KeycloakRealmUser chain finished with error")

			return fmt.Errorf("failed to serve handler: %w", err)
		}
	}

	log.Info("Handling of KeycloakRealmUser has been finished")

	return nil
}

func MakeChain(
	k8sClient client.Client,
	kClient *keycloakapi.KeycloakClient,
) *Chain {
	ch := &Chain{}

	ch.Use(
		NewCreateOrUpdateUser(k8sClient, kClient),
		NewSetUserPassword(k8sClient, kClient),
		NewSyncUserRoles(kClient),
		NewSyncUserGroups(kClient),
		NewSyncUserIdentityProviders(kClient),
		NewVerifyUserAttributes(kClient),
		NewCleanupResource(k8sClient),
	)

	return ch
}
