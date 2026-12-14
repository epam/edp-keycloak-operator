// +kubebuilder:object:generate=true
package common

// PasswordPolicy defines a single password policy rule for a realm.
type PasswordPolicy struct {
	// Type of password policy.
	Type string `json:"type"`

	// Value of password policy.
	Value string `json:"value"`
}

// TokenSettings is the configuration for tokens in the realm.
// +kubebuilder:object:generate=true
type TokenSettings struct {
	// DefaultSignatureAlgorithm specifies the default algorithm used to sign tokens for the realm
	// +optional
	// +kubebuilder:validation:Enum=ES256;ES384;ES512;EdDSA;HS256;HS384;HS512;PS256;PS384;PS512;RS256;RS384;RS512
	// +kubebuilder:default=RS256
	// +kubebuilder:example=RS256
	DefaultSignatureAlgorithm string `json:"defaultSignatureAlgorithm,omitempty"`

	// RevokeRefreshToken if enabled a refresh token can only be used up to 'refreshTokenMaxReuse' and
	// is revoked when a different token is used.
	// Otherwise, refresh tokens are not revoked when used and can be used multiple times.
	// +optional
	// +kubebuilder:default=false
	RevokeRefreshToken bool `json:"revokeRefreshToken"`

	// RefreshTokenMaxReuse specifies maximum number of times a refresh token can be reused.
	// When a different token is used, revocation is immediate.
	// +optional
	// +kubebuilder:default=0
	RefreshTokenMaxReuse int `json:"refreshTokenMaxReuse,omitempty"`

	// AccessTokenLifespan specifies max time(in seconds) before an access token is expired.
	// This value is recommended to be short relative to the SSO timeout.
	// +optional
	// +kubebuilder:default=300
	AccessTokenLifespan int `json:"accessTokenLifespan,omitempty"`

	// AccessTokenLifespanForImplicitFlow specifies max time(in seconds) before an access token is expired for implicit flow.
	// +optional
	// +kubebuilder:default=900
	AccessTokenLifespanForImplicitFlow int `json:"accessToken,omitempty"`

	// AccessCodeLifespan specifies max time(in seconds)a client has to finish the access token protocol.
	// This should normally be 1 minute.
	// +optional
	// +kubebuilder:default=60
	AccessCodeLifespan int `json:"accessCodeLifespan,omitempty"`

	// AccessCodeLifespanUserAction specifies max time(in seconds) before an action permit sent by a user (such as a forgot password e-mail) is expired.
	// This value is recommended to be short because it's expected that the user would react to self-created action quickly.
	// +optional
	// +kubebuilder:default=300
	ActionTokenGeneratedByUserLifespan int `json:"actionTokenGeneratedByUserLifespan,omitempty"`

	// ActionTokenGeneratedByAdminLifespan specifies max time(in seconds) before an action permit sent to a user by administrator is expired.
	// This value is recommended to be long to allow administrators to send e-mails for users that are currently offline.
	// The default timeout can be overridden immediately before issuing the token.
	// +optional
	// +kubebuilder:default=43200
	ActionTokenGeneratedByAdminLifespan int `json:"actionTokenGeneratedByAdminLifespan,omitempty"`
}

// UserProfileConfig defines the configuration for user profile in the realm.
type UserProfileConfig struct {
	// UnmanagedAttributePolicy are user attributes not explicitly defined in the user profile configuration.
	// Empty value means that unmanaged attributes are disabled.
	// Possible values:
	// ENABLED - unmanaged attributes are allowed.
	// ADMIN_VIEW - unmanaged attributes are read-only and only available through the administration console and API.
	// ADMIN_EDIT - unmanaged attributes can be managed only through the administration console and API.
	// +optional
	UnmanagedAttributePolicy string `json:"unmanagedAttributePolicy,omitempty"`

	// Attributes specifies the list of user profile attributes.
	Attributes []UserProfileAttribute `json:"attributes,omitempty"`

	// Groups specifies the list of user profile groups.
	Groups []UserProfileGroup `json:"groups,omitempty"`
}

