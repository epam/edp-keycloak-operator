package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/epam/edp-keycloak-operator/api/common"
)

const (
	KeycloakClientScopeTypeDefault  = "default"
	KeycloakClientScopeTypeOptional = "optional"
	KeycloakClientScopeTypeNone     = "none"
)

// KeycloakClientScopeSpec defines the desired state of KeycloakClientScope.
type KeycloakClientScopeSpec struct {
	// Name of keycloak client scope.
	Name string `json:"name"`

	// RealmRef is reference to Realm custom resource.
	// +required
	RealmRef common.RealmRef `json:"realmRef"`

	// Protocol is SSO protocol configuration which is being supplied by this client scope.
	Protocol string `json:"protocol"`

	// Description is a description of client scope.
	// +optional
	Description string `json:"description,omitempty"`

	// Attributes is a map of client scope attributes.
	// +nullable
	// +optional
	Attributes map[string]string `json:"attributes,omitempty"`

	// Default is a flag to set client scope as default.
	// Deprecated: Use Type: default instead.
	// +optional
	Default bool `json:"default,omitempty"`

	// Type of the client scope.
	// If set to "default", the client scope is assigned to all clients by default.
	// If set to "optional", the client scope can be assigned to clients on demand.
	// If set to "none", the client scope is not assigned to any clients by default.
	// +kubebuilder:validation:Enum=default;optional;none
	// +kubebuilder:default=none
	// +optional
	Type string `json:"type"`

	// ProtocolMappers is a list of protocol mappers assigned to client scope.
	// Omit the field or set it to null to leave the client scope's protocol mappers unmanaged; set it to an
	// empty list to remove every protocol mapper. When set, a mapper not listed is removed.
	// +nullable
	// +optional
	ProtocolMappers *[]ProtocolMapper `json:"protocolMappers,omitempty"`
}

// KeycloakClientScopeStatus defines the observed state of KeycloakClientScope.
type KeycloakClientScopeStatus struct {
	// +optional
	ID string `json:"id,omitempty"`

	// +optional
	Value string `json:"value,omitempty"`

	// +optional
	FailureCount int64 `json:"failureCount,omitempty"`

	// ObservedGeneration is the generation last successfully reconciled to Keycloak.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.value",description="Reconciliation status"

// KeycloakClientScope is the Schema for the keycloakclientscopes API.
type KeycloakClientScope struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KeycloakClientScopeSpec   `json:"spec,omitempty"`
	Status KeycloakClientScopeStatus `json:"status,omitempty"`
}

func (in *KeycloakClientScope) GetFailureCount() int64 {
	return in.Status.FailureCount
}

func (in *KeycloakClientScope) SetFailureCount(count int64) {
	in.Status.FailureCount = count
}

func (in *KeycloakClientScope) GetStatus() string {
	return in.Status.Value
}

func (in *KeycloakClientScope) SetStatus(value string) {
	in.Status.Value = value
}

func (in *KeycloakClientScope) GetRealmRef() common.RealmRef {
	return in.Spec.RealmRef
}

// GetType returns the type of the client scope.
// For backward compatibility, if Default is set to true, it returns "default".
func (in *KeycloakClientScope) GetType() string {
	if in.Spec.Default {
		return KeycloakClientScopeTypeDefault
	}

	return in.Spec.Type
}

func (in *KeycloakClientScope) IsTypeDefault() bool {
	return in.GetType() == KeycloakClientScopeTypeDefault
}

func (in *KeycloakClientScope) IsTypeOptional() bool {
	return in.GetType() == KeycloakClientScopeTypeOptional
}

func (in *KeycloakClientScope) IsTypeNone() bool {
	return in.GetType() == KeycloakClientScopeTypeNone
}

// +kubebuilder:object:root=true

// KeycloakClientScopeList contains a list of KeycloakClientScope.
type KeycloakClientScopeList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []KeycloakClientScope `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(GroupVersion, &KeycloakClientScope{}, &KeycloakClientScopeList{})

		return nil
	})
}
