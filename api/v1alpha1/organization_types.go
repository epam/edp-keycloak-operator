package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/epam/edp-keycloak-operator/api/common"
)

// KeycloakOrganizationSpec defines the desired state of Organization.
// +kubebuilder:validation:XValidation:rule="has(self.domains) || has(self.domainsV2)",message="one of domains or domainsV2 must be set"
type KeycloakOrganizationSpec struct {
	// Name is the unique name of the organization.
	// The name should be unique across Organizations.
	// +required
	Name string `json:"name"`

	// Alias is the unique alias for the organization.
	// The alias should be unique across Organizations.
	// Alias is immutable after creation.
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="alias is immutable"
	// +required
	Alias string `json:"alias"`

	// Domains is a list of email domains associated with the organization.
	// Each domain should be unique across Organizations.
	//
	// Deprecated: Use DomainsV2 instead. The operator copies domains to domainsV2 once and then
	// reads only domainsV2; later edits of domains are ignored.
	// +optional
	// +kubebuilder:validation:MinItems=1
	Domains []string `json:"domains,omitempty"`

	// DomainsV2 is a list of email domains associated with the organization, with per-domain settings.
	// Each domain should be unique across Organizations.
	// Settings left out keep the value stored in Keycloak.
	// +optional
	// +kubebuilder:validation:MinItems=1
	DomainsV2 []OrgDomain `json:"domainsV2,omitempty"`

	// RedirectURL is the optional redirect URL for the organization.
	// +optional
	RedirectURL string `json:"redirectUrl,omitempty"`

	// Description is an optional description of the organization.
	// +optional
	Description string `json:"description,omitempty"`

	// Attributes is a map of custom attributes for the organization.
	// +optional
	// +nullable
	Attributes map[string][]string `json:"attributes,omitempty"`

	// IdentityProviders is a list of identity providers associated with the organization.
	// Before Keycloak 26.8 an identity provider belongs to one organization only; from 26.8 it can belong to several.
	// Omit the field to leave the organization's identity provider links unmanaged; set it to an empty list to
	// unlink every identity provider.
	// A list links exactly the listed identity providers and unlinks the rest.
	// +optional
	// +nullable
	IdentityProviders *[]OrgIdentityProvider `json:"identityProviders,omitempty"`

	// RealmRef is reference to Realm custom resource.
	// +required
	RealmRef common.RealmRef `json:"realmRef"`
}

// OrgDomain defines an email domain of an organization.
type OrgDomain struct {
	// Name is the domain name.
	// +required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// Verified marks the domain as verified. Omitted: the value stored in Keycloak is kept.
	// +optional
	Verified *bool `json:"verified,omitempty"`

	// IdentityProviderAlias routes users of the domain to an identity provider.
	// Requires Keycloak 26.8 or later. Must be the alias of an entry of spec.identityProviders.
	// Omitted: the value stored in Keycloak is kept. Empty string: the routing is cleared.
	// +optional
	IdentityProviderAlias *string `json:"identityProviderAlias,omitempty"`

	// AutoRedirect sends users of the domain to identityProviderAlias at login.
	// Requires Keycloak 26.8 or later. Has no effect without identityProviderAlias.
	// Omitted: the value stored in Keycloak is kept.
	// +optional
	AutoRedirect *bool `json:"autoRedirect,omitempty"`
}

// OrgIdentityProvider defines an identity provider for an organization.
type OrgIdentityProvider struct {
	// Alias is the unique identifier for the identity provider within the organization.
	// +required
	Alias string `json:"alias"`

	// AutoMembership makes users who authenticate through the identity provider members of the organization.
	// Requires Keycloak 26.8 or later. Omitted: the value stored in Keycloak is kept.
	// +optional
	AutoMembership *bool `json:"autoMembership,omitempty"`

	// MembershipType is MANAGED or UNMANAGED. MANAGED requires autoMembership true, and only one
	// organization can hold MANAGED for an identity provider.
	// Requires Keycloak 26.8 or later. Omitted: the value stored in Keycloak is kept.
	// +kubebuilder:validation:Enum=MANAGED;UNMANAGED
	// +optional
	MembershipType *string `json:"membershipType,omitempty"`
}

// KeycloakOrganizationStatus defines the observed state of Organization.
type KeycloakOrganizationStatus struct {
	// Value contains the current reconciliation status.
	// +optional
	Value string `json:"value,omitempty"`

	// OrganizationID is the unique identifier of the organization in Keycloak.
	// +optional
	OrganizationID string `json:"organizationId,omitempty"`

	// Error is the error message if the reconciliation failed.
	//
	// Deprecated: Not written by the operator; status.value holds the error message.
	// +optional
	Error string `json:"error,omitempty"`

	// ObservedGeneration is the generation last successfully reconciled to Keycloak.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
}

func (in *KeycloakOrganizationStatus) SetOK() {
	in.Value = common.StatusOK
	in.Error = ""
}

// Deprecated: status.value holds the error message; SetError has no caller.
func (in *KeycloakOrganizationStatus) SetError(err string) {
	in.Value = common.StatusError
	in.Error = err
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.value",description="Reconciliation status"
// +kubebuilder:printcolumn:name="Organization ID",type="string",JSONPath=".status.organizationId",description="Keycloak organization ID"
// +kubebuilder:printcolumn:name="Realm",type="string",JSONPath=".spec.realmName",description="Keycloak realm name"
// +kubebuilder:printcolumn:name="Keycloak",type="string",JSONPath=".spec.keycloakRef.name",description="Keycloak instance name"

// KeycloakOrganization is the Schema for the organizations API.
type KeycloakOrganization struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KeycloakOrganizationSpec   `json:"spec,omitempty"`
	Status KeycloakOrganizationStatus `json:"status,omitempty"`
}

func (in *KeycloakOrganization) GetRealmRef() common.RealmRef {
	return in.Spec.RealmRef
}

// +kubebuilder:object:root=true

// KeycloakOrganizationList contains a list of KeycloakOrganization.
type KeycloakOrganizationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KeycloakOrganization `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(GroupVersion, &KeycloakOrganization{}, &KeycloakOrganizationList{})

		return nil
	})
}