type UserProfileAttribute struct {
	// Name of the user attribute, used to uniquely identify an attribute.
	// +required
	Name string `json:"name"`

	// Display name for the attribute.
	DisplayName string `json:"displayName,omitempty"`

	// Group to which the attribute belongs.
	Group string `json:"group,omitempty"`

	// Multivalued specifies if this attribute supports multiple values.
	// This setting is an indicator and does not enable any validation
	Multivalued bool `json:"multivalued,omitempty"`

	// Permissions specifies the permissions for the attribute.
	Permissions *UserProfileAttributePermissions `json:"permissions,omitempty"`

	// Required indicates that the attribute must be set by users and administrators.
	Required *UserProfileAttributeRequired `json:"required,omitempty"`

	// Selector specifies the scopes for which the attribute is available.
	Selector *UserProfileAttributeSelector `json:"selector,omitempty"`

	// Annotations specifies the annotations for the attribute.
	Annotations map[string]string `json:"annotations,omitempty"`

	// Validations specifies the validations for the attribute.
	Validations map[string]map[string]UserProfileAttributeValidation `json:"validations,omitempty"`
}

type UserProfileAttributeValidation struct {
	// +optional
	StringVal string `json:"stringVal,omitempty"`

	// +optional
	// +nullable
	MapVal map[string]string `json:"mapVal,omitempty"`

	// +optional
	IntVal int `json:"intVal,omitempty"`

	// +optional
	// +nullable
	SliceVal []string `json:"sliceVal,omitempty"`
}

type UserProfileAttributePermissions struct {
	// Edit specifies who can edit the attribute.
	Edit []string `json:"edit,omitempty"`

	// View specifies who can view the attribute.
	View []string `json:"view,omitempty"`
}

// UserProfileAttributeRequired defines model for UserProfileAttributeRequired.
type UserProfileAttributeRequired struct {
	// Roles specifies the roles for whom the attribute is required.
	Roles []string `json:"roles,omitempty"`

	// Scopes specifies the scopes when the attribute is required.
	Scopes []string `json:"scopes,omitempty"`
}

// UserProfileAttributeSelector defines model for UserProfileAttributeSelector.
type UserProfileAttributeSelector struct {
	// Scopes specifies the scopes for which the attribute is available.
	Scopes []string `json:"scopes,omitempty"`
}

type UserProfileGroup struct {
	// Name is unique name of the group.
	// +required
	Name string `json:"name"`

	// Annotations specifies the annotations for the group.
	// +optional
	// nullable
	Annotations map[string]string `json:"annotations,omitempty"`

	// DisplayDescription specifies a user-friendly name for the group that should be used when rendering a group of attributes in user-facing forms.
	DisplayDescription string `json:"displayDescription,omitempty"`

	// DisplayHeader specifies a text that should be used as a header when rendering user-facing forms.
	DisplayHeader string `json:"displayHeader,omitempty"`
}

type SMTP struct {
	// Template specifies the email template configuration.
	// +required
	Template EmailTemplate `json:"template"`

	// Connection specifies the email connection configuration.
	// +required
	Connection EmailConnection `json:"connection"`
}

// +kubebuilder:validation:XValidation:rule="has(self.from) != has(self.fromRef)",message="exactly one of from or fromRef must be set"
type EmailTemplate struct {
	// From specifies the sender email address.
	// Set either from or fromRef.
	// +optional
	From string `json:"from,omitempty"`

	// FromRef reads the sender email address from a key in a ConfigMap or a Secret.
	// Set either from or fromRef.
	// +optional
	// +kubebuilder:validation:XValidation:rule="has(self.configMapKeyRef) != has(self.secretKeyRef)",message="exactly one of configMapKeyRef or secretKeyRef must be set"
	FromRef *SourceRef `json:"fromRef,omitempty"`

	// FromDisplayName specifies the sender display for sender email address.
	// +optional
	FromDisplayName string `json:"fromDisplayName,omitempty"`

	// ReplyTo specifies the reply-to email address.
	// +optional
	ReplyTo string `json:"replyTo,omitempty"`

	// ReplyToDisplayName specifies display name for reply-to email address.
	// +optional
	ReplyToDisplayName string `json:"replyToDisplayName,omitempty"`

	// EnvelopeFrom is an email address used for bounces .
	// +optional
	EnvelopeFrom string `json:"envelopeFrom,omitempty"`
}

