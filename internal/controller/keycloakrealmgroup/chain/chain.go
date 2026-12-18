package chain

import (
	"context"
	"fmt"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
)

// GroupContext holds data that is passed between chain handlers.
type GroupContext struct {
	// GroupID is the Keycloak group ID. Pre-populated from status.ID by the reconciler
	// (to support rename detection), then overwritten by CreateOrUpdateGroup handler.
	GroupID string

	// ParentGroupID is the parent group's Keycloak ID (empty if top-level).
	ParentGroupID string

	// RealmName is the Keycloak realm name.
	RealmName string

	// CreateOnly is set for the mode create-only: an existing group is not changed.
	CreateOnly bool

	// SkipRemaining stops the chain after the current handler, set when create-only found an existing group.
	SkipRemaining bool
}

// RealmGroupHandler defines the interface for chain handlers.
type RealmGroupHandler interface {
	Serve(
		ctx context.Context,
		group *keycloakApi.KeycloakRealmGroup,
		kClient *keycloakapi.KeycloakClient,
		groupCtx *GroupContext,
	) error
}

// Chain executes a sequence of RealmGroupHandler handlers.
type Chain struct {
	handlers []RealmGroupHandler
}

func (ch *Chain) Use(handlers ...RealmGroupHandler) {
	ch.handlers = append(ch.handlers, handlers...)
}

func (ch *Chain) Serve(
	ctx context.Context,
	group *keycloakApi.KeycloakRealmGroup,
	kClient *keycloakapi.KeycloakClient,
	groupCtx *GroupContext,
) error {
	log := ctrl.LoggerFrom(ctx)

	log.Info("Starting KeycloakRealmGroup chain")

	for i := 0; i < len(ch.handlers); i++ {
		h := ch.handlers[i]

		err := h.Serve(ctx, group, kClient, groupCtx)
		if err != nil {
			log.Info("KeycloakRealmGroup chain finished with error")

			return fmt.Errorf("failed to serve handler: %w", err)
		}

		if groupCtx.SkipRemaining {
			log.Info("Group exists and mode is create-only, skipping the remaining handlers")

			break
		}
	}

	log.Info("Handling of KeycloakRealmGroup has been finished")

	return nil
}

func MakeChain(k8sClient client.Client) *Chain {
	ch := &Chain{}

	ch.Use(
		NewCreateOrUpdateGroup(k8sClient),
		NewSyncRealmRoles(),
		NewSyncClientRoles(),
		NewSyncSubGroups(),
	)

	return ch
}
