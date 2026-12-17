package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/epam/edp-keycloak-operator/api/common"
	v1 "github.com/epam/edp-keycloak-operator/api/v1"
)

// ClusterKeycloakRealmSpec defines the desired state of ClusterKeycloakRealm.
type ClusterKeycloakRealmSpec struct {
	// ClusterKeycloakRef is a name of the ClusterKeycloak instance that owns the realm.
	// +required
	ClusterKeycloakRef string `json:"clusterKeycloakRef"`

	// RealmName specifies the name of the realm.
	// The master realm is never deleted from Keycloak; removing its custom resource only stops managing it.
	RealmName string `json:"realmName"`

	// AllowedNamespaces lists the namespaces whose resources may reference this ClusterKeycloakRealm in spec.realmRef.
	// Unset: the operator namespace only. Empty: no namespace. ["*"]: every namespace.
	// Other entries are exact namespace names; "*" is valid only as the sole entry.
	// The allowedNamespaces of the ClusterKeycloak is not checked for these references.
	// +optional
	// +nullable
	// +listType=set
	// +kubebuilder:validation:MaxItems=4096
	// +kubebuilder:validation:XValidation:rule="!self.exists(e, e == '*') || size(self) == 1",message="\"*\" must be the only entry"
	AllowedNamespaces *[]common.NamespaceName `json:"allowedNamespaces,omitempty"`

	// FrontendURL Set the frontend URL for the realm.
	// Use in combination with the default hostname provider to override the base URL for frontend requests for a specific realm.
	// +optional
	FrontendURL string `json:"frontendUrl,omitempty"`

	// RealmEventConfig is the configuration for events in the realm.
	// +nullable
	// +optional
	RealmEventConfig *common.RealmEventConfig `json:"realmEventConfig,omitempty"`

	// Themes is a map of themes to apply to the realm.
	// +nullable
	// +optional
	Themes *ClusterRealmThemes `json:"themes,omitempty"`

	// Localization is the configuration for localization in the realm.
	// +nullable
	// +optional
	Localization *RealmLocalization `json:"localization,omitempty"`

	// BrowserSecurityHeaders is a map of security headers to apply to HTTP responses from the realm's browser clients.
	// +nullable
	// +optional
	BrowserSecurityHeaders *map[string]string `json:"browserSecurityHeaders,omitempty"`

	// Attributes are realm attributes the operator sets in Keycloak, for example
	// allowedProtocolMapperTypesForClientAdministrators. Realm attributes not listed here stay as they are.
	// Removing a key from the map leaves the attribute in Keycloak.
	// frontendUrl and realmEventConfig.adminEventsExpiration take precedence over the same keys here.
	// +nullable
	// +optional
	Attributes map[string]string `json:"attributes,omitempty"`

	// PasswordPolicies is a list of password policies to apply to the realm.
	// +nullable
	// +optional
	PasswordPolicies []common.PasswordPolicy `json:"passwordPolicy,omitempty"`

	// TokenSettings is the configuration for tokens in the realm.
	// +nullable
	// +optional
	TokenSettings *common.TokenSettings `json:"tokenSettings,omitempty"`

	// AuthenticationFlow is the configuration for authentication flows in the realm.
	// +nullable
	// +optional
	AuthenticationFlow *AuthenticationFlow `json:"authenticationFlows,omitempty"`

	// DisplayHTMLName name to render in the UI.
	// Set to an empty string to clear the value in Keycloak.
	// +nullable
	// +optional
	DisplayHTMLName *string `json:"displayHtmlName,omitempty"`

	// DisplayName is the display name of the realm.
	// Set to an empty string to clear the value in Keycloak.
	// +nullable
	// +optional
	DisplayName *string `json:"displayName,omitempty"`

	// OrganizationsEnabled enables Keycloak Organizations feature for this realm.
	// When enabled, this realm can support Organization resources for multi-tenant scenarios,
	// identity provider groupings, and domain-based user routing.
	// +nullable
	// +optional
	OrganizationsEnabled *bool `json:"organizationsEnabled,omitempty"`

	// UserProfileConfig is the configuration for user profiles in the realm.
	// +nullable
	// +optional
	UserProfileConfig *common.UserProfileConfig `json:"userProfileConfig,omitempty"`

	// Smtp is the configuration for email in the realm.
	// +nullable
	// +optional
	Smtp *common.SMTP `json:"smtp,omitempty"`

	// Login settings for the realm.
	// +nullable
	// +optional
	Login *v1.RealmLogin `json:"login,omitempty"`

	// Sessions defines the session settings for the realm.
	// +optional
	Sessions *common.RealmSessions `json:"sessions,omitempty"`

	// BruteForceDetection configures brute force attack detection for the realm.
	// The realm's "Brute Force Mode" is derived from a combination of fields on this struct rather than being a single value:
	// Disabled - BruteForceProtected is false.
	// Lockout permanently - BruteForceProtected is true and PermanentLockout is true.
	// Lockout temporarily - BruteForceProtected is true, PermanentLockout is false, and MaxTemporaryLockouts is 0 or unset.
	// Lockout permanently after temporary lockout - BruteForceProtected is true, PermanentLockout is false, and MaxTemporaryLockouts is greater than 0.
	// +nullable
	// +optional
	BruteForceDetection *common.BruteForceDetection `json:"bruteForceDetection,omitempty"`
}

