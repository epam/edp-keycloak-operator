package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/epam/edp-keycloak-operator/api/common"
)

// KeycloakAuthFlowSpec defines the desired state of KeycloakAuthFlow.
type KeycloakAuthFlowSpec struct {
	// RealmRef is reference to Realm custom resource.
	// +required
	RealmRef common.RealmRef `json:"realmRef"`

	// Alias is display name for authentication flow.
	Alias string `json:"alias"`

	// Description is description for authentication flow.
	// +optional
	Description string `json:"description,omitempty"`

	// ProviderID for root auth flow and provider for child auth flows.
	ProviderID string `json:"providerId"`

	// TopLevel is true if this is root auth flow.
	TopLevel bool `json:"topLevel"`

	// BuiltIn is true if this is built-in auth flow.
	BuiltIn bool `json:"builtIn"`

	// AuthenticationExecutions is list of authentication executions for this auth flow.
	// +nullable
	// +optional
	AuthenticationExecutions []AuthenticationExecution `json:"authenticationExecutions,omitempty"`

	// ParentName is name of parent auth flow.
	// +optional
	ParentName string `json:"parentName,omitempty"`

	// ChildType is type for auth flow if it has a parent, available options: basic-flow, form-flow
	// +optional
	ChildType string `json:"childType,omitempty"`

	// ChildRequirement is requirement for child execution. Available options: REQUIRED, ALTERNATIVE, DISABLED, CONDITIONAL.
	// +optional
	ChildRequirement string `json:"childRequirement,omitempty"`
}

// AuthenticationExecution defines keycloak authentication execution.
type AuthenticationExecution struct {
	// Authenticator is name of authenticator.
	// +optional
	Authenticator string `json:"authenticator,omitempty"`

	// AuthenticatorConfig is configuration for authenticator.
	// +nullable
	// +optional
	AuthenticatorConfig *AuthenticatorConfig `json:"authenticatorConfig,omitempty"`

	// AuthenticatorFlow is true if this is auth flow.
	// +optional
	AuthenticatorFlow bool `json:"authenticatorFlow,omitempty"`

	// Priority is priority for this execution. Lower values have higher priority.
	// +optional
	Priority int `json:"priority,omitempty"`

	// Requirement is requirement for this execution. Available options: REQUIRED, ALTERNATIVE, DISABLED, CONDITIONAL.
	// +optional
	Requirement string `json:"requirement,omitempty"`

	// Alias is display name for this execution.
	// +optional
	Alias string `json:"alias,omitempty"`
}

type AuthenticatorConfig struct {
	// Alias is display name for authenticator config.
	// +optional
	Alias string `json:"alias,omitempty"`

	// Config is configuration for authenticator.
	// Any value can be a reference to k8s secret, in this case value should be in format $secretName:secretKey.
	// A value starting with $ (other than ${) is always parsed as a reference.
	// Under enforceDestinationAllowlist a reference is accepted only in a credential key.
	// +optional
	// +nullable.
	// +kubebuilder:example={"site.key": "site-key", "secret.key": "$recaptcha-secret:secretKey"}
	Config map[string]string `json:"config,omitempty"`
}

// KeycloakAuthFlowStatus defines the observed state of KeycloakAuthFlow.
type KeycloakAuthFlowStatus struct {
	// +optional
	Value string `json:"value,omitempty"`

	// ID is the Keycloak internal ID of the auth flow.
	// +optional
	ID string `json:"id,omitempty"`

	// ObservedGeneration is the generation last successfully reconciled to Keycloak.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// ConfigSecretsHash is a hash of referenced secret versions from the last successful authenticator config sync; it contains no secret-derived data.
	// +optional
	ConfigSecretsHash string `json:"configSecretsHash,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.value",description="Reconciliation status"

// KeycloakAuthFlow is the Schema for the keycloak authentication flow API.
type KeycloakAuthFlow struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KeycloakAuthFlowSpec   `json:"spec,omitempty"`
	Status KeycloakAuthFlowStatus `json:"status,omitempty"`
}

func (in *KeycloakAuthFlow) GetRealmRef() common.RealmRef {
	return in.Spec.RealmRef
}

func (in *KeycloakAuthFlow) GetStatus() string {
	return in.Status.Value
}

func (in *KeycloakAuthFlow) SetStatus(value string) {
	in.Status.Value = value
}

// +kubebuilder:object:root=true

// KeycloakAuthFlowList contains a list of KeycloakAuthFlow.
type KeycloakAuthFlowList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []KeycloakAuthFlow `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(GroupVersion, &KeycloakAuthFlow{}, &KeycloakAuthFlowList{})

		return nil
	})
}
