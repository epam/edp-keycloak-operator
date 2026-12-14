package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/epam/edp-keycloak-operator/api/common"
)

// KeycloakRealmUserSpec defines the desired state of KeycloakRealmUser.
type KeycloakRealmUserSpec struct {
	// RealmRef is reference to Realm custom resource.
	// +required
	RealmRef common.RealmRef `json:"realmRef"`

	// Username is a username in keycloak.
	Username string `json:"username"`

	// Email is a user email.
	// Omitted: the operator does not change the email of an existing user.
	// Set: written on create and on update. Set to an empty string to clear the value in Keycloak;
	// an empty string fails when the realm user profile requires the attribute.
	// +optional
	Email *string `json:"email,omitempty"`

	// FirstName is a user first name.
	// Omitted: the operator does not change the first name of an existing user.
	// Set: written on create and on update. Set to an empty string to clear the value in Keycloak;
	// an empty string fails when the realm user profile requires the attribute.
	// +optional
	FirstName *string `json:"firstName,omitempty"`

	// LastName is a user last name.
	// Omitted: the operator does not change the last name of an existing user.
	// Set: written on create and on update. Set to an empty string to clear the value in Keycloak;
	// an empty string fails when the realm user profile requires the attribute.
	// +optional
	LastName *string `json:"lastName,omitempty"`

	// Enabled is a user enabled flag.
	// Omitted: a new user is created enabled; the operator does not change the flag of an existing user.
	// Set: written on create, and on update when it differs from Keycloak.
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// EmailVerified is a user email verified flag.
	// Omitted: a new user is created unverified; the operator does not change the flag of an existing user.
	// Set: written on create, and on update when it differs from Keycloak.
	// +optional
	EmailVerified *bool `json:"emailVerified,omitempty"`

	// RequiredUserActions is a list of actions the user must complete at the next login,
	// for example CONFIGURE_TOTP, UPDATE_PASSWORD, UPDATE_PROFILE, VERIFY_EMAIL.
	// Omit the field to leave the user's required actions unmanaged; set it to an empty list to
	// remove every required action. When set, an action not listed is removed, except UPDATE_PASSWORD held in Keycloak.
	// With reconciliationStrategy addOnly, the listed actions are added and no action is removed.
	// A listed action is set again on each reconcile, also after the user completed it.
	// +nullable
	// +optional
	RequiredUserActions *[]string `json:"requiredUserActions,omitempty"`

	// Roles is a list of realm roles assigned to user.
	// Omit the field to leave the user's realm roles unmanaged; set it to an empty list to
	// remove every realm role.
	// +nullable
	// +optional
	Roles *[]string `json:"roles,omitempty"`

	// ClientRoles is a list of client roles assigned to user.
	// +nullable
	// +optional
	ClientRoles []UserClientRole `json:"clientRoles,omitempty"`

	// Groups is a list of groups assigned to user.
	// Each entry is either a plain group name (e.g. "developers") or a slash-separated
	// path (e.g. "/developers", "/parent/child"), where each segment represents a level
	// in the group hierarchy.
	// A plain name resolves against top-level groups only, because the Keycloak name search
	// returns the top-level ancestor of a match. Use a path to reference a nested group.
	// Omit the field to leave the user's group memberships unmanaged; set it to an empty list
	// to remove every membership.
	// +nullable
	// +optional
	// +kubebuilder:example={"developers","/parent/child"}
	Groups *[]string `json:"groups,omitempty"`

	// Attributes is a map of user attributes.
	// Deprecated: Use AttributesV2 instead.
	// +nullable
	// +optional
	Attributes map[string]string `json:"attributes,omitempty"`

	// AttributesV2 is a map of user attributes. Each attribute can have multiple values.
	// Keycloak 24 and later store only attributes the realm user profile allows. Realms created on
	// Keycloak 24+ allow none by default: set userProfileConfig.unmanagedAttributePolicy to ADMIN_EDIT
	// or ENABLED on the realm, or declare the attributes in userProfileConfig.attributes.
	// Values Keycloak did not store as specified are reported in status; removal of a whole attribute is not checked.
	// locale is stored only when the realm has internationalization enabled.
	// +nullable
	// +optional
	AttributesV2 map[string][]string `json:"attributesV2,omitempty"`

	// ReconciliationStrategy is a strategy for reconciliation. Possible values: full, addOnly.
	// Default value: full. Both values create the user when it does not exist and update an existing user.
	// full: a set roles, groups, identityProviders or requiredUserActions list holds exactly its entries,
	// and so do the roles of each clientRoles entry that sets roles. A non-empty attributesV2 holds exactly its keys.
	// requiredUserActions keeps UPDATE_PASSWORD held in Keycloak.
	// addOnly: the listed entries are added and none is removed; attributesV2 values are merged.
	// Both values: a clientRoles entry without roles and an empty attributesV2 change nothing;
	// set scalar fields are written.
	// +optional
	ReconciliationStrategy string `json:"reconciliationStrategy,omitempty"`

	// Password is a user password. Allows to keep user password within Custom Resource. For security concerns, it is recommended to use PasswordSecret instead.
	// Deperecated: use PasswordSecret instead.
	// +optional
	Password string `json:"password,omitempty"`

	// KeepResource, when set to false, results in the deletion of the KeycloakRealmUser Custom Resource (CR)
	// from the cluster after the corresponding user is created in Keycloak. The user will continue to exist in Keycloak.
	// When set to true, the CR will not be deleted after processing.
	// +optional
	// +kubebuilder:default=true
	KeepResource bool `json:"keepResource"`

	// PasswordSecret defines Kubernetes secret Name and Key, which holds User secret.
	// +nullable
	// +optional
	PasswordSecret *PasswordSecret `json:"passwordSecret,omitempty"`

	// IdentityProviders is a list of identity providers aliases linked to the user.
	// Omit the field to leave the links unmanaged. Set it to an empty list to unlink every identity provider.
	// With reconciliationStrategy addOnly, the listed providers are linked and no link is removed.
	// +nullable
	// +optional
	IdentityProviders *[]string `json:"identityProviders,omitempty"`

	// ActionsEmail asks Keycloak to send the user the e-mail "execute actions" (for example,
	// verify the e-mail address and set a password). The operator sends the e-mail once per
	// requestId: it sends it when spec.actionsEmail.requestId differs from
	// status.actionsEmail.requestId. Change the requestId to send the e-mail again.
	// The user needs an e-mail address and the realm needs an SMTP server.
	// +optional
	ActionsEmail *ActionsEmail `json:"actionsEmail,omitempty"`
}

