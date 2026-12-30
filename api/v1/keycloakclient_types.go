package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"

	"github.com/epam/edp-keycloak-operator/api/common"
)

const (
	ReconciliationStrategyFull    = "full"
	ReconciliationStrategyAddOnly = "addOnly"
	// ClientSecretKey is a key for client secret in secret data.
	ClientSecretKey = "clientSecret"
)

// KeycloakClientAdvancedSettings contains advanced client configuration options.
type KeycloakClientAdvancedSettings struct {
	// AccessTokenLifespan is the access token lifespan in seconds for this client.
	// Overrides the realm-level access token lifespan.
	// If not set, the realm default is used.
	// +optional
	// +kubebuilder:validation:Minimum=0
	AccessTokenLifespan *int `json:"accessTokenLifespan,omitempty"`
}

// KeycloakClientSpec defines the desired state of KeycloakClient.
type KeycloakClientSpec struct {
	// ClientId is a unique keycloak client ID referenced in URI and tokens.
	// +kubebuilder:validation:MinLength=1
	ClientId string `json:"clientId"`

	// RealmRef is reference to Realm custom resource.
	// +required
	RealmRef common.RealmRef `json:"realmRef"`

	// Secret is kubernetes secret name where the client's secret will be stored.
	// Secret should have the following format: $secretName:secretKey.
	// If not specified, a client secret will be generated and stored in a secret with the name keycloak-client-{metadata.name}-secret.
	// If keycloak client is public, secret property will be ignored.
	// +optional
	// +kubebuilder:example="$keycloak-secret:client_secret"
	Secret string `json:"secret,omitempty"`

	// RealmRoles is a list of realm roles to create in the client's realm.
	// A role is created only if it does not exist; an existing role is never updated, and removing
	// an entry does not delete the role. The roles are not assigned to the client.
	//
	// Deprecated: use KeycloakRealmRole instead; it takes over a role created by this field.
	// This field will be removed in a future API version.
	// +nullable
	// +optional
	RealmRoles *[]RealmRole `json:"realmRoles,omitempty"`

	// Public is a flag to set client as public.
	// +optional
	Public bool `json:"public,omitempty"`

	// WebUrl is a client web url.
	// +optional
	WebUrl string `json:"webUrl,omitempty"`

	// AdminUrl is client admin url.
	// If empty - WebUrl will be used.
	// +optional
	AdminUrl string `json:"adminUrl,omitempty"`

	// HomeUrl is a client home url.
	// +optional
	HomeUrl string `json:"homeUrl,omitempty"`

	// Protocol is a client protocol.
	// +nullable
	// +optional
	Protocol *string `json:"protocol,omitempty"`

	// Attributes is a map of client attributes.
	// +nullable
	// +optional
	// +kubebuilder:default={"post.logout.redirect.uris": "+"}
	Attributes map[string]string `json:"attributes,omitempty"`

	// DirectAccess is a flag to set client as direct access.
	// +optional
	DirectAccess bool `json:"directAccess,omitempty"`

	// AdvancedProtocolMappers is a flag to enable advanced protocol mappers.
	// +optional
	AdvancedProtocolMappers bool `json:"advancedProtocolMappers,omitempty"`

	// ClientRoles is a list of client roles names assigned to client.
	// Deprecated: Use ClientRolesV2 instead.
	// +nullable
	// +optional
	ClientRoles []string `json:"clientRoles,omitempty"`

	// ClientRolesV2 is a list of client roles assigned to client.
	// +nullable
	// +optional
	ClientRolesV2 []ClientRole `json:"clientRolesV2,omitempty"`

	// ProtocolMappers is a list of protocol mappers assigned to client.
	// Omit the field to leave the client's protocol mappers unmanaged; set it to an empty list to
	// remove every protocol mapper. When set, a mapper not listed is removed unless
	// reconciliationStrategy is addOnly.
	// +nullable
	// +optional
	ProtocolMappers *[]ProtocolMapper `json:"protocolMappers,omitempty"`

	// ServiceAccount is a service account configuration.
	// +nullable
	// +optional
	ServiceAccount *ServiceAccount `json:"serviceAccount,omitempty"`

	// FrontChannelLogout is a flag to enable front channel logout.
	// +optional
	FrontChannelLogout bool `json:"frontChannelLogout,omitempty"`

	// ReconciliationStrategy is a strategy to reconcile client.
	// +kubebuilder:validation:Enum=full;addOnly
	// +optional
	ReconciliationStrategy string `json:"reconciliationStrategy,omitempty"`

	// DefaultClientScopes is a list of client scope names linked to the client as default scopes.
	// Omit the field to leave the default client scopes unmanaged.
	// With reconciliationStrategy full, the client keeps exactly the listed default scopes:
	// every other default scope is unlinked, including scopes Keycloak linked itself, such as the realm
	// defaults and service_account of a service-account client. An empty list unlinks every default scope.
	// A listed scope linked as optional moves to default only in full mode with optionalClientScopes set;
	// otherwise it stays optional and the ClientScopesSynced message names it.
	// With addOnly the listed scopes are linked and none is unlinked.
	// The scopes must exist; create them with KeycloakClientScope. Names must not be empty or in both lists.
	// +nullable
	// +optional
	DefaultClientScopes *[]string `json:"defaultClientScopes,omitempty"`

	// OptionalClientScopes is a list of client scope names linked to the client as optional scopes.
	// Omit the field to leave the optional client scopes unmanaged.
	// With reconciliationStrategy full, the client keeps exactly the listed optional scopes:
	// every other optional scope is unlinked, including scopes Keycloak linked itself, such as the realm
	// optional scopes. An empty list unlinks every optional scope.
	// A listed scope linked as default moves to optional only in full mode with defaultClientScopes set;
	// otherwise it stays default and the ClientScopesSynced message names it.
	// Keycloak moves service_account back to default on every client update of a service-account client;
	// list it in defaultClientScopes.
	// With addOnly the listed scopes are linked and none is unlinked.
	// The scopes must exist; create them with KeycloakClientScope. Names must not be empty or in both lists.
	// +nullable
	// +optional
	OptionalClientScopes *[]string `json:"optionalClientScopes,omitempty"`

	// RedirectUris is a list of valid URI pattern a browser can redirect to after a successful login.
	// Simple wildcards are allowed such as 'https://example.com/*'.
	// Relative path can be specified too, such as /my/relative/path/*. Relative paths are relative to the client root URL.
	// Omit the field to use spec.webUrl + "/*"; without spec.webUrl Keycloak keeps its current list.
	// Set it to an empty list to remove every redirect URI.
	// With reconciliationStrategy addOnly, the listed URIs are added, URIs Keycloak already holds are kept,
	// and an empty list changes nothing. The value derived from spec.webUrl is added the same way;
	// after a spec.webUrl change the old derived value stays.
	// +nullable
	// +optional
	// +kubebuilder:example={"https://example.com/*", "/my/relative/path/*"}
	RedirectUris *[]string `json:"redirectUris,omitempty"`

	// WebOrigins is a list of allowed CORS origins.
	// To permit all origins of Valid Redirect URIs, add '+'. This does not include the '*' wildcard though.
	// To permit all origins, explicitly add '*'.
	// Omit the field to use spec.webUrl; with the defaulting webhook enabled, [spec.webUrl] is written into the spec.
	// Without spec.webUrl Keycloak keeps its current list.
	// Set it to an empty list to remove every origin.
	// With reconciliationStrategy addOnly, the listed origins are added, origins Keycloak already holds are kept,
	// and an empty list changes nothing. The value derived from spec.webUrl is added the same way;
	// after a spec.webUrl change the old derived value stays.
	// +nullable
	// +optional
	// +kubebuilder:example={"https://example.com/*"}
	WebOrigins *[]string `json:"webOrigins,omitempty"`

	// ImplicitFlowEnabled is a flag to enable support for OpenID Connect redirect based authentication without authorization code.
	// +optional
	ImplicitFlowEnabled bool `json:"implicitFlowEnabled,omitempty"`

	// AuthorizationServicesEnabled enable/disable fine-grained authorization support for a client.
	// +optional
	AuthorizationServicesEnabled bool `json:"authorizationServicesEnabled,omitempty"`

	// AdminFineGrainedPermissionsEnabled enable/disable fine-grained admin permissions for a client.
	// Feature flag admin-fine-grained-authz:v1 should be enabled in Keycloak server.
	// Important: FGAP:V1 Keycloak feature remains in preview and may be deprecated and removed in a future releases.
	// +optional
	AdminFineGrainedPermissionsEnabled bool `json:"adminFineGrainedPermissionsEnabled,omitempty"`

	// BearerOnly is a flag to enable bearer-only.
	// +optional
	BearerOnly bool `json:"bearerOnly,omitempty"`

	// ClientAuthenticatorType is a client authenticator type.
	// +optional
	// +kubebuilder:default="client-secret"
	ClientAuthenticatorType string `json:"clientAuthenticatorType,omitempty"`

	// ConsentRequired is a flag to enable consent.
	// +optional
	ConsentRequired bool `json:"consentRequired,omitempty"`

	// Description is a client description.
	// +optional
	Description string `json:"description,omitempty"`

	// Enabled is a flag to enable client.
	// +optional
	// +kubebuilder:default=true
	Enabled bool `json:"enabled"`

	// FullScopeAllowed is a flag to enable full scope.
	// +optional
	// +kubebuilder:default=true
	FullScopeAllowed bool `json:"fullScopeAllowed"`

	// ScopeMappings lists the roles in this client's scope (dedicated scope). They limit token
	// roles only when fullScopeAllowed is false. Omit the field to leave scope mappings unmanaged.
	// +optional
	ScopeMappings *ScopeMappings `json:"scopeMappings,omitempty"`

	// Name is a client name.
	// +optional
	Name string `json:"name,omitempty"`

	// StandardFlowEnabled is a flag to enable standard flow.
	// +optional
	// +kubebuilder:default=true
	StandardFlowEnabled bool `json:"standardFlowEnabled"`

	// SurrogateAuthRequired is a flag to enable surrogate auth.
	SurrogateAuthRequired bool `json:"surrogateAuthRequired,omitempty"`

	// Authorization is a client authorization configuration.
	// +nullable
	// +optional
	Authorization *Authorization `json:"authorization,omitempty"`

	// KeycloakRealmIdentityProvider shares ScopePermissions and accepts an empty name.

	// Permission is a client permissions configuration
	// +nullable
	// +optional
	// +kubebuilder:validation:XValidation:rule="!has(self.scopePermissions) || self.scopePermissions.all(p, p.name != '')",message="scopePermissions[].name must not be empty",fieldPath=".scopePermissions"
	Permission *AdminFineGrainedPermission `json:"permission,omitempty"`

	// AuthenticationFlowBindingOverrides client auth flow overrides
	// +optional
	AuthenticationFlowBindingOverrides *AuthenticationFlowBindingOverrides `json:"authenticationFlowBindingOverrides,omitempty"`

	// AdvancedSettings contains advanced client configuration.
	// +optional
	AdvancedSettings *KeycloakClientAdvancedSettings `json:"advancedSettings,omitempty"`
}

