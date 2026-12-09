package chain

import (
	"context"
	"fmt"
	"strings"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/internal/controller/helper"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/objectmeta"
	"github.com/epam/edp-keycloak-operator/pkg/realmbuilder"
)

// RemoveAuthFlow handles deletion of a KeycloakAuthFlow from Keycloak.
// It ports the terminator and legacy DeleteAuthFlow + unsetBrowserFlow logic.
type RemoveAuthFlow struct {
	kClient   *keycloakapi.KeycloakClient
	k8sClient client.Client
}

func NewRemoveAuthFlow(kClient *keycloakapi.KeycloakClient, k8sClient client.Client) *RemoveAuthFlow {
	return &RemoveAuthFlow{kClient: kClient, k8sClient: k8sClient}
}

func (h *RemoveAuthFlow) Serve(ctx context.Context, flow *keycloakApi.KeycloakAuthFlow, realmName string) error {
	log := ctrl.LoggerFrom(ctx).WithValues("realm", realmName, "alias", flow.Spec.Alias)

	if objectmeta.PreserveResourcesOnDeletion(flow) {
		log.Info("PreserveResourcesOnDeletion is enabled, skipping deletion")

		return nil
	}

	if err := h.checkNoChildFlows(ctx, flow); err != nil {
		return err
	}

	if flow.Spec.ParentName != "" {
		return h.deleteChildFlow(ctx, flow, realmName)
	}

	return h.deleteTopLevelFlow(ctx, flow, realmName)
}

// checkNoChildFlows blocks deletion if any K8s KeycloakAuthFlow references this flow as parent.
func (h *RemoveAuthFlow) checkNoChildFlows(ctx context.Context, flow *keycloakApi.KeycloakAuthFlow) error {
	var list keycloakApi.KeycloakAuthFlowList
	if err := h.k8sClient.List(ctx, &list); err != nil {
		return fmt.Errorf("failed to list KeycloakAuthFlow resources: %w", err)
	}

	for i := range list.Items {
		item := &list.Items[i]

		if item.Spec.RealmRef.Name == flow.Spec.RealmRef.Name &&
			item.Spec.RealmRef.Kind == flow.Spec.RealmRef.Kind &&
			item.Spec.ParentName == flow.Spec.Alias {
			return fmt.Errorf("cannot delete flow %q: child flow %q still exists", flow.Spec.Alias, item.Spec.Alias)
		}
	}

	return nil
}

// deleteChildFlow finds the execution representing the child flow in its parent and deletes it.
func (h *RemoveAuthFlow) deleteChildFlow(ctx context.Context, flow *keycloakApi.KeycloakAuthFlow, realmName string) error {
	log := ctrl.LoggerFrom(ctx)

	execs, _, err := h.kClient.AuthFlows.GetFlowExecutions(ctx, realmName, flow.Spec.ParentName)
	if err != nil {
		if keycloakapi.IsNotFound(err) {
			log.Info("Parent flow not found, skipping child deletion")

			return nil
		}

		return fmt.Errorf("failed to get parent flow executions: %w", err)
	}

	for i := range execs {
		if execs[i].DisplayName == nil || *execs[i].DisplayName != flow.Spec.Alias {
			continue
		}

		if execs[i].Id == nil {
			return fmt.Errorf("child flow execution %q has no ID", flow.Spec.Alias)
		}

		log.Info("Deleting child flow execution", "alias", flow.Spec.Alias)

		if _, err := h.kClient.AuthFlows.DeleteExecution(ctx, realmName, *execs[i].Id); err != nil {
			if keycloakapi.IsNotFound(err) {
				log.Info("Child flow execution not found, skipping")

				return nil
			}

			return fmt.Errorf("failed to delete child flow execution: %w", err)
		}

		return nil
	}

	log.Info("Child flow not found in parent executions, skipping")

	return nil
}

// deleteTopLevelFlow refuses to delete a flow that a non-browser realm binding names, unsets the realm
// browser flow if needed, then deletes the flow.
func (h *RemoveAuthFlow) deleteTopLevelFlow(ctx context.Context, flow *keycloakApi.KeycloakAuthFlow, realmName string) error {
	log := ctrl.LoggerFrom(ctx)

	flowID := flow.Status.ID
	if flowID == "" {
		log.Info("Auth flow ID not set in status, skipping deletion")

		return nil
	}

	realm, _, err := h.kClient.Realms.GetRealm(ctx, realmName)
	if err != nil {
		return fmt.Errorf("failed to get realm: %w", err)
	}

	if realm == nil {
		return fmt.Errorf("failed to get realm: %w", keycloakapi.ErrNilRealmRepresentation)
	}

	if err := checkNotBoundByRealm(flow, realmName, realm); err != nil {
		return err
	}

	if err := h.unsetBrowserFlow(ctx, realmName, realm, flow.Spec.Alias); err != nil {
		return fmt.Errorf("failed to unset browser flow: %w", err)
	}

	log.Info("Deleting top-level auth flow", "id", flowID)

	if _, err := h.kClient.AuthFlows.DeleteAuthFlow(ctx, realmName, flowID); err != nil {
		if keycloakapi.IsNotFound(err) {
			log.Info("Auth flow not found, skipping deletion")

			return nil
		}

		return fmt.Errorf("failed to delete auth flow: %w", err)
	}

	return nil
}

// checkNotBoundByRealm fails when a realm binding other than the browser flow names the flow.
// Keycloak refuses to delete a flow in use with an HTTP 500 that names no reason.
func checkNotBoundByRealm(flow *keycloakApi.KeycloakAuthFlow, realmName string, realm *keycloakapi.RealmRepresentation) error {
	var bound []string

	for _, field := range realmbuilder.FlowBindingFieldsBoundTo(realm, flow.Spec.Alias) {
		if field != realmbuilder.BrowserFlowField {
			bound = append(bound, field)
		}
	}

	if len(bound) == 0 {
		return nil
	}

	return fmt.Errorf("cannot delete flow %q: realm %q binds it as %s; bind another flow in %s %q",
		flow.Spec.Alias, realmName, strings.Join(bound, ", "),
		helper.RealmRefKind(flow.Spec.RealmRef), flow.Spec.RealmRef.Name)
}

// unsetBrowserFlow replaces the realm browser flow with another flow if it currently
// points to the flow being deleted. Ports legacy unsetBrowserFlow from the gocloak adapter.
func (h *RemoveAuthFlow) unsetBrowserFlow(
	ctx context.Context,
	realmName string,
	realm *keycloakapi.RealmRepresentation,
	flowAlias string,
) error {
	if realm.BrowserFlow == nil || *realm.BrowserFlow != flowAlias {
		return nil
	}

	flows, _, err := h.kClient.AuthFlows.GetAuthFlows(ctx, realmName)
	if err != nil {
		return fmt.Errorf("failed to get auth flows: %w", err)
	}

	var replaceAlias string

	for i := range flows {
		if flows[i].Alias != nil && *flows[i].Alias != flowAlias {
			replaceAlias = *flows[i].Alias

			break
		}
	}

	if replaceAlias == "" {
		return fmt.Errorf("no replacement flow found for browser flow %q", flowAlias)
	}

	realm.BrowserFlow = &replaceAlias

	if _, err := h.kClient.Realms.UpdateRealm(ctx, realmName, *realm); err != nil {
		return fmt.Errorf("failed to update realm browser flow: %w", err)
	}

	return nil
}