// ActionsEmail describes one request for the Keycloak e-mail "execute actions".
// +kubebuilder:validation:XValidation:rule="!has(self.redirectUri) || has(self.clientId)",message="clientId is required when redirectUri is set"
type ActionsEmail struct {
	// RequestID identifies the request. A new value sends the e-mail again.
	// +kubebuilder:validation:MinLength=1
	RequestID string `json:"requestId"`

	// Actions is the list of required actions the e-mail asks the user to perform,
	// for example VERIFY_EMAIL, UPDATE_PASSWORD, UPDATE_PROFILE or CONFIGURE_TOTP.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:example={"VERIFY_EMAIL","UPDATE_PASSWORD"}
	Actions []string `json:"actions"`

	// Lifespan is the number of seconds the link in the e-mail stays valid.
	// When omitted, Keycloak uses the lifespan configured in the realm (12 hours by default).
	// +optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:example=259200
	Lifespan *int32 `json:"lifespan,omitempty"`

	// ClientID is the client to which Keycloak redirects the user after the actions.
	// Required when redirectUri is set.
	// +optional
	ClientID string `json:"clientId,omitempty"`

	// RedirectURI is the address to which Keycloak redirects the user after the actions.
	// It must be a valid redirect URI of the client in clientId.
	// +optional
	RedirectURI string `json:"redirectUri,omitempty"`
}

// ActionsEmailStatus reports the last request for the e-mail "execute actions".
type ActionsEmailStatus struct {
	// RequestID is the requestId of the last e-mail that Keycloak accepted.
	// When it equals spec.actionsEmail.requestId, the e-mail of the current request was sent.
	// +optional
	RequestID string `json:"requestId,omitempty"`

	// SentAt is the time at which Keycloak accepted the e-mail of requestId.
	// +optional
	SentAt *metav1.Time `json:"sentAt,omitempty"`

	// Message describes the result of the last attempt. When sending failed, it contains the
	// error from Keycloak, and the operator retries with back-off.
	// +optional
	Message string `json:"message,omitempty"`
}

