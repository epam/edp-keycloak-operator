package chain

import (
	"context"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
)

const clientScopesSyncedMessage = "Client scopes synchronized"

type PutClientScope struct {
	kClient   *keycloakapi.KeycloakClient
	k8sClient client.Client
}

func NewPutClientScope(kClient *keycloakapi.KeycloakClient, k8sClient client.Client) *PutClientScope {
	return &PutClientScope{kClient: kClient, k8sClient: k8sClient}
}

func (h *PutClientScope) Serve(ctx context.Context, keycloakClient *keycloakApi.KeycloakClient, realmName string, clientCtx *ClientContext) error {
	defaults := keycloakClient.Spec.DefaultClientScopes
	optionals := keycloakClient.Spec.OptionalClientScopes

	if defaults == nil && optionals == nil {
		h.setCondition(ctx, keycloakClient, metav1.ConditionTrue, ReasonClientScopesSynced, clientScopesSyncedMessage)

		return nil
	}

	if err := validateClientScopes(defaults, optionals); err != nil {
		h.setCondition(ctx, keycloakClient, metav1.ConditionFalse, ReasonConfigurationError,
			fmt.Sprintf("Invalid client scopes: %s", err.Error()))

		return err
	}

	addOnly := keycloakClient.GetReconciliationStrategy() == keycloakApi.ReconciliationStrategyAddOnly

	skipped, err := h.sync(ctx, realmName, clientCtx.ClientUUID, defaults, optionals, addOnly)
	if err != nil {
		h.setCondition(ctx, keycloakClient, metav1.ConditionFalse, ReasonKeycloakAPIError,
			fmt.Sprintf("Failed to sync client scopes: %s", err.Error()))

		return fmt.Errorf("unable to sync client scopes: %w", err)
	}

	h.setCondition(ctx, keycloakClient, metav1.ConditionTrue, ReasonClientScopesSynced, skippedMessage(skipped))

	return nil
}

func (h *PutClientScope) setCondition(
	ctx context.Context,
	keycloakClient *keycloakApi.KeycloakClient,
	status metav1.ConditionStatus,
	reason, message string,
) {
	if err := SetCondition(
		ctx, h.k8sClient, keycloakClient, ConditionClientScopesSynced, status, reason, message,
	); err != nil {
		ctrl.LoggerFrom(ctx).Error(err, "Failed to set client scopes condition")
	}
}

type scopeType string

const (
	scopeTypeDefault  scopeType = "default"
	scopeTypeOptional scopeType = "optional"
)

// scopeRef is a client scope by Keycloak ID and name.
type scopeRef struct {
	id   string
	name string
}

// scopeSet holds scopes in a fixed order with an ID index.
type scopeSet struct {
	refs []scopeRef          // spec order (desired) or Keycloak response order (linked); no duplicate IDs
	ids  map[string]struct{} // IDs of refs
}

func (s *scopeSet) add(ref scopeRef) {
	if s.ids == nil {
		s.ids = make(map[string]struct{})
	}

	if _, ok := s.ids[ref.id]; ok {
		return
	}

	s.ids[ref.id] = struct{}{}
	s.refs = append(s.refs, ref)
}

func (s *scopeSet) has(id string) bool {
	_, ok := s.ids[id]

	return ok
}

// desiredClientScopes is the spec resolved to IDs. A nil field is absent in the spec: the facet is unmanaged.
type desiredClientScopes struct {
	defaults  *scopeSet
	optionals *scopeSet
}

// linkedClientScopes is the client's scopes in Keycloak, read once per reconcile.
type linkedClientScopes struct {
	defaults  scopeSet
	optionals scopeSet
}

// scopeSkip is a listed scope left linked in the other type.
type scopeSkip struct {
	name   string
	listed scopeType
	linked scopeType
}

type scopePlan struct {
	unlinkDefault  []scopeRef  // linked order
	unlinkOptional []scopeRef  // linked order
	linkDefault    []scopeRef  // spec order
	linkOptional   []scopeRef  // spec order
	skipped        []scopeSkip // default list first, each in spec order
}

