package chain

import (
	"context"
	"fmt"
	"maps"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/internal/controller/helper"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/maputil"
)

type PutProtocolMappers struct {
	kClient   *keycloakapi.KeycloakClient
	k8sClient client.Client
}

func NewPutProtocolMappers(kClient *keycloakapi.KeycloakClient, k8sClient client.Client) *PutProtocolMappers {
	return &PutProtocolMappers{kClient: kClient, k8sClient: k8sClient}
}

func (h *PutProtocolMappers) Serve(ctx context.Context, keycloakClient *keycloakApi.KeycloakClient, realmName string, clientCtx *ClientContext) error {
	if err := h.putProtocolMappers(ctx, keycloakClient, realmName, clientCtx.ClientUUID); err != nil {
		h.setFailureCondition(ctx, keycloakClient, fmt.Sprintf("Failed to sync protocol mappers: %s", err.Error()))

		return fmt.Errorf("unable to put protocol mappers: %w", err)
	}

	h.setSuccessCondition(ctx, keycloakClient, "Protocol mappers synchronized")

	return nil
}

func (h *PutProtocolMappers) setFailureCondition(ctx context.Context, keycloakClient *keycloakApi.KeycloakClient, message string) {
	log := ctrl.LoggerFrom(ctx)

	if err := SetCondition(
		ctx, h.k8sClient, keycloakClient,
		ConditionProtocolMappersSynced,
		metav1.ConditionFalse,
		ReasonKeycloakAPIError,
		message,
	); err != nil {
		log.Error(err, "Failed to set failure condition")
	}
}

func (h *PutProtocolMappers) setSuccessCondition(ctx context.Context, keycloakClient *keycloakApi.KeycloakClient, message string) {
	log := ctrl.LoggerFrom(ctx)

	if err := SetCondition(
		ctx, h.k8sClient, keycloakClient,
		ConditionProtocolMappersSynced,
		metav1.ConditionTrue,
		ReasonProtocolMappersSynced,
		message,
	); err != nil {
		log.Error(err, "Failed to set success condition")
	}
}

func (h *PutProtocolMappers) putProtocolMappers(ctx context.Context, keycloakClient *keycloakApi.KeycloakClient, realmName, clientUUID string) error {
	log := ctrl.LoggerFrom(ctx)

	// nil: field omitted, not managed. Empty non-nil: managed; unlisted mappers are removed unless addOnly.
	if keycloakClient.Spec.ProtocolMappers == nil {
		log.Info("Protocol mappers are not managed by the resource, skipping")

		return nil
	}

	addOnly := keycloakClient.GetReconciliationStrategy() == keycloakApi.ReconciliationStrategyAddOnly

	// Get existing protocol mappers
	existingMappers, _, err := h.kClient.Clients.GetClientProtocolMappers(ctx, realmName, clientUUID)
	if err != nil {
		return fmt.Errorf("unable to get existing protocol mappers: %w", err)
	}

	existingMapperMap := maputil.SliceToMapSelf(existingMappers, func(m keycloakapi.ProtocolMapperRepresentation) (string, bool) {
		return *m.Name, m.Name != nil
	})

	// Build desired mappers
	desiredMappers := make(map[string]keycloakapi.ProtocolMapperRepresentation, len(*keycloakClient.Spec.ProtocolMappers))

	for _, mapper := range *keycloakClient.Spec.ProtocolMappers {
		configCopy := make(map[string]string, len(mapper.Config))
		maps.Copy(configCopy, mapper.Config)

		desiredMappers[mapper.Name] = keycloakapi.ProtocolMapperRepresentation{
			Name:           ptr.To(mapper.Name),
			Protocol:       ptr.To(mapper.Protocol),
			ProtocolMapper: ptr.To(mapper.ProtocolMapper),
			Config:         &configCopy,
		}
	}

	forceUpdate := helper.SpecChanged(keycloakClient.Generation, keycloakClient.Status.ObservedGeneration)

	for name, desired := range desiredMappers {
		existing, exists := existingMapperMap[name]
		if !exists {
			if _, err := h.kClient.Clients.CreateClientProtocolMapper(ctx, realmName, clientUUID, desired); err != nil {
				return fmt.Errorf("unable to create protocol mapper %s: %w", name, err)
			}

			continue
		}

		delete(existingMapperMap, name)

		if existing.Id == nil || (!forceUpdate && protocolMapperMatches(existing, desired)) {
			continue
		}

		desired.Id = existing.Id

		if _, err := h.kClient.Clients.UpdateClientProtocolMapper(ctx, realmName, clientUUID, *existing.Id, desired); err != nil {
			return fmt.Errorf("unable to update protocol mapper %s: %w", name, err)
		}
	}

	// Delete removed mappers (unless addOnly)
	if !addOnly {
		for name, mapper := range existingMapperMap {
			if mapper.Id != nil {
				if _, err := h.kClient.Clients.DeleteClientProtocolMapper(ctx, realmName, clientUUID, *mapper.Id); err != nil {
					if !keycloakapi.IsNotFound(err) {
						return fmt.Errorf("unable to delete protocol mapper %s: %w", name, err)
					}
				}
			}
		}
	}

	return nil
}

// protocolMapperMatches compares the spec-declared fields; extra live config keys are ignored.
// Keycloak does not change `protocol` on update: a `protocol` mismatch is written on every reconcile.
func protocolMapperMatches(existing, desired keycloakapi.ProtocolMapperRepresentation) bool {
	return ptr.Deref(existing.Protocol, "") == ptr.Deref(desired.Protocol, "") &&
		ptr.Deref(existing.ProtocolMapper, "") == ptr.Deref(desired.ProtocolMapper, "") &&
		mapperConfigMatches(ptr.Deref(existing.Config, nil), ptr.Deref(desired.Config, nil))
}

// mapperConfigMatches reports whether every desired key is in existing with the same value.
// A desired "" also matches an absent key: Keycloak drops "" config values on write; " " is stored.
func mapperConfigMatches(existing, desired map[string]string) bool {
	filtered := make(map[string]string, len(desired))

	for k, v := range desired {
		if _, ok := existing[k]; !ok && v == "" {
			continue
		}

		filtered[k] = v
	}

	return maputil.ContainsSubset(existing, filtered)
}