type ServiceAccount struct {
	// Enabled is a flag to enable service account.
	// +optional
	Enabled bool `json:"enabled,omitempty"`

	// RealmRoles is a list of realm roles assigned to service account.
	// Omit the field to leave the service account's realm roles unmanaged; set it to an empty
	// list to remove every realm role.
	// +nullable
	// +optional
	RealmRoles *[]string `json:"realmRoles,omitempty"`

	// ClientRoles is a list of client roles assigned to service account.
	// +nullable
	// +optional
	ClientRoles []UserClientRole `json:"clientRoles,omitempty"`

	// Attributes is a map of service account attributes.
	// Deprecated: Use AttributesV2 instead.
	// +nullable
	// +optional
	Attributes map[string]string `json:"attributes,omitempty"`

	// AttributesV2 is a map of service account attributes.
	// Each attribute can have multiple values.
	// +nullable
	// +optional
	AttributesV2 map[string][]string `json:"attributesV2,omitempty"`

	// Groups is a list of groups assigned to service account
	// +nullable
	// +optional
	Groups []string `json:"groups,omitempty"`
}

type ScopeMappings struct {
	// RealmRoles is a list of realm role names in the client's scope.
	// Omit the field to leave realm scope mappings unmanaged; set it to an empty list to remove
	// every realm scope mapping. The roles must exist; create them with KeycloakRealmRole.
	// +nullable
	// +optional
	RealmRoles *[]string `json:"realmRoles,omitempty"`

	// ClientRoles lists client roles in the client's scope, per client that owns them.
	// A client not listed keeps its scope mappings. Each clientId appears at most once.
	// +nullable
	// +optional
	ClientRoles []UserClientRole `json:"clientRoles,omitempty"`
}