// validateClientScopes rejects an empty or blank name and a name listed as both default and optional.
func validateClientScopes(defaults, optionals *[]string) error {
	seen := make(map[string]struct{})

	if defaults != nil {
		for i, name := range *defaults {
			if strings.TrimSpace(name) == "" {
				return fmt.Errorf("defaultClientScopes[%d]: client scope name must not be empty", i)
			}

			seen[name] = struct{}{}
		}
	}

	if optionals == nil {
		return nil
	}

	for i, name := range *optionals {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("optionalClientScopes[%d]: client scope name must not be empty", i)
		}

		if _, ok := seen[name]; ok {
			return fmt.Errorf(
				"client scope %q is listed in both defaultClientScopes and optionalClientScopes", name,
			)
		}
	}

	return nil
}

// resolveDesiredScopes maps names to realm scopes in spec order, dropping duplicates.
// A nil list resolves to nil: the facet is absent.
func resolveDesiredScopes(names *[]string, nameToID map[string]string, realm string) (*scopeSet, error) {
	if names == nil {
		return nil, nil
	}

	set := &scopeSet{}

	for _, name := range *names {
		id, ok := nameToID[name]
		if !ok {
			return nil, fmt.Errorf("client scope %q not found in realm %q; create it with a KeycloakClientScope", name, realm)
		}

		set.add(scopeRef{id: id, name: name})
	}

	return set, nil
}

// linkedScopeSet skips entries without ID or name.
func linkedScopeSet(scopes []keycloakapi.ClientScopeRepresentation) scopeSet {
	var set scopeSet

	for _, s := range scopes {
		if s.Id == nil || s.Name == nil {
			continue
		}

		set.add(scopeRef{id: *s.Id, name: *s.Name})
	}

	return set
}

// planClientScopes computes one two-way diff per scope type against a single snapshot.
// A type is swept only in full mode and only when its field is set.
// A listed scope linked in the other type is left there unless that type unlinks it in the same pass.
func planClientScopes(desired desiredClientScopes, linked linkedClientScopes, addOnly bool) scopePlan {
	var plan scopePlan

	plan.unlinkDefault = sweepScopes(desired.defaults, linked.defaults, addOnly)
	plan.unlinkOptional = sweepScopes(desired.optionals, linked.optionals, addOnly)

	unlinkedDefault := refSet(plan.unlinkDefault)
	unlinkedOptional := refSet(plan.unlinkOptional)

	plan.linkDefault, plan.skipped = linkScopes(
		desired.defaults, linked.defaults, linked.optionals, unlinkedOptional, scopeTypeDefault, scopeTypeOptional,
	)

	var skippedOptional []scopeSkip

	plan.linkOptional, skippedOptional = linkScopes(
		desired.optionals, linked.optionals, linked.defaults, unlinkedDefault, scopeTypeOptional, scopeTypeDefault,
	)

	plan.skipped = append(plan.skipped, skippedOptional...)

	return plan
}

func sweepScopes(desired *scopeSet, linked scopeSet, addOnly bool) []scopeRef {
	if addOnly || desired == nil {
		return nil
	}

	var out []scopeRef

	for _, ref := range linked.refs {
		if !desired.has(ref.id) {
			out = append(out, ref)
		}
	}

	return out
}

func refSet(refs []scopeRef) map[string]struct{} {
	out := make(map[string]struct{}, len(refs))

	for _, ref := range refs {
		out[ref.id] = struct{}{}
	}

	return out
}

func linkScopes(
	desired *scopeSet,
	linked, linkedOther scopeSet,
	unlinkedOther map[string]struct{},
	listed, other scopeType,
) (toLink []scopeRef, skipped []scopeSkip) {
	if desired == nil {
		return nil, nil
	}

	for _, ref := range desired.refs {
		if linked.has(ref.id) {
			continue
		}

		if _, moving := unlinkedOther[ref.id]; !moving && linkedOther.has(ref.id) {
			skipped = append(skipped, scopeSkip{name: ref.name, listed: listed, linked: other})

			continue
		}

		toLink = append(toLink, ref)
	}

	return toLink, skipped
}

