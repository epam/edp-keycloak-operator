package realmbuilder

import (
	"context"
	"fmt"
	"strings"

	"k8s.io/utils/ptr"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/api/v1alpha1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
)

// flowBinding names one realm authentication flow binding and locates it in a realm representation.
type flowBinding struct {
	name  string
	field func(*keycloakapi.RealmRepresentation) **string
}

// BrowserFlowField is the name FlowBindingFieldsBoundTo reports for the browser binding.
const BrowserFlowField = "browserFlow"

// flowBindings lists the realm flow bindings in the order used for errors.
var flowBindings = []flowBinding{
	{BrowserFlowField, func(r *keycloakapi.RealmRepresentation) **string { return &r.BrowserFlow }},
	{"registrationFlow", func(r *keycloakapi.RealmRepresentation) **string { return &r.RegistrationFlow }},
	{"directGrantFlow", func(r *keycloakapi.RealmRepresentation) **string { return &r.DirectGrantFlow }},
	{"resetCredentialsFlow", func(r *keycloakapi.RealmRepresentation) **string { return &r.ResetCredentialsFlow }},
	{"clientAuthenticationFlow", func(r *keycloakapi.RealmRepresentation) **string { return &r.ClientAuthenticationFlow }},
	{"dockerAuthenticationFlow", func(r *keycloakapi.RealmRepresentation) **string { return &r.DockerAuthenticationFlow }},
	{"firstBrokerLoginFlow", func(r *keycloakapi.RealmRepresentation) **string { return &r.FirstBrokerLoginFlow }},
}

// BuildFlowBindingsFromV1 returns a representation with only the seven flow binding fields of the spec.
// Unset and empty fields stay nil.
func BuildFlowBindingsFromV1(realm *keycloakApi.KeycloakRealm) keycloakapi.RealmRepresentation {
	spec := &realm.Spec

	return keycloakapi.RealmRepresentation{
		BrowserFlow:              aliasOrNil(spec.BrowserFlow),
		RegistrationFlow:         aliasOrNil(spec.RegistrationFlow),
		DirectGrantFlow:          aliasOrNil(spec.DirectGrantFlow),
		ResetCredentialsFlow:     aliasOrNil(spec.ResetCredentialsFlow),
		ClientAuthenticationFlow: aliasOrNil(spec.ClientAuthenticationFlow),
		DockerAuthenticationFlow: aliasOrNil(spec.DockerAuthenticationFlow),
		FirstBrokerLoginFlow:     aliasOrNil(spec.FirstBrokerLoginFlow),
	}
}

// BuildFlowBindingsFromV1Alpha1 returns a representation with only the seven flow binding fields of the spec.
// Unset and empty fields stay nil.
func BuildFlowBindingsFromV1Alpha1(realm *v1alpha1.ClusterKeycloakRealm) keycloakapi.RealmRepresentation {
	flows := realm.Spec.AuthenticationFlow
	if flows == nil {
		return keycloakapi.RealmRepresentation{}
	}

	return keycloakapi.RealmRepresentation{
		BrowserFlow:              aliasOrNil(&flows.BrowserFlow),
		RegistrationFlow:         aliasOrNil(&flows.RegistrationFlow),
		DirectGrantFlow:          aliasOrNil(&flows.DirectGrantFlow),
		ResetCredentialsFlow:     aliasOrNil(&flows.ResetCredentialsFlow),
		ClientAuthenticationFlow: aliasOrNil(&flows.ClientAuthenticationFlow),
		DockerAuthenticationFlow: aliasOrNil(&flows.DockerAuthenticationFlow),
		FirstBrokerLoginFlow:     aliasOrNil(&flows.FirstBrokerLoginFlow),
	}
}

// ApplyRealmFlowBindings binds the non-nil flow binding fields of bindings in one realm PUT.
// Other fields of bindings are ignored. No flow binding set: no Keycloak call.
// A binding that already equals the realm's is skipped without a flow lookup. Every changed alias must name a
// top-level flow of the realm; otherwise nothing is written.
func ApplyRealmFlowBindings(
	ctx context.Context,
	realmName string,
	bindings keycloakapi.RealmRepresentation,
	realmClient keycloakapi.RealmClient,
) error {
	if !anyFlowBindingSet(&bindings) {
		return nil
	}

	current, _, err := realmClient.GetRealm(ctx, realmName)
	if err != nil {
		return fmt.Errorf("unable to get realm: %w", err)
	}

	if current == nil {
		return fmt.Errorf("unable to get realm: %w", keycloakapi.ErrNilRealmRepresentation)
	}

	changed := changedFlowBindings(&bindings, current)
	if len(changed) == 0 {
		return nil
	}

	flows, _, err := realmClient.GetAuthenticationFlows(ctx, realmName)
	if err != nil {
		return fmt.Errorf("unable to get authentication flows: %w", err)
	}

	topLevel := make(map[string]struct{}, len(flows))

	for i := range flows {
		if flows[i].Alias != nil {
			topLevel[*flows[i].Alias] = struct{}{}
		}
	}

	var missing []string

	for _, b := range changed {
		alias := **b.field(&bindings)
		if _, ok := topLevel[alias]; !ok {
			missing = append(missing, fmt.Sprintf("%s %q", b.name, alias))
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf(
			"top-level authentication flows %s not found in realm %q; create them with a KeycloakAuthFlow with topLevel true",
			strings.Join(missing, ", "), realmName,
		)
	}

	for _, b := range changed {
		*b.field(current) = ptr.To(**b.field(&bindings))
	}

	if _, err := realmClient.UpdateRealm(ctx, realmName, *current); err != nil {
		return fmt.Errorf("unable to update realm authentication flow bindings: %w", err)
	}

	return nil
}

// FlowBindingFieldsBoundTo returns the JSON names of the flow binding fields of rep that equal alias,
// in table order.
func FlowBindingFieldsBoundTo(rep *keycloakapi.RealmRepresentation, alias string) []string {
	if rep == nil {
		return nil
	}

	var fields []string

	for _, b := range flowBindings {
		if v := *b.field(rep); v != nil && *v == alias {
			fields = append(fields, b.name)
		}
	}

	return fields
}

func aliasOrNil(alias *string) *string {
	if alias == nil || *alias == "" {
		return nil
	}

	return ptr.To(*alias)
}

func anyFlowBindingSet(rep *keycloakapi.RealmRepresentation) bool {
	for _, b := range flowBindings {
		if v := *b.field(rep); v != nil && *v != "" {
			return true
		}
	}

	return false
}

// changedFlowBindings returns the bindings that are set in want and differ from current.
func changedFlowBindings(want, current *keycloakapi.RealmRepresentation) []flowBinding {
	var changed []flowBinding

	for _, b := range flowBindings {
		w := *b.field(want)
		if w == nil || *w == "" {
			continue
		}

		if c := *b.field(current); c == nil || *c != *w {
			changed = append(changed, b)
		}
	}

	return changed
}