// +kubebuilder:validation:XValidation:rule="has(self.host) != has(self.hostRef)",message="exactly one of host or hostRef must be set"
// +kubebuilder:validation:XValidation:rule="!(has(self.port) && has(self.portRef))",message="port and portRef are mutually exclusive"
type EmailConnection struct {
	// Host specifies the email server host.
	// Set either host or hostRef.
	// +optional
	Host string `json:"host,omitempty"`

	// HostRef reads the email server host from a key in a ConfigMap or a Secret.
	// Set either host or hostRef. The resolved value is checked against the allowed
	// destination hosts like host.
	// +optional
	// +kubebuilder:validation:XValidation:rule="has(self.configMapKeyRef) != has(self.secretKeyRef)",message="exactly one of configMapKeyRef or secretKeyRef must be set"
	HostRef *SourceRef `json:"hostRef,omitempty"`

	// Port specifies the email server port.
	// If neither port nor portRef is set, Keycloak uses 465 when SSL is enabled and 25 otherwise.
	// Set it explicitly for STARTTLS submission, typically 587.
	// +optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port *int `json:"port,omitempty"`

	// PortRef reads the email server port from a key in a ConfigMap or a Secret.
	// The value must be a decimal number from 1 to 65535. Mutually exclusive with port.
	// +optional
	// +kubebuilder:validation:XValidation:rule="has(self.configMapKeyRef) != has(self.secretKeyRef)",message="exactly one of configMapKeyRef or secretKeyRef must be set"
	PortRef *SourceRef `json:"portRef,omitempty"`

	// EnableSSL specifies if SSL is enabled.
	EnableSSL bool `json:"enableSSL,omitempty"`

	// EnableStartTLS specifies if StartTLS is enabled.
	EnableStartTLS bool `json:"enableStartTLS,omitempty"`

	// Authentication specifies the email authentication configuration.
	// +optional
	Authentication *EmailAuthentication `json:"authentication,omitempty"`
}

type EmailAuthentication struct {
	// Username specifies login username.
	// +required
	Username SourceRefOrVal `json:"username"`

	// Password specifies login password.
	// +required
	Password SourceRef `json:"password"`
}

type RealmSessions struct {
	// SSOSessionSettings defines the SSO session settings for the realm.
	// +optional
	SSOSessionSettings *RealmSSOSessionSettings `json:"ssoSessionSettings,omitempty"`

	// SSOOfflineSessionSettings defines the SSO offline session settings for the realm.
	// +optional
	SSOOfflineSessionSettings *RealmSSOOfflineSessionSettings `json:"ssoOfflineSessionSettings,omitempty"`

	// SSOLoginSettings defines the SSO login settings for the realm.
	// +optional
	SSOLoginSettings *RealmSSOLoginSettings `json:"ssoLoginSettings,omitempty"`
}

// RealmSSOSessionSettings defines the SSO session settings for the realm.
type RealmSSOSessionSettings struct {
	// IdleTimeout represents the time a session is allowed to be idle before it expires.
	// Tokens and browser sessions are invalidated when a session is expired.
	// +optional
	// +kubebuilder:default=1800
	IdleTimeout int `json:"idleTimeout,omitempty"`

	// MaxLifespan represents the max time before a session is expired.
	// Tokens and browser sessions are invalidated when a session is expired.
	// +optional
	// +kubebuilder:default=36000
	MaxLifespan int `json:"maxLifespan,omitempty"`

	// IdleTimeoutRememberMe represents the time a session is allowed to be idle before it expires.
	// Tokens and browser sessions are invalidated when a session is expired.
	// If not set it uses the standard ssoSessionIdle value.
	// +optional
	// +kubebuilder:default=0
	IdleTimeoutRememberMe int `json:"idleTimeoutRememberMe,omitempty"`

	// MaxLifespanRememberMe represents the max time before a session is expired when a user has set the remember me option.
	// Tokens and browser sessions are invalidated when a session is expired.
	// If not set it uses the standard ssoSessionMax value.
	// +optional
	// +kubebuilder:default=0
	MaxLifespanRememberMe int `json:"maxLifespanRememberMe,omitempty"`
}

// RealmSSOOfflineSessionSettings defines the SSO offline session settings for the realm.
type RealmSSOOfflineSessionSettings struct {
	// IdleTimeout represents the time an offline session is allowed to be idle before it expires.
	// You need to use offline token to refresh at least once within this period; otherwise offline session will expire.
	// +optional
	// +kubebuilder:default=2592000
	IdleTimeout int `json:"idleTimeout,omitempty"`

	// MaxLifespanEnabled enables the offline session maximum lifetime.
	// +optional
	// +kubebuilder:default=false
	MaxLifespanEnabled bool `json:"maxLifespanEnabled,omitempty"`

	// MaxLifespan represents the max time before an offline session is expired regardless of activity.
	// +optional
	// +kubebuilder:default=5184000
	MaxLifespan int `json:"maxLifespan,omitempty"`
}