func skippedMessage(skipped []scopeSkip) string {
	if len(skipped) == 0 {
		return clientScopesSyncedMessage
	}

	parts := make([]string, 0, len(skipped))

	for _, s := range skipped {
		parts = append(parts, fmt.Sprintf("%s (listed %s, linked %s)", s.name, s.listed, s.linked))
	}

	return clientScopesSyncedMessage + "; listed in another type: " + strings.Join(parts, ", ")
}

func (h *PutClientScope) sync(
	ctx context.Context,
	realmName, clientUUID string,
	defaults, optionals *[]string,
	addOnly bool,
) ([]scopeSkip, error) {
	realmScopes, _, err := h.kClient.Clients.GetRealmClientScopes(ctx, realmName)
	if err != nil {
		return nil, fmt.Errorf("error during GetRealmClientScopes: %w", err)
	}

	nameToID := make(map[string]string, len(realmScopes))

	for _, s := range realmScopes {
		if s.Name != nil && s.Id != nil {
			nameToID[*s.Name] = *s.Id
		}
	}

	var desired desiredClientScopes

	if desired.defaults, err = resolveDesiredScopes(defaults, nameToID, realmName); err != nil {
		return nil, err
	}

	if desired.optionals, err = resolveDesiredScopes(optionals, nameToID, realmName); err != nil {
		return nil, err
	}

	linkedDefaults, _, err := h.kClient.Clients.GetDefaultClientScopes(ctx, realmName, clientUUID)
	if err != nil {
		return nil, fmt.Errorf("error getting existing default scopes: %w", err)
	}

	linkedOptionals, _, err := h.kClient.Clients.GetOptionalClientScopes(ctx, realmName, clientUUID)
	if err != nil {
		return nil, fmt.Errorf("error getting existing optional scopes: %w", err)
	}

	plan := planClientScopes(desired, linkedClientScopes{
		defaults:  linkedScopeSet(linkedDefaults),
		optionals: linkedScopeSet(linkedOptionals),
	}, addOnly)

	if err := h.apply(ctx, realmName, clientUUID, plan); err != nil {
		return nil, err
	}

	return plan.skipped, nil
}

// apply runs unlinks before links: Keycloak ignores the link of a scope still linked in either type.
func (h *PutClientScope) apply(ctx context.Context, realmName, clientUUID string, plan scopePlan) error {
	for _, ref := range plan.unlinkDefault {
		if _, err := h.kClient.Clients.RemoveDefaultClientScope(ctx, realmName, clientUUID, ref.id); err != nil &&
			!keycloakapi.IsNotFound(err) {
			return fmt.Errorf("failed to unlink default client scope %q from client %q: %w", ref.name, clientUUID, err)
		}
	}

	for _, ref := range plan.unlinkOptional {
		if _, err := h.kClient.Clients.RemoveOptionalClientScope(ctx, realmName, clientUUID, ref.id); err != nil &&
			!keycloakapi.IsNotFound(err) {
			return fmt.Errorf("failed to unlink optional client scope %q from client %q: %w", ref.name, clientUUID, err)
		}
	}

	for _, ref := range plan.linkDefault {
		if _, err := h.kClient.Clients.AddDefaultClientScope(ctx, realmName, clientUUID, ref.id); err != nil {
			return fmt.Errorf("failed to link default client scope %q to client %q: %w", ref.name, clientUUID, err)
		}
	}

	for _, ref := range plan.linkOptional {
		if _, err := h.kClient.Clients.AddOptionalClientScope(ctx, realmName, clientUUID, ref.id); err != nil {
			return fmt.Errorf("failed to link optional client scope %q to client %q: %w", ref.name, clientUUID, err)
		}
	}

	return nil
}
