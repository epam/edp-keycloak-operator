package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/epam/edp-keycloak-operator/api/common"
)

// KeycloakRealmSpec defines the desired state of KeycloakRealm.
type KeycloakRealmSpec struct {
	// RealmName specifies the name of the realm.
	// The master realm is never deleted from Keycloak; removing its custom resource only stops managing it.
	// +required
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="Value is immutable"
	RealmName string `json:"realmName"`

	// KeycloakRef is reference to Keycloak custom resource.
	// +required
	KeycloakRef common.KeycloakRef `json:"keycloakRef,omitempty"`

	// Users is a list of users to create in the realm.
	// Roles listed in users[].realmRoles are created only when the operator creates the realm;
	// on an existing realm each role must already exist.
	//
	// Deprecated: use KeycloakRealmUser and KeycloakRealmRole instead. This field will be removed
	// in a future API version. Do not manage the same user with both; their role syncs undo each other.
	// +nullable
	// +optional
	Users []User `json:"users,omitempty"`

	// BrowserFlow is the alias of the top-level flow bound as the realm's browser flow.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `browser` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// +nullable
	// +optional
	BrowserFlow *string `json:"browserFlow,omitempty"`

	// RegistrationFlow is the alias of the top-level flow bound as the realm's registration flow.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `registration` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.
	// +nullable
	// +optional
	RegistrationFlow *string `json:"registrationFlow,omitempty"`

	// DirectGrantFlow is the alias of the top-level flow bound as the realm's direct grant flow.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `direct grant` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.
	// +nullable
	// +optional
	DirectGrantFlow *string `json:"directGrantFlow,omitempty"`

	// ResetCredentialsFlow is the alias of the top-level flow bound as the realm's reset credentials flow.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `reset credentials` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.
	// +nullable
	// +optional
	ResetCredentialsFlow *string `json:"resetCredentialsFlow,omitempty"`

	// ClientAuthenticationFlow is the alias of the top-level flow bound as the realm's client authentication flow.
	// The flow must have providerId client-flow, like the built-in `clients` flow; neither Keycloak nor the
	// operator checks the type when binding.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `clients` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.
	// +nullable
	// +optional
	ClientAuthenticationFlow *string `json:"clientAuthenticationFlow,omitempty"`

	// DockerAuthenticationFlow is the alias of the top-level flow bound as the realm's Docker authentication flow.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `docker auth` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.
	// +nullable
	// +optional
	DockerAuthenticationFlow *string `json:"dockerAuthenticationFlow,omitempty"`

	// FirstBrokerLoginFlow is the alias of the top-level flow bound as the realm's first broker login flow.
	// Unset or empty leaves the binding unchanged. Removing the field does not restore the built-in flow;
	// set the alias `first broker login` to rebind it.
	// The flow must exist as a top-level flow: a KeycloakAuthFlow with topLevel true, or a built-in flow.
	// While any changed binding names a missing flow, no flow binding of the realm changes.
	// A top-level KeycloakAuthFlow bound here cannot be deleted until another flow is bound.
	// +nullable
	// +optional
	FirstBrokerLoginFlow *string `json:"firstBrokerLoginFlow,omitempty"`

	// Themes is a map of themes to apply to the realm.
	// +nullable
	// +optional
	Themes *RealmThemes `json:"themes,omitempty"`

	// Localization configures supported/default locales and custom message bundles (realm export field `localizationTexts`).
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

	// ID is the ID of the realm.
	// +nullable
	// +optional
	ID *string `json:"id,omitempty"`

	// RealmEventConfig is the configuration for events in the realm.
	// +nullable
	// +optional
	RealmEventConfig *common.RealmEventConfig `json:"realmEventConfig,omitempty"`

	// PasswordPolicies is a list of password policies to apply to the realm.
	// +nullable
	// +optional
	PasswordPolicies []common.PasswordPolicy `json:"passwordPolicy,omitempty"`

	// DisplayHTMLName name to render in the UI.
	// Set to an empty string to clear the value in Keycloak.
	// +nullable
	// +optional
	DisplayHTMLName *string `json:"displayHtmlName,omitempty"`

	// FrontendURL Set the frontend URL for the realm. Use in combination with the default hostname provider to override the base URL for frontend requests for a specific realm.
	// +optional
	FrontendURL string `json:"frontendUrl,omitempty"`

	// TokenSettings is the configuration for tokens in the realm.
	// +nullable
	// +optional
	TokenSettings *common.TokenSettings `json:"tokenSettings,omitempty"`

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
	// Attributes and groups will be added to the current realm configuration.
	// Deletion of attributes and groups is not supported.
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
	Login *RealmLogin `json:"login,omitempty"`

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

type User struct {
	// Username of keycloak user.
	Username string `json:"username"`

	// RealmRoles is a list of roles attached to keycloak user.
	RealmRoles []string `json:"realmRoles,omitempty"`
}

type RealmThemes struct {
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

	// InternationalizationEnabled indicates whether to enable internationalization.
	//
	// Deprecated: use spec.localization.internationalizationEnabled instead. This field duplicates
	// that setting and will be removed in a future API version. If both are set, spec.localization wins.
	// +nullable
	// +optional
	InternationalizationEnabled *bool `json:"internationalizationEnabled"`
}

// RealmLocalization configures realm locales and custom translations (Keycloak Admin API / realm export).
type RealmLocalization struct {
	// InternationalizationEnabled enables the realm internationalization feature.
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

	// LocalizationTexts maps locale code to message key → translated text (same shape as Keycloak `localizationTexts` in a realm export).
	// +optional
	LocalizationTexts map[string]map[string]string `json:"localizationTexts,omitempty"`
}

func (in *KeycloakRealm) GetKeycloakRef() common.KeycloakRef {
	return in.Spec.KeycloakRef
}

// RealmLogin defines the login settings for the realm.
type RealmLogin struct {
	// UserRegistration enables/disables the registration page. A link for registration will show on the login page too.
	// +optional
	// +kubebuilder:default=false
	UserRegistration bool `json:"userRegistration"`

	// ForgotPassword shows a link on the login page for users who have forgotten their credentials.
	// +optional
	// +kubebuilder:default=false
	ForgotPassword bool `json:"forgotPassword"`

	// RememberMe shows checkbox on the login page to allow the user to remain logged in between browser restarts until the session expires.
	// +optional
	// +kubebuilder:default=false
	RememberMe bool `json:"rememberMe"`

	// EmailAsUsername allows users to set email as username.
	// +optional
	// +kubebuilder:default=false
	EmailAsUsername bool `json:"emailAsUsername"`

	// LoginWithEmail allows users to log in with their email address.
	// +optional
	// +kubebuilder:default=true
	LoginWithEmail bool `json:"loginWithEmail"`

	// DuplicateEmails allows multiple users to have the same email address.
	// +optional
	// +kubebuilder:default=false
	DuplicateEmails bool `json:"duplicateEmails"`

	// VerifyEmail requires user to verify their email address after initial login or after address changes are submitted.
	// +optional
	// +kubebuilder:default=false
	VerifyEmail bool `json:"verifyEmail"`

	// EditUsername allows to edit username.
	// +optional
	// +kubebuilder:default=false
	EditUsername bool `json:"editUsername"`
}

// KeycloakRealmStatus defines the observed state of KeycloakRealm.
type KeycloakRealmStatus struct {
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

func (in *KeycloakRealm) GetFailureCount() int64 {
	return in.Status.FailureCount
}

func (in *KeycloakRealm) SetFailureCount(count int64) {
	in.Status.FailureCount = count
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Available",type="boolean",JSONPath=".status.available",description="Is the resource available"
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.value",description="Reconciliation status"
// +kubebuilder:printcolumn:name="Realm",type="boolean",JSONPath=".spec.realmName",description="Keycloak realm name"
// +kubebuilder:printcolumn:name="Keycloak",type="boolean",JSONPath=".spec.keycloakRef",description="Keycloak instance name"

// KeycloakRealm is the Schema for the keycloak realms API.
type KeycloakRealm struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KeycloakRealmSpec   `json:"spec,omitempty"`
	Status KeycloakRealmStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// KeycloakRealmList contains a list of KeycloakRealm.
type KeycloakRealmList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []KeycloakRealm `json:"items"`
}

func init() {
	SchemeBuilder.Register(&KeycloakRealm{}, &KeycloakRealmList{})
}