type AuthenticationFlow struct {
	// BrowserFlow is the alias of the top-level flow bound as the realm's browser flow.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `browser` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// +optional
	// +kubebuilder:example="browser"
	BrowserFlow string `json:"browserFlow,omitempty"`

	// RegistrationFlow is the alias of the top-level flow bound as the realm's registration flow.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `registration` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.
	// +optional
	// +kubebuilder:example="registration"
	RegistrationFlow string `json:"registrationFlow,omitempty"`

	// DirectGrantFlow is the alias of the top-level flow bound as the realm's direct grant flow.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `direct grant` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.
	// +optional
	// +kubebuilder:example="direct grant"
	DirectGrantFlow string `json:"directGrantFlow,omitempty"`

	// ResetCredentialsFlow is the alias of the top-level flow bound as the realm's reset credentials flow.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `reset credentials` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.
	// +optional
	// +kubebuilder:example="reset credentials"
	ResetCredentialsFlow string `json:"resetCredentialsFlow,omitempty"`

	// ClientAuthenticationFlow is the alias of the top-level flow bound as the realm's client authentication flow.
	// The flow must have providerId client-flow, like the built-in `clients` flow; neither Keycloak nor the
	// operator checks the type when binding.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `clients` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.
	// +optional
	// +kubebuilder:example="clients"
	ClientAuthenticationFlow string `json:"clientAuthenticationFlow,omitempty"`

	// DockerAuthenticationFlow is the alias of the top-level flow bound as the realm's Docker authentication flow.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `docker auth` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.
	// +optional
	// +kubebuilder:example="docker auth"
	DockerAuthenticationFlow string `json:"dockerAuthenticationFlow,omitempty"`

	// FirstBrokerLoginFlow is the alias of the top-level flow bound as the realm's first broker login flow.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `first broker login` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.
	// +optional
	// +kubebuilder:example="first broker login"
	FirstBrokerLoginFlow string `json:"firstBrokerLoginFlow,omitempty"`
}

type ClusterRealmThemes struct {
	// LoginTheme specifies the login theme to use for the realm.
	// +nullable
	// +optional
	LoginTheme *string `json:"loginTheme"`

	// AccountTheme specifies the account theme to use for the realm.
	// +nullable
	// +optional
	AccountTheme *string `json:"accountTheme"`

	// AdminConsoleTheme specifies the admin console theme to use for the realm.
	// +nullable
	// +optional
	AdminConsoleTheme *string `json:"adminConsoleTheme"`

	// EmailTheme specifies the email theme to use for the realm.
	// +nullable
	// +optional
	EmailTheme *string `json:"emailTheme"`
}

type RealmLocalization struct {
	// InternationalizationEnabled indicates whether to enable internationalization.
	// +nullable
	// +optional
	InternationalizationEnabled *bool `json:"internationalizationEnabled,omitempty"`

	// SupportedLocales lists locale tags offered to users (BCP 47).
	// +optional
	// +listType=set
	SupportedLocales []string `json:"supportedLocales,omitempty"`

	// DefaultLocale is the realm default locale tag.
	// +optional
	DefaultLocale *string `json:"defaultLocale,omitempty"`

	// LocalizationTexts maps locale code to message key → translated text (Keycloak realm export field `localizationTexts`).
	// +optional
	LocalizationTexts map[string]map[string]string `json:"localizationTexts,omitempty"`
}

// ClusterKeycloakRealmStatus defines the observed state of ClusterKeycloakRealm.
type ClusterKeycloakRealmStatus struct {
	// +optional
	Available bool `json:"available,omitempty"`

	// +optional
	FailureCount int64 `json:"failureCount,omitempty"`

	// +optional
	Value string `json:"value,omitempty"`

	// ObservedGeneration is the generation last successfully reconciled to Keycloak.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// ConfigSecretsHash is a hash of referenced secret versions from the last successful reconcile; it contains no secret-derived data.
	// +optional
	ConfigSecretsHash string `json:"configSecretsHash,omitempty"`

	// ID is the internal ID Keycloak assigned to the realm; empty until the operator has read the realm from Keycloak.
	// +optional
	ID string `json:"id,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Available",type="boolean",JSONPath=".status.available",description="Keycloak realm is available"
// +kubebuilder:printcolumn:name="Realm",type="boolean",JSONPath=".spec.realmName",description="Keycloak realm name"
// +kubebuilder:printcolumn:name="Cluster-Keycloak",type="boolean",JSONPath=".spec.clusterKeycloakRef",description="ClusterKeycloak instance name"

// ClusterKeycloakRealm is the Schema for the clusterkeycloakrealms API.
type ClusterKeycloakRealm struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ClusterKeycloakRealmSpec   `json:"spec,omitempty"`
	Status ClusterKeycloakRealmStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// ClusterKeycloakRealmList contains a list of ClusterKeycloakRealm.
type ClusterKeycloakRealmList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterKeycloakRealm `json:"items"`
}

func (r *ClusterKeycloakRealm) GetKeycloakRef() common.KeycloakRef {
	return common.KeycloakRef{
		Kind: ClusterKeycloakKind,
		Name: r.Spec.ClusterKeycloakRef,
	}
}

// AllowsNamespace reports whether a resource in namespace may reference this ClusterKeycloakRealm.
func (in *ClusterKeycloakRealm) AllowsNamespace(namespace, operatorNamespace string) bool {
	return allowsNamespace(in.Spec.AllowedNamespaces, namespace, operatorNamespace)
}

func (in *ClusterKeycloakRealm) GetFailureCount() int64 {
	return in.Status.FailureCount
}

func (in *ClusterKeycloakRealm) SetFailureCount(count int64) {
	in.Status.FailureCount = count
}

func init() {
	SchemeBuilder.Register(&ClusterKeycloakRealm{}, &ClusterKeycloakRealmList{})
}