type UserClientRole struct {
	// ClientID is a client ID.
	// +kubebuilder:validation:MinLength=1
	ClientID string `json:"clientId"`

	// Roles is a list of client roles names assigned to user.
	// Omit the field to leave this client's role mappings unmanaged; set it to an empty list to
	// remove every mapping for the client.
	// +nullable
	// +optional
	Roles *[]string `json:"roles,omitempty"`
}

type ClientRole struct {
	// Name is a client role name.
	// +required
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name,omitempty"`

	// Description is a client role description.
	// +optional
	Description string `json:"description,omitempty"`

	// AssociatedClientRoles is a list of client roles names associated with the current role.
	// These roles won't be created automatically, user should specify them separately in clientRolesV2.
	// +nullable
	// +optional
	AssociatedClientRoles []string `json:"associatedClientRoles,omitempty"`
}

type ProtocolMapper struct {
	// Name is a protocol mapper name.
	// +optional
	Name string `json:"name,omitempty"`

	// Protocol is a protocol name.
	// +optional
	Protocol string `json:"protocol,omitempty"`

	// ProtocolMapper is a protocol mapper name.
	// +optional
	ProtocolMapper string `json:"protocolMapper,omitempty"`

	// Config is a map of protocol mapper configuration.
	// +nullable
	// +optional
	Config map[string]string `json:"config,omitempty"`
}

