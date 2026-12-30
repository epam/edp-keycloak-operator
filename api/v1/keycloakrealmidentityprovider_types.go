package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/epam/edp-keycloak-operator/api/common"
)

// KeycloakRealmIdentityProviderSpec defines the desired state of KeycloakRealmIdentityProvider.
type KeycloakRealmIdentityProviderSpec struct {
	// RealmRef is reference to Realm custom resource.
	// +required
	RealmRef common.RealmRef `json:"realmRef"`

	// ProviderID is a provider ID of identity provider.
	ProviderID string `json:"providerId"`

	// Alias is a alias of identity provider.
	Alias string `json:"alias"`

	// Config is a map of identity provider configuration.
	// Map key is a name of configuration property, map value is a value of configuration property.
	// Any value can be a reference to k8s secret, in this case value should be in format $secretName:secretKey.
	// +kubebuilder:example={"clientId": "provider-client", "clientSecret": "$clientSecret:secretKey"}
	Config map[string]string `json:"config"`

	// Enabled is a flag to enable/disable identity provider.
	Enabled bool `json:"enabled"`

	// AddReadTokenRoleOnCreate is a flag to add read token role on create.
	// +optional
	AddReadTokenRoleOnCreate bool `json:"addReadTokenRoleOnCreate,omitempty"`

	// AuthenticateByDefault is a flag to authenticate by default.
	// +optional
	AuthenticateByDefault bool `json:"authenticateByDefault,omitempty"`

	// DisplayName is a display name of identity provider.
	// +optional
	DisplayName string `json:"displayName,omitempty"`

	// FirstBrokerLoginFlowAlias is a first broker login flow alias.
	// +optional
	FirstBrokerLoginFlowAlias string `json:"firstBrokerLoginFlowAlias,omitempty"`

	// PostBrokerLoginFlowAlias is a post broker login flow alias.
	// +optional
	PostBrokerLoginFlowAlias string `json:"postBrokerLoginFlowAlias,omitempty"`

	// LinkOnly is a flag to link only.
	// +optional
	LinkOnly bool `json:"linkOnly,omitempty"`

	// StoreToken is a flag to store token.
	// +optional
	StoreToken bool `json:"storeToken,omitempty"`

	// TrustEmail is a flag to trust email.
	// +optional
	TrustEmail bool `json:"trustEmail,omitempty"`

	// Mappers is a list of identity provider mappers.
	// Omitted: existing mappers are left untouched. Set (even empty): the operator owns mapper state and removes mappers absent from the list.
	// +nullable
	// +optional
	Mappers []IdentityProviderMapper `json:"mappers,omitempty"`

	// AdminFineGrainedPermissionsEnabled enable/disable fine-grained admin permissions for an identity provider.
	// Feature flag admin-fine-grained-authz:v1 should be enabled in Keycloak server.
	// Important: FGAP:V1 Keycloak feature remains in preview and may be deprecated and removed in a future releases.
	// +optional
	AdminFineGrainedPermissionsEnabled bool `json:"adminFineGrainedPermissionsEnabled,omitempty"`

	// Permission is a identity provider permissions configuration
	// +nullable
	// +optional
	Permission *AdminFineGrainedPermission `json:"permission,omitempty"`

	// HideOnLogin is a flag to hide the idp from the login page.
	// If hidden, login with this provider is possible only if requested explicitly, for example using the 'kc_idp_hint' parameter.
	// +optional
	HideOnLogin *bool `json:"hideOnLogin,omitempty"`
}

type IdentityProviderMapper struct {
	// IdentityProviderAlias is the alias of the identity provider that owns the mapper.
	// Leave it empty or set it to spec.alias. Any other value fails the reconcile before any Keycloak write.
	// The operator always sends spec.alias.
	//
	// Deprecated: omit this field. It will be removed in a future API version.
	// +optional
	IdentityProviderAlias string `json:"identityProviderAlias,omitempty"`

	// IdentityProviderMapper is the mapper type (Keycloak provider ID), for example hardcoded-attribute-idp-mapper.
	// +required
	// +kubebuilder:validation:MinLength=1
	IdentityProviderMapper string `json:"identityProviderMapper,omitempty"`

	// Name is the mapper name. The operator matches Keycloak mappers by name.
	// Must be unique in the list; a duplicate fails the reconcile.
	// +required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name,omitempty"`

	// Config is a map of identity provider mapper configuration.
	// +nullable
	// +optional
	Config map[string]string `json:"config,omitempty"`
}

// KeycloakRealmIdentityProviderStatus defines the observed state of KeycloakRealmIdentityProvider.
type KeycloakRealmIdentityProviderStatus struct {
	// +optional
	Value string `json:"value,omitempty"`

	// +optional
	FailureCount int64 `json:"failureCount,omitempty"`

	// ObservedGeneration is the generation last successfully reconciled to Keycloak.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// ConfigSecretsHash is a hash of referenced secret versions from the last successful reconcile; it contains no secret-derived data.
	// +optional
	ConfigSecretsHash string `json:"configSecretsHash,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.value",description="Reconciliation status"

// KeycloakRealmIdentityProvider is the Schema for the keycloak realm identity provider API.
type KeycloakRealmIdentityProvider struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KeycloakRealmIdentityProviderSpec   `json:"spec,omitempty"`
	Status KeycloakRealmIdentityProviderStatus `json:"status,omitempty"`
}

func (in *KeycloakRealmIdentityProvider) GetFailureCount() int64 {
	return in.Status.FailureCount
}

func (in *KeycloakRealmIdentityProvider) SetFailureCount(count int64) {
	in.Status.FailureCount = count
}

func (in *KeycloakRealmIdentityProvider) GetStatus() string {
	return in.Status.Value
}

func (in *KeycloakRealmIdentityProvider) SetStatus(value string) {
	in.Status.Value = value
}

func (in *KeycloakRealmIdentityProvider) GetRealmRef() common.RealmRef {
	return in.Spec.RealmRef
}

// +kubebuilder:object:root=true

// KeycloakRealmIdentityProviderList contains a list of KeycloakRealmIdentityProvider.
type KeycloakRealmIdentityProviderList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []KeycloakRealmIdentityProvider `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(GroupVersion, &KeycloakRealmIdentityProvider{}, &KeycloakRealmIdentityProviderList{})

		return nil
	})
}