// RealmEventConfig is the configuration for events in the realm.
type RealmEventConfig struct {
	// AdminEventsDetailsEnabled indicates whether to enable detailed admin events.
	// +nullable
	// +optional
	AdminEventsDetailsEnabled *bool `json:"adminEventsDetailsEnabled,omitempty"`

	// AdminEventsEnabled indicates whether to enable admin events.
	// +nullable
	// +optional
	AdminEventsEnabled *bool `json:"adminEventsEnabled,omitempty"`

	// AdminEventsExpiration sets the expiration for events in seconds.
	// Expired events are periodically deleted from the database.
	// +nullable
	// +optional
	AdminEventsExpiration *int `json:"adminEventsExpiration,omitempty"`

	// EnabledEventTypes is a list of event types to enable.
	// +optional
	// +nullable
	// +listType=set
	EnabledEventTypes []string `json:"enabledEventTypes,omitempty"`

	// EventsEnabled indicates whether to enable events.
	// +nullable
	// +optional
	EventsEnabled *bool `json:"eventsEnabled,omitempty"`

	// EventsExpiration is the number of seconds after which events expire.
	// +nullable
	// +optional
	EventsExpiration *int `json:"eventsExpiration,omitempty"`

	// EventsListeners is a list of event listeners to enable.
	// +optional
	// +nullable
	// +listType=set
	EventsListeners []string `json:"eventsListeners,omitempty"`
}

// BruteForceDetection is the configuration for brute force attack detection in the realm.
type BruteForceDetection struct {
	// BruteForceProtected enables/disables brute force detection for the realm.
	// +nullable
	// +optional
	BruteForceProtected *bool `json:"bruteForceProtected,omitempty"`

	// BruteForceStrategy determines how the failure count and wait time are calculated once detection triggers.
	// +optional
	// +kubebuilder:validation:Enum=LINEAR;MULTIPLE
	BruteForceStrategy string `json:"bruteForceStrategy,omitempty"`

	// PermanentLockout locks a user out permanently once the failure threshold is exceeded, requiring admin intervention to unlock.
	// +nullable
	// +optional
	PermanentLockout *bool `json:"permanentLockout,omitempty"`

	// MaxFailureWaitSeconds is the max time, in seconds, a user is locked out for.
	// +nullable
	// +optional
	MaxFailureWaitSeconds *int `json:"maxFailureWaitSeconds,omitempty"`

	// MinimumQuickLoginWaitSeconds is the wait time applied when a "quick" failure occurs (a failure soon after the previous one).
	// +nullable
	// +optional
	MinimumQuickLoginWaitSeconds *int `json:"minimumQuickLoginWaitSeconds,omitempty"`

	// WaitIncrementSeconds is the amount of time added to the lockout wait for each subsequent failure.
	// +nullable
	// +optional
	WaitIncrementSeconds *int `json:"waitIncrementSeconds,omitempty"`

	// QuickLoginCheckMilliSeconds is the time window, in milliseconds, within which a login failure is considered a "quick" failure.
	// +nullable
	// +optional
	QuickLoginCheckMilliSeconds *int64 `json:"quickLoginCheckMilliSeconds,omitempty"`

	// MaxDeltaTimeSeconds is the time period, in seconds, over which failures are tracked before the counter resets.
	// +nullable
	// +optional
	MaxDeltaTimeSeconds *int `json:"maxDeltaTimeSeconds,omitempty"`

	// FailureFactor is the number of login failures before an account is locked out.
	// +nullable
	// +optional
	FailureFactor *int `json:"failureFactor,omitempty"`

	// MaxTemporaryLockouts is the number of temporary lockouts allowed before the account is locked out permanently.
	// A value of 0 disables permanent lockout after temporary lockouts.
	// +nullable
	// +optional
	MaxTemporaryLockouts *int `json:"maxTemporaryLockouts,omitempty"`
}

// RealmSSOLoginSettings defines the SSO login settings for the realm.
type RealmSSOLoginSettings struct {
	// AccessCodeLifespanLogin represents the max time a user has to complete a login. This is recommended to be relatively long, such as 30 minutes or more.
	// +optional
	// +kubebuilder:default=1800
	AccessCodeLifespanLogin int `json:"accessCodeLifespanLogin,omitempty"`

	// AccessCodeLifespanUserAction represents the max time a user has to complete login related actions like update password or configure totp. This is recommended to be relatively long, such as 5 minutes or more.
	// +optional
	// +kubebuilder:default=300
	AccessCodeLifespanUserAction int `json:"accessCodeLifespanUserAction,omitempty"`
}