// PasswordSecret defines struct which contains reference to secret name and key.
type PasswordSecret struct {
	// Name is the name of the secret.
	Name string `json:"name"`

	// Key is the key in the secret.
	Key string `json:"key"`

	// Temporary indicates whether the password is temporary.
	// A temporary password is written once per source: Secret name, key, temporary flag and target user.
	// +optional
	// +kubebuilder:default=false
	Temporary bool `json:"temporary"`
}

// KeycloakRealmUserStatus defines the observed state of KeycloakRealmUser.
type KeycloakRealmUserStatus struct {
	// +optional
	Value string `json:"value,omitempty"`

	// +optional
	FailureCount int64 `json:"failureCount,omitempty"`

	// Conditions represent the latest available observations of an object's state.
	// +optional
	// +nullable
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// LastSyncedPasswordSecretVersion stores the ResourceVersion of the password secret
	// that was last written to Keycloak. Read for upgrade adoption of users synced before passwordSecretHash.
	// +optional
	LastSyncedPasswordSecretVersion string `json:"lastSyncedPasswordSecretVersion,omitempty"`

	// PasswordSecretHash is a hash of the passwordSecret source written to Keycloak or adopted on upgrade:
	// Secret name, key, temporary flag, realm name and Keycloak user ID,
	// plus the Secret UID and resourceVersion for a non-temporary password.
	// It contains no secret-derived data.
	// Empty when the password comes from spec.password or no password was written from passwordSecret.
	// +optional
	PasswordSecretHash string `json:"passwordSecretHash,omitempty"`

	// ActionsEmail reports the last request for the e-mail "execute actions" from spec.actionsEmail.
	// +optional
	ActionsEmail *ActionsEmailStatus `json:"actionsEmail,omitempty"`

	// EmailVerified reports whether Keycloak marks the e-mail address of the user as verified.
	// The operator reads emailVerified, requiredActions and hasPassword from Keycloak at the end of every
	// successful reconciliation. While the user has required actions, or has not completed the actions of
	// the sent actions e-mail, the operator reconciles the user every 5 minutes, so these fields show when
	// the user completes them.
	// +optional
	EmailVerified bool `json:"emailVerified,omitempty"`

	// RequiredActions lists the required actions that Keycloak stores for the user, sorted by name.
	// Actions that the user performs through the link of an actions e-mail are not listed here,
	// because Keycloak keeps them in the link and not on the user.
	// +optional
	RequiredActions []string `json:"requiredActions,omitempty"`

	// HasPassword reports whether the user has a password credential in Keycloak.
	// +optional
	HasPassword bool `json:"hasPassword,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.value",description="Reconciliation status"

// KeycloakRealmUser is the Schema for the keycloak user API.
type KeycloakRealmUser struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KeycloakRealmUserSpec   `json:"spec,omitempty"`
	Status KeycloakRealmUserStatus `json:"status,omitempty"`
}

func (in *KeycloakRealmUser) GetReconciliationStrategy() string {
	if in.Spec.ReconciliationStrategy == "" {
		return ReconciliationStrategyFull
	}

	return in.Spec.ReconciliationStrategy
}

func (in *KeycloakRealmUser) IsReconciliationStrategyAddOnly() bool {
	return in.GetReconciliationStrategy() == ReconciliationStrategyAddOnly
}

func (in *KeycloakRealmUser) GetFailureCount() int64 {
	return in.Status.FailureCount
}

func (in *KeycloakRealmUser) SetFailureCount(count int64) {
	in.Status.FailureCount = count
}

func (in *KeycloakRealmUser) GetStatus() string {
	return in.Status.Value
}

func (in *KeycloakRealmUser) SetStatus(value string) {
	in.Status.Value = value
}

func (in *KeycloakRealmUser) GetRealmRef() common.RealmRef {
	return in.Spec.RealmRef
}

// +kubebuilder:object:root=true

// KeycloakRealmUserList contains a list of KeycloakRealmUser.
type KeycloakRealmUserList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []KeycloakRealmUser `json:"items"`
}

func init() {
	SchemeBuilder.Register(&KeycloakRealmUser{}, &KeycloakRealmUserList{})
}
