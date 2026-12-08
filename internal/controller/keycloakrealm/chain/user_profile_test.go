package chain

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	keycloakapimocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

func TestUserProfileConfigSpecToModel(t *testing.T) {
	tests := []struct {
		name string
		spec *common.UserProfileConfig
		want keycloakapi.UserProfileConfig
	}{
		{
			name: "should convert spec to model",
			spec: &common.UserProfileConfig{
				UnmanagedAttributePolicy: "ENABLED",
				Attributes: []common.UserProfileAttribute{
					{
						DisplayName: "Attribute 1",
						Group:       "test-group",
						Name:        "attr1",
						Multivalued: true,
						Permissions: &common.UserProfileAttributePermissions{
							Edit: []string{"edit"},
							View: []string{"view"},
						},
						Required: &common.UserProfileAttributeRequired{
							Roles:  []string{"role"},
							Scopes: []string{"scope"},
						},
						Selector: &common.UserProfileAttributeSelector{
							Scopes: []string{"scope"},
						},
						Annotations: map[string]string{
							"inputType": "text",
						},
						Validations: map[string]map[string]common.UserProfileAttributeValidation{
							"email": {
								"max-local-length": {
									IntVal: 64,
								},
							},
							"local-date": {},
							"multivalued": {
								"min": {
									StringVal: "1",
								},
								"max": {
									StringVal: "10",
								},
							},
							"options": {
								"options": {
									SliceVal: []string{"option1", "option2"},
								},
							},
						},
					},
				},
				Groups: []common.UserProfileGroup{
					{
						Annotations:        map[string]string{"group": "test"},
						DisplayDescription: "Group description",
						DisplayHeader:      "Group header",
						Name:               "Group",
					},
				},
			},
			want: keycloakapi.UserProfileConfig{
				UnmanagedAttributePolicy: ptr.To(keycloakapi.UnmanagedAttributePolicy("ENABLED")),
				Attributes: &[]keycloakapi.UserProfileAttribute{
					{
						DisplayName: ptr.To("Attribute 1"),
						Group:       ptr.To("test-group"),
						Name:        ptr.To("attr1"),
						Multivalued: ptr.To(true),
						Permissions: &keycloakapi.UserProfileAttributePermissions{
							Edit: &[]string{"edit"},
							View: &[]string{"view"},
						},
						Required: &keycloakapi.UserProfileAttributeRequired{
							Roles:  &[]string{"role"},
							Scopes: &[]string{"scope"},
						},
						Selector: &keycloakapi.UserProfileAttributeSelector{
							Scopes: &[]string{"scope"},
						},
						Annotations: &map[string]any{
							"inputType": "text",
						},
						Validations: &map[string]map[string]any{
							"email": {
								"max-local-length": 64,
							},
							"local-date": {},
							"multivalued": {
								"min": "1",
								"max": "10",
							},
							"options": {
								"options": []string{"option1", "option2"},
							},
						},
					},
				},
				Groups: &[]keycloakapi.UserProfileGroup{
					{
						Annotations:        &map[string]any{"group": "test"},
						DisplayDescription: ptr.To("Group description"),
						DisplayHeader:      ptr.To("Group header"),
						Name:               ptr.To("Group"),
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := userProfileConfigSpecToModel(tt.spec)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestUserProfileConfigAttributeSpecToModel_OmittedLists(t *testing.T) {
	want := func(mutate func(*keycloakapi.UserProfileAttribute)) keycloakapi.UserProfileAttribute {
		attr := keycloakapi.UserProfileAttribute{
			DisplayName: ptr.To(""),
			Name:        ptr.To("a"),
			Multivalued: ptr.To(false),
			Annotations: &map[string]any{},
			Validations: &map[string]map[string]any{},
		}
		mutate(&attr)

		return attr
	}

	tests := []struct {
		name string
		spec common.UserProfileAttribute
		want keycloakapi.UserProfileAttribute
	}{
		{
			name: "view set, edit omitted",
			spec: common.UserProfileAttribute{
				Name:        "a",
				Permissions: &common.UserProfileAttributePermissions{View: []string{"admin", "user"}},
			},
			want: want(func(a *keycloakapi.UserProfileAttribute) {
				a.Permissions = &keycloakapi.UserProfileAttributePermissions{
					Edit: ptr.To([]string{}),
					View: ptr.To([]string{"admin", "user"}),
				}
			}),
		},
		{
			name: "edit set, view omitted",
			spec: common.UserProfileAttribute{
				Name:        "a",
				Permissions: &common.UserProfileAttributePermissions{Edit: []string{"admin"}},
			},
			want: want(func(a *keycloakapi.UserProfileAttribute) {
				a.Permissions = &keycloakapi.UserProfileAttributePermissions{
					Edit: ptr.To([]string{"admin"}),
					View: ptr.To([]string{}),
				}
			}),
		},
		{
			name: "empty permissions",
			spec: common.UserProfileAttribute{
				Name:        "a",
				Permissions: &common.UserProfileAttributePermissions{},
			},
			want: want(func(a *keycloakapi.UserProfileAttribute) {
				a.Permissions = &keycloakapi.UserProfileAttributePermissions{
					Edit: ptr.To([]string{}),
					View: ptr.To([]string{}),
				}
			}),
		},
		{
			name: "explicit empty edit",
			spec: common.UserProfileAttribute{
				Name: "a",
				Permissions: &common.UserProfileAttributePermissions{
					Edit: []string{},
					View: []string{"admin"},
				},
			},
			want: want(func(a *keycloakapi.UserProfileAttribute) {
				a.Permissions = &keycloakapi.UserProfileAttributePermissions{
					Edit: ptr.To([]string{}),
					View: ptr.To([]string{"admin"}),
				}
			}),
		},
		{
			name: "required roles only",
			spec: common.UserProfileAttribute{
				Name:     "a",
				Required: &common.UserProfileAttributeRequired{Roles: []string{"user"}},
			},
			want: want(func(a *keycloakapi.UserProfileAttribute) {
				a.Required = &keycloakapi.UserProfileAttributeRequired{Roles: ptr.To([]string{"user"})}
			}),
		},
		{
			name: "required scopes only",
			spec: common.UserProfileAttribute{
				Name:     "a",
				Required: &common.UserProfileAttributeRequired{Scopes: []string{"email"}},
			},
			want: want(func(a *keycloakapi.UserProfileAttribute) {
				a.Required = &keycloakapi.UserProfileAttributeRequired{Scopes: ptr.To([]string{"email"})}
			}),
		},
		{
			name: "empty required",
			spec: common.UserProfileAttribute{Name: "a", Required: &common.UserProfileAttributeRequired{}},
			want: want(func(a *keycloakapi.UserProfileAttribute) {
				a.Required = &keycloakapi.UserProfileAttributeRequired{}
			}),
		},
		{
			name: "empty selector",
			spec: common.UserProfileAttribute{Name: "a", Selector: &common.UserProfileAttributeSelector{}},
			want: want(func(a *keycloakapi.UserProfileAttribute) {
				a.Selector = &keycloakapi.UserProfileAttributeSelector{}
			}),
		},
		{
			name: "explicit empty required roles",
			spec: common.UserProfileAttribute{
				Name:     "a",
				Required: &common.UserProfileAttributeRequired{Roles: []string{}},
			},
			want: want(func(a *keycloakapi.UserProfileAttribute) {
				a.Required = &keycloakapi.UserProfileAttributeRequired{}
			}),
		},
		{
			name: "explicit empty required scopes",
			spec: common.UserProfileAttribute{
				Name:     "a",
				Required: &common.UserProfileAttributeRequired{Scopes: []string{}},
			},
			want: want(func(a *keycloakapi.UserProfileAttribute) {
				a.Required = &keycloakapi.UserProfileAttributeRequired{}
			}),
		},
		{
			name: "explicit empty selector scopes",
			spec: common.UserProfileAttribute{
				Name:     "a",
				Selector: &common.UserProfileAttributeSelector{Scopes: []string{}},
			},
			want: want(func(a *keycloakapi.UserProfileAttribute) {
				a.Selector = &keycloakapi.UserProfileAttributeSelector{}
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := userProfileConfigAttributeSpecToModel(&tt.spec)

			require.Equal(t, tt.want, got)
		})
	}
}

// userProfileFromJSON decodes a user profile in the form Keycloak returns it.
func userProfileFromJSON(t *testing.T, raw string) *keycloakapi.UserProfileConfig {
	t.Helper()

	profile := &keycloakapi.UserProfileConfig{}
	require.NoError(t, json.Unmarshal([]byte(raw), profile))

	return profile
}

// storedAttribute is an attribute as Keycloak returns it; facet is a JSON object member or empty.
func storedAttribute(facet string) string {
	if facet != "" {
		facet = "," + facet
	}

	return `{"name":"a","displayName":"","validations":{},"annotations":{},"multivalued":false` + facet + `}`
}

func TestProcessUserProfile(t *testing.T) {
	tests := []struct {
		name string
		spec common.UserProfileAttribute
		// live is the attribute JSON Keycloak returns.
		live string
		// wantUpdate is nil when no write is expected; UpdateUsersProfile is then not stubbed.
		wantUpdate func(t *testing.T, got keycloakapi.UserProfileAttribute)
	}{
		{
			name: "view set, edit omitted — no update",
			spec: common.UserProfileAttribute{
				Name:        "a",
				Permissions: &common.UserProfileAttributePermissions{View: []string{"admin", "user"}},
			},
			live: storedAttribute(`"permissions":{"view":["admin","user"],"edit":[]}`),
		},
		{
			name: "edit set, view omitted — no update",
			spec: common.UserProfileAttribute{
				Name:        "a",
				Permissions: &common.UserProfileAttributePermissions{Edit: []string{"admin"}},
			},
			live: storedAttribute(`"permissions":{"view":[],"edit":["admin"]}`),
		},
		{
			name: "empty permissions — no update",
			spec: common.UserProfileAttribute{
				Name:        "a",
				Permissions: &common.UserProfileAttributePermissions{},
			},
			live: storedAttribute(`"permissions":{"view":[],"edit":[]}`),
		},
		{
			name: "required roles only — no update",
			spec: common.UserProfileAttribute{
				Name:     "a",
				Required: &common.UserProfileAttributeRequired{Roles: []string{"user"}},
			},
			live: storedAttribute(`"required":{"roles":["user"]}`),
		},
		{
			name: "required scopes only — no update",
			spec: common.UserProfileAttribute{
				Name:     "a",
				Required: &common.UserProfileAttributeRequired{Scopes: []string{"email"}},
			},
			live: storedAttribute(`"required":{"scopes":["email"]}`),
		},
		{
			name: "empty required — no update",
			spec: common.UserProfileAttribute{Name: "a", Required: &common.UserProfileAttributeRequired{}},
			live: storedAttribute(`"required":{}`),
		},
		{
			name: "empty selector — no update",
			spec: common.UserProfileAttribute{Name: "a", Selector: &common.UserProfileAttributeSelector{}},
			live: storedAttribute(`"selector":{}`),
		},
		{
			name: "empty required roles — no update",
			spec: common.UserProfileAttribute{
				Name:     "a",
				Required: &common.UserProfileAttributeRequired{Roles: []string{}},
			},
			live: storedAttribute(`"required":{}`),
		},
		{
			name: "edit dropped from spec: one update with empty edit",
			spec: common.UserProfileAttribute{
				Name:        "a",
				Permissions: &common.UserProfileAttributePermissions{View: []string{"admin"}},
			},
			live: storedAttribute(`"permissions":{"view":["admin"],"edit":["admin"]}`),
			wantUpdate: func(t *testing.T, got keycloakapi.UserProfileAttribute) {
				t.Helper()

				require.Equal(t, &keycloakapi.UserProfileAttributePermissions{
					Edit: ptr.To([]string{}),
					View: ptr.To([]string{"admin"}),
				}, got.Permissions)
			},
		},
		{
			name: "permissions in another order than Keycloak keeps them — no update",
			spec: common.UserProfileAttribute{
				Name: "a",
				Permissions: &common.UserProfileAttributePermissions{
					Edit: []string{"admin"},
					View: []string{"user", "admin"},
				},
			},
			live: storedAttribute(`"permissions":{"view":["admin","user"],"edit":["admin"]}`),
		},
		{
			name: "duplicate role — no update",
			spec: common.UserProfileAttribute{
				Name:     "a",
				Required: &common.UserProfileAttributeRequired{Roles: []string{"user", "user"}, Scopes: []string{"email"}},
			},
			live: storedAttribute(`"required":{"roles":["user"],"scopes":["email"]}`),
		},
		{
			name: "selector scopes in another order — no update",
			spec: common.UserProfileAttribute{
				Name:     "a",
				Selector: &common.UserProfileAttributeSelector{Scopes: []string{"profile", "email"}},
			},
			live: storedAttribute(`"selector":{"scopes":["email","profile"]}`),
		},
		{
			name: "edit in another order — no update",
			spec: common.UserProfileAttribute{
				Name:        "a",
				Permissions: &common.UserProfileAttributePermissions{Edit: []string{"user", "admin"}},
			},
			live: storedAttribute(`"permissions":{"view":[],"edit":["admin","user"]}`),
		},
		{
			name: "required scopes in another order — no update",
			spec: common.UserProfileAttribute{
				Name:     "a",
				Required: &common.UserProfileAttributeRequired{Scopes: []string{"profile", "email"}},
			},
			live: storedAttribute(`"required":{"scopes":["email","profile"]}`),
		},
		{
			name: "view narrowed in spec: one update with the spec list",
			spec: common.UserProfileAttribute{
				Name: "a",
				Permissions: &common.UserProfileAttributePermissions{
					Edit: []string{"admin"},
					View: []string{"admin"},
				},
			},
			live: storedAttribute(`"permissions":{"view":["admin","user"],"edit":["admin"]}`),
			wantUpdate: func(t *testing.T, got keycloakapi.UserProfileAttribute) {
				t.Helper()

				require.Equal(t, &keycloakapi.UserProfileAttributePermissions{
					Edit: ptr.To([]string{"admin"}),
					View: ptr.To([]string{"admin"}),
				}, got.Permissions)
			},
		},
		{
			name: "stored attribute without permissions: one update with the spec lists",
			spec: common.UserProfileAttribute{
				Name:        "a",
				Permissions: &common.UserProfileAttributePermissions{View: []string{"admin"}},
			},
			live: storedAttribute(""),
			wantUpdate: func(t *testing.T, got keycloakapi.UserProfileAttribute) {
				t.Helper()

				require.Equal(t, &keycloakapi.UserProfileAttributePermissions{
					Edit: ptr.To([]string{}),
					View: ptr.To([]string{"admin"}),
				}, got.Permissions)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsers := keycloakapimocks.NewMockUsersClient(t)

			mockUsers.On("GetUsersProfile", mock.Anything, "realm").
				Return(userProfileFromJSON(t, `{"attributes":[`+tt.live+`],"groups":[]}`), nil, nil)

			if tt.wantUpdate != nil {
				mockUsers.On("UpdateUsersProfile", mock.Anything, "realm", mock.Anything).
					Run(func(args mock.Arguments) {
						sent, ok := args.Get(2).(keycloakapi.UserProfileConfig)
						require.True(t, ok)
						require.NotNil(t, sent.Attributes)
						require.Len(t, *sent.Attributes, 1)

						tt.wantUpdate(t, (*sent.Attributes)[0])
					}).
					Return(&keycloakapi.UserProfileConfig{}, nil, nil).
					Once()
			}

			err := ProcessUserProfile(
				ctrl.LoggerInto(context.Background(), logr.Discard()),
				"realm",
				&common.UserProfileConfig{Attributes: []common.UserProfileAttribute{tt.spec}},
				&keycloakapi.KeycloakClient{Users: mockUsers},
			)
			require.NoError(t, err)
		})
	}
}

func TestUserProfile_ServeRequest(t *testing.T) {
	tests := []struct {
		name    string
		realm   *keycloakApi.KeycloakRealm
		kClient func(t *testing.T) *keycloakapi.KeycloakClient
		wantErr require.ErrorAssertionFunc
	}{
		{
			name: "should update user profile successfully",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "realm",
					UserProfileConfig: &common.UserProfileConfig{
						UnmanagedAttributePolicy: "ENABLED",
						Attributes: []common.UserProfileAttribute{
							{
								DisplayName: "Attribute 2",
								Group:       "test-group",
								Name:        "attr2",
							},
						},
						Groups: []common.UserProfileGroup{
							{
								Name: "test-group2",
							},
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				mockUsers := keycloakapimocks.NewMockUsersClient(t)

				mockUsers.On("GetUsersProfile", mock.Anything, "realm").
					Return(&keycloakapi.UserProfileConfig{
						Attributes: &[]keycloakapi.UserProfileAttribute{
							{
								DisplayName: ptr.To("Attribute 1"),
								Group:       ptr.To("test-group"),
								Name:        ptr.To("attr1"),
							},
						},
						Groups: &[]keycloakapi.UserProfileGroup{
							{
								Name:               ptr.To("test-group"),
								DisplayDescription: ptr.To("Group description"),
								DisplayHeader:      ptr.To("Group header"),
							},
						},
					}, nil, nil)

				mockUsers.On("UpdateUsersProfile", mock.Anything, "realm", mock.Anything).
					Return(&keycloakapi.UserProfileConfig{}, nil, nil)

				return &keycloakapi.KeycloakClient{Users: mockUsers}
			},
			wantErr: require.NoError,
		},
		{
			name:  "empty user profile config",
			realm: &keycloakApi.KeycloakRealm{},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				return nil
			},
			wantErr: require.NoError,
		},
		{
			// GetUsersProfile returns exactly what the merge would produce, so
			// UpdateUsersProfile is intentionally not stubbed here.
			name: "user profile already in sync — no update",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "realm",
					UserProfileConfig: &common.UserProfileConfig{
						UnmanagedAttributePolicy: "ADMIN_VIEW",
						Attributes: []common.UserProfileAttribute{
							{
								DisplayName: "Attribute 1",
								Name:        "attr1",
							},
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				mockUsers := keycloakapimocks.NewMockUsersClient(t)

				mockUsers.On("GetUsersProfile", mock.Anything, "realm").
					Return(&keycloakapi.UserProfileConfig{
						UnmanagedAttributePolicy: ptr.To(keycloakapi.UnmanagedAttributePolicy("ADMIN_VIEW")),
						Attributes: &[]keycloakapi.UserProfileAttribute{
							{
								DisplayName: ptr.To("Attribute 1"),
								Name:        ptr.To("attr1"),
								Multivalued: ptr.To(false),
								Annotations: &map[string]any{},
								Validations: &map[string]map[string]any{},
							},
						},
						Groups: &[]keycloakapi.UserProfileGroup{},
					}, nil, nil)

				return &keycloakapi.KeycloakClient{Users: mockUsers}
			},
			wantErr: require.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := &UserProfile{}
			tt.wantErr(t, a.ServeRequest(
				ctrl.LoggerInto(context.Background(), logr.Discard()),
				tt.realm,
				tt.kClient(t),
			))
		})
	}
}