type RealmRole struct {
	// Name is a realm role name.
	// +optional
	Name string `json:"name,omitempty"`

	// Composite is an existing realm role that the created role is added to as a composite.
	// If a KeycloakRealmRole with composite: true manages it, list the created role in its composites.
	// +optional
	Composite string `json:"composite,omitempty"`
}

type Authorization struct {
	// +listType=set
	// +kubebuilder:validation:items:MinLength=1
	Scopes []string `json:"scopes,omitempty"`

	// +listType=map
	// +listMapKey=name
	Policies []Policy `json:"policies,omitempty"`

	// +listType=map
	// +listMapKey=name
	Permissions []Permission `json:"permissions,omitempty"`

	// +listType=map
	// +listMapKey=name
	Resources []Resource `json:"resources,omitempty"`
}

type AuthenticationFlowBindingOverrides struct {
	Browser     string `json:"browser,omitempty"`
	DirectGrant string `json:"directGrant,omitempty"`
}

type AdminFineGrainedPermission struct {
	// ScopePermissions mapping of scope and the policies attached
	// +optional
	ScopePermissions []ScopePermissions `json:"scopePermissions,omitempty"`
}

type ScopePermissions struct {
	Name string `json:"name"`
	// omitzero: a typed update that drops `policies: []` changes spec.permission and ends validation ratcheting.

	Policies []string `json:"policies,omitzero"`
}

// KeycloakClientStatus defines the observed state of KeycloakClient.
type KeycloakClientStatus struct {
	// +optional
	Value string `json:"value,omitempty"`

	// +optional
	ClientID string `json:"clientId,omitempty"`

	// +optional
	FailureCount int64 `json:"failureCount,omitempty"`

	// ObservedGeneration is the generation last successfully reconciled to Keycloak.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// ConfigSecretsHash is a hash of referenced secret versions from the last successful reconcile; it contains no secret-derived data.
	// +optional
	ConfigSecretsHash string `json:"configSecretsHash,omitempty"`

	// Conditions represent the latest available observations of an object's state.
	// +optional
	// +nullable
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.value",description="Reconciliation status"

// KeycloakClient is the Schema for the keycloak clients API.
type KeycloakClient struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   KeycloakClientSpec   `json:"spec,omitempty"`
	Status KeycloakClientStatus `json:"status,omitempty"`
}

func (in *KeycloakClient) GetFailureCount() int64 {
	return in.Status.FailureCount
}

func (in *KeycloakClient) SetFailureCount(count int64) {
	in.Status.FailureCount = count
}

func (in *KeycloakClient) GetStatus() string {
	return in.Status.Value
}

func (in *KeycloakClient) SetStatus(value string) {
	in.Status.Value = value
}

func (in *KeycloakClient) GetReconciliationStrategy() string {
	if in.Spec.ReconciliationStrategy == "" {
		return ReconciliationStrategyFull
	}

	return in.Spec.ReconciliationStrategy
}

func (in *KeycloakClient) GetRealmRef() common.RealmRef {
	return in.Spec.RealmRef
}

// +kubebuilder:object:root=true

// KeycloakClientList contains a list of KeycloakClient.
type KeycloakClientList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []KeycloakClient `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(GroupVersion, &KeycloakClient{}, &KeycloakClientList{})

		return nil
	})
}
