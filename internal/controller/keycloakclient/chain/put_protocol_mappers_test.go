package chain

import (
	"context"
	"errors"
	"maps"
	"testing"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	keycloakapiMocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

func TestPutProtocolMappers_Serve(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, keycloakApi.AddToScheme(s))
	require.NoError(t, corev1.AddToScheme(s))

	type args struct {
		keycloakClient *keycloakApi.KeycloakClient
		realmName      string
		adapterClient  func(t *testing.T) *keycloakapi.KeycloakClient
	}

	tests := []struct {
		name          string
		args          args
		wantErr       require.ErrorAssertionFunc
		wantCondition *metav1.Condition
	}{
		{
			name: "success with protocol mappers",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId: testClientID,
						RealmRef: common.RealmRef{Name: testRealmName},
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{
							{
								Name:           "test-mapper",
								Protocol:       "openid-connect",
								ProtocolMapper: "oidc-usermodel-property-mapper",
								Config: map[string]string{
									"user.attribute":     "username",
									"claim.name":         "preferred_username",
									"jsonType.label":     "String",
									"id.token.claim":     "true",
									"access.token.claim": "true",
								},
							},
						},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{}, (*keycloakapi.Response)(nil), nil)
					clientsMock.On("CreateClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", mock.Anything).
						Return((*keycloakapi.Response)(nil), nil)

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: require.NoError,
		},
		{
			name: "success with multiple protocol mappers",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId: testClientID,
						RealmRef: common.RealmRef{Name: testRealmName},
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{
							{
								Name:           "username-mapper",
								Protocol:       "openid-connect",
								ProtocolMapper: "oidc-usermodel-property-mapper",
								Config: map[string]string{
									"user.attribute": "username",
									"claim.name":     "preferred_username",
								},
							},
							{
								Name:           "role-mapper",
								Protocol:       "openid-connect",
								ProtocolMapper: "oidc-usermodel-realm-role-mapper",
								Config: map[string]string{
									"claim.name":         "roles",
									"access.token.claim": "true",
								},
							},
						},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{}, (*keycloakapi.Response)(nil), nil)
					clientsMock.On("CreateClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", mock.MatchedBy(func(m keycloakapi.ProtocolMapperRepresentation) bool {
						return m.Name != nil && *m.Name == "username-mapper"
					})).Return((*keycloakapi.Response)(nil), nil)
					clientsMock.On("CreateClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", mock.MatchedBy(func(m keycloakapi.ProtocolMapperRepresentation) bool {
						return m.Name != nil && *m.Name == "role-mapper"
					})).Return((*keycloakapi.Response)(nil), nil)

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: require.NoError,
		},
		{
			name: "success with add-only reconciliation strategy",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId:               testClientID,
						RealmRef:               common.RealmRef{Name: testRealmName},
						ReconciliationStrategy: keycloakApi.ReconciliationStrategyAddOnly,
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{
							{
								Name:           "test-mapper",
								Protocol:       "openid-connect",
								ProtocolMapper: "oidc-usermodel-property-mapper",
								Config: map[string]string{
									"user.attribute": "username",
								},
							},
						},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{
							{Name: ptr.To("ui-mapper"), Id: ptr.To("ui-id")},
						}, (*keycloakapi.Response)(nil), nil)
					clientsMock.On("CreateClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", mock.Anything).
						Return((*keycloakapi.Response)(nil), nil)
					// No DeleteClientProtocolMapper call expected (addOnly)

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: require.NoError,
		},
		{
			name: "nil protocol mappers: no Keycloak call",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId:        testClientID,
						RealmRef:        common.RealmRef{Name: testRealmName},
						ProtocolMappers: nil,
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					return &keycloakapi.KeycloakClient{Clients: keycloakapiMocks.NewMockClientsClient(t)}
				},
			},
			wantErr: require.NoError,
			wantCondition: &metav1.Condition{
				Type:   ConditionProtocolMappersSynced,
				Status: metav1.ConditionTrue,
				Reason: ReasonProtocolMappersSynced,
			},
		},
		{
			name: "nil protocol mappers with addOnly: no Keycloak call",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId:               testClientID,
						RealmRef:               common.RealmRef{Name: testRealmName},
						ReconciliationStrategy: keycloakApi.ReconciliationStrategyAddOnly,
						ProtocolMappers:        nil,
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					return &keycloakapi.KeycloakClient{Clients: keycloakapiMocks.NewMockClientsClient(t)}
				},
			},
			wantErr: require.NoError,
			wantCondition: &metav1.Condition{
				Type:   ConditionProtocolMappersSynced,
				Status: metav1.ConditionTrue,
				Reason: ReasonProtocolMappersSynced,
			},
		},
		{
			name: "empty protocol mappers slice deletes every live mapper",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId:        testClientID,
						RealmRef:        common.RealmRef{Name: testRealmName},
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{
							{Name: ptr.To("ui-mapper"), Id: ptr.To("ui-id")},
						}, (*keycloakapi.Response)(nil), nil)
					clientsMock.On("DeleteClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", "ui-id").
						Return((*keycloakapi.Response)(nil), nil).Once()

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: require.NoError,
			wantCondition: &metav1.Condition{
				Type:   ConditionProtocolMappersSynced,
				Status: metav1.ConditionTrue,
				Reason: ReasonProtocolMappersSynced,
			},
		},
		{
			name: "empty protocol mappers slice with addOnly keeps live mappers",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId:               testClientID,
						RealmRef:               common.RealmRef{Name: testRealmName},
						ReconciliationStrategy: keycloakApi.ReconciliationStrategyAddOnly,
						ProtocolMappers:        &[]keycloakApi.ProtocolMapper{},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{
							{Name: ptr.To("ui-mapper"), Id: ptr.To("ui-id")},
						}, (*keycloakapi.Response)(nil), nil)

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: require.NoError,
		},
		{
			name: "listed mapper is updated and unlisted live mapper is deleted",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId: testClientID,
						RealmRef: common.RealmRef{Name: testRealmName},
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{
							{
								Name:           "test-mapper",
								Protocol:       "openid-connect",
								ProtocolMapper: "oidc-usermodel-property-mapper",
								Config:         map[string]string{"key": "val"},
							},
						},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{
							{Name: ptr.To("test-mapper"), Id: ptr.To("m1")},
							{Name: ptr.To("ui-mapper"), Id: ptr.To("ui-id")},
						}, (*keycloakapi.Response)(nil), nil)
					clientsMock.On("UpdateClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", "m1", mock.Anything).
						Return((*keycloakapi.Response)(nil), nil).Once()
					clientsMock.On("DeleteClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", "ui-id").
						Return((*keycloakapi.Response)(nil), nil).Once()

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: require.NoError,
		},
		{
			name: "success with protocol mapper with empty config",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId: testClientID,
						RealmRef: common.RealmRef{Name: testRealmName},
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{
							{
								Name:           "empty-config-mapper",
								Protocol:       "openid-connect",
								ProtocolMapper: "oidc-audience-mapper",
								Config:         map[string]string{}, // empty config
							},
						},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{}, (*keycloakapi.Response)(nil), nil)
					clientsMock.On("CreateClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", mock.Anything).
						Return((*keycloakapi.Response)(nil), nil)

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: require.NoError,
		},
		{
			name: "success with protocol mapper with nil config",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId: testClientID,
						RealmRef: common.RealmRef{Name: testRealmName},
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{
							{
								Name:           "nil-config-mapper",
								Protocol:       "openid-connect",
								ProtocolMapper: "oidc-audience-mapper",
								Config:         nil, // nil config
							},
						},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{}, (*keycloakapi.Response)(nil), nil)
					clientsMock.On("CreateClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", mock.Anything).
						Return((*keycloakapi.Response)(nil), nil)

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: require.NoError,
		},
		{
			name: "error when GetClientProtocolMappers fails",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId:        testClientID,
						RealmRef:        common.RealmRef{Name: testRealmName},
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return(nil, (*keycloakapi.Response)(nil), errors.New("api error"))

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: func(t require.TestingT, err error, i ...any) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "unable to get existing protocol mappers")
			},
		},
		{
			name: "error when UpdateClientProtocolMapper fails",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId: testClientID,
						RealmRef: common.RealmRef{Name: testRealmName},
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{
							{
								Name:           "test-mapper",
								Protocol:       "openid-connect",
								ProtocolMapper: "oidc-usermodel-property-mapper",
								Config:         map[string]string{"key": "val"},
							},
						},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{
							{Name: ptr.To("test-mapper"), Id: ptr.To("mapper-id")},
						}, (*keycloakapi.Response)(nil), nil)
					clientsMock.On("UpdateClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", "mapper-id", mock.Anything).
						Return((*keycloakapi.Response)(nil), errors.New("update failed"))

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: func(t require.TestingT, err error, i ...any) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "unable to update protocol mapper test-mapper")
			},
		},
		{
			name: "error when DeleteClientProtocolMapper returns non-404 error",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId:        testClientID,
						RealmRef:        common.RealmRef{Name: testRealmName},
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{
							{Name: ptr.To("stale-mapper"), Id: ptr.To("stale-id")},
						}, (*keycloakapi.Response)(nil), nil)
					clientsMock.On("DeleteClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", "stale-id").
						Return((*keycloakapi.Response)(nil), errors.New("server error"))

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: func(t require.TestingT, err error, i ...any) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "unable to delete protocol mapper stale-mapper")
			},
		},
		{
			name: "existing mapper with nil Id skips update",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId: testClientID,
						RealmRef: common.RealmRef{Name: testRealmName},
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{
							{
								Name:           "test-mapper",
								Protocol:       "openid-connect",
								ProtocolMapper: "oidc-usermodel-property-mapper",
								Config:         map[string]string{"key": "val"},
							},
						},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{
							{Name: ptr.To("test-mapper"), Id: nil},
						}, (*keycloakapi.Response)(nil), nil)

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: require.NoError,
		},
		{
			name: "delete skips mapper with nil Id",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId:        testClientID,
						RealmRef:        common.RealmRef{Name: testRealmName},
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{
							{Name: ptr.To("orphan-mapper"), Id: nil},
						}, (*keycloakapi.Response)(nil), nil)

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: require.NoError,
		},
		{
			name: "error when CreateClientProtocolMapper fails",
			args: args{
				keycloakClient: &keycloakApi.KeycloakClient{
					ObjectMeta: metav1.ObjectMeta{
						Name:      testClientName,
						Namespace: testClientNamespace,
					},
					Spec: keycloakApi.KeycloakClientSpec{
						ClientId: testClientID,
						RealmRef: common.RealmRef{Name: testRealmName},
						ProtocolMappers: &[]keycloakApi.ProtocolMapper{
							{
								Name:           "test-mapper",
								Protocol:       "openid-connect",
								ProtocolMapper: "oidc-usermodel-property-mapper",
								Config: map[string]string{
									"user.attribute": "username",
								},
							},
						},
					},
				},
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					clientsMock := keycloakapiMocks.NewMockClientsClient(t)
					clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
						Return([]keycloakapi.ProtocolMapperRepresentation{}, (*keycloakapi.Response)(nil), nil)
					clientsMock.On("CreateClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", mock.Anything).
						Return((*keycloakapi.Response)(nil), errors.New("creation failed"))

					return &keycloakapi.KeycloakClient{Clients: clientsMock}
				},
			},
			wantErr: func(t require.TestingT, err error, i ...any) {
				require.Error(t, err)
				require.Contains(t, err.Error(), "unable to put protocol mappers")
				require.Contains(t, err.Error(), "unable to create protocol mapper")
			},
		},
		{
			name: "listed mapper matches live: no update",
			args: args{
				keycloakClient: pmClient("", 1, pmSpec("pm-a", pmConfig())),
				realmName:      testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					return pmKeycloak(t, []keycloakapi.ProtocolMapperRepresentation{pmLive("id-a", "pm-a", pmType, pmConfig())})
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
		{
			name: "live mapper with extra config keys matches: no update",
			args: args{
				keycloakClient: pmClient("", 1, pmSpec("pm-a", pmConfig())),
				realmName:      testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					live := pmConfig()
					live["introspection.token.claim"] = "true"
					live["added.by.hand"] = "x"

					return pmKeycloak(t, []keycloakapi.ProtocolMapperRepresentation{pmLive("id-a", "pm-a", pmType, live)})
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
		{
			name: "config value differs: update with spec body",
			args: args{
				keycloakClient: pmClient("", 1, pmSpec("pm-a", pmConfig())),
				realmName:      testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					live := pmConfig()
					live["claim.value"] = "drifted"

					return pmKeycloak(t,
						[]keycloakapi.ProtocolMapperRepresentation{pmLive("id-a", "pm-a", pmType, live)},
						pmUpdate{id: "id-a", config: pmConfig()},
					)
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
		{
			name: "config key missing live: update with spec body",
			args: args{
				keycloakClient: pmClient("", 1, pmSpec("pm-a", pmConfig())),
				realmName:      testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					live := pmConfig()
					delete(live, "claim.value")

					return pmKeycloak(t,
						[]keycloakapi.ProtocolMapperRepresentation{pmLive("id-a", "pm-a", pmType, live)},
						pmUpdate{id: "id-a", config: pmConfig()},
					)
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
		{
			name: "protocolMapper differs: update",
			args: args{
				keycloakClient: pmClient("", 1, pmSpec("pm-a", pmConfig())),
				realmName:      testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					return pmKeycloak(t,
						[]keycloakapi.ProtocolMapperRepresentation{pmLive("id-a", "pm-a", "oidc-audience-mapper", pmConfig())},
						pmUpdate{id: "id-a", config: pmConfig()},
					)
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
		{
			name: "protocol differs: update",
			args: args{
				keycloakClient: pmClient("", 1, pmSpec("pm-a", pmConfig())),
				realmName:      testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					live := pmLive("id-a", "pm-a", pmType, pmConfig())
					live.Protocol = ptr.To("saml")

					return pmKeycloak(t,
						[]keycloakapi.ProtocolMapperRepresentation{live},
						pmUpdate{id: "id-a", config: pmConfig()},
					)
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
		{
			name: "generation changed: update although live matches",
			args: args{
				keycloakClient: pmClient("", 2, pmSpec("pm-a", pmConfig())),
				realmName:      testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					return pmKeycloak(t,
						[]keycloakapi.ProtocolMapperRepresentation{pmLive("id-a", "pm-a", pmType, pmConfig())},
						pmUpdate{id: "id-a", config: pmConfig()},
					)
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
		{
			name: "addOnly: matching listed mapper is not updated, unlisted kept",
			args: args{
				keycloakClient: pmClient(keycloakApi.ReconciliationStrategyAddOnly, 1, pmSpec("pm-a", pmConfig())),
				realmName:      testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					return pmKeycloak(t, []keycloakapi.ProtocolMapperRepresentation{
						pmLive("id-a", "pm-a", pmType, pmConfig()),
						pmLive("ui-id", "ui-mapper", pmType, pmConfig()),
					})
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
		{
			name: "empty spec value matches absent live key: no update",
			args: args{
				keycloakClient: pmClient("", 1, pmSpec("pm-a", pmConfig("access.tokenResponse.claim", ""))),
				realmName:      testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					return pmKeycloak(t, []keycloakapi.ProtocolMapperRepresentation{pmLive("id-a", "pm-a", pmType, pmConfig())})
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
		{
			name: "empty spec value against a live value: update",
			args: args{
				keycloakClient: pmClient("", 1, pmSpec("pm-a", pmConfig("access.tokenResponse.claim", ""))),
				realmName:      testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					return pmKeycloak(t,
						[]keycloakapi.ProtocolMapperRepresentation{
							pmLive("id-a", "pm-a", pmType, pmConfig("access.tokenResponse.claim", "false")),
						},
						pmUpdate{id: "id-a", config: pmConfig("access.tokenResponse.claim", "")},
					)
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
		{
			name: "two listed mappers, one drifted: one update",
			args: args{
				keycloakClient: pmClient("", 1,
					pmSpec("pm-a", pmConfig()),
					pmSpec("pm-b", pmConfig()),
				),
				realmName: testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					drifted := pmConfig()
					drifted["claim.value"] = "drifted"

					return pmKeycloak(t,
						[]keycloakapi.ProtocolMapperRepresentation{
							pmLive("id-a", "pm-a", pmType, pmConfig()),
							pmLive("id-b", "pm-b", pmType, drifted),
						},
						pmUpdate{id: "id-b", config: pmConfig()},
					)
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
		{
			name: "empty spec config matches live config with keys: no update",
			args: args{
				keycloakClient: pmClient("", 1, pmSpec("pm-a", map[string]string{})),
				realmName:      testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					return pmKeycloak(t, []keycloakapi.ProtocolMapperRepresentation{pmLive("id-a", "pm-a", pmType, pmConfig())})
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
		{
			name: "blank spec value against an absent live key: update",
			args: args{
				keycloakClient: pmClient("", 1, pmSpec("pm-a", pmConfig("access.tokenResponse.claim", " "))),
				realmName:      testRealmName,
				adapterClient: func(t *testing.T) *keycloakapi.KeycloakClient {
					return pmKeycloak(t,
						[]keycloakapi.ProtocolMapperRepresentation{pmLive("id-a", "pm-a", pmType, pmConfig())},
						pmUpdate{id: "id-a", config: pmConfig("access.tokenResponse.claim", " ")},
					)
				},
			},
			wantErr:       require.NoError,
			wantCondition: pmSynced(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Ensure test client has proper metadata
			if tt.args.keycloakClient.Name == "" {
				tt.args.keycloakClient.Name = testClientName
			}

			if tt.args.keycloakClient.Namespace == "" {
				tt.args.keycloakClient.Namespace = testClientNamespace
			}

			k8sClient := fake.NewClientBuilder().
				WithScheme(s).
				WithObjects(tt.args.keycloakClient).
				WithStatusSubresource(tt.args.keycloakClient).
				Build()

			el := NewPutProtocolMappers(tt.args.adapterClient(t), k8sClient)
			err := el.Serve(context.Background(), tt.args.keycloakClient, tt.args.realmName, &ClientContext{ClientUUID: "client-uuid"})
			tt.wantErr(t, err)

			if tt.wantCondition != nil {
				cond := meta.FindStatusCondition(tt.args.keycloakClient.Status.Conditions, tt.wantCondition.Type)
				require.NotNil(t, cond, "condition not found")
				require.Equal(t, tt.wantCondition.Status, cond.Status)
				require.Equal(t, tt.wantCondition.Reason, cond.Reason)
				require.Equal(t, tt.args.keycloakClient.Generation, cond.ObservedGeneration)
			}
		})
	}
}

const pmType = "oidc-hardcoded-claim-mapper"

// pmConfig returns a mapper config; extra holds key, value pairs that override or add keys.
func pmConfig(extra ...string) map[string]string {
	cfg := map[string]string{
		"claim.name":         "claim",
		"claim.value":        "v1",
		"jsonType.label":     "String",
		"access.token.claim": "true",
	}

	for i := 0; i+1 < len(extra); i += 2 {
		cfg[extra[i]] = extra[i+1]
	}

	return cfg
}

func pmSpec(name string, config map[string]string) keycloakApi.ProtocolMapper {
	return keycloakApi.ProtocolMapper{
		Name:           name,
		Protocol:       "openid-connect",
		ProtocolMapper: pmType,
		Config:         config,
	}
}

func pmLive(id, name, mapperType string, config map[string]string) keycloakapi.ProtocolMapperRepresentation {
	return keycloakapi.ProtocolMapperRepresentation{
		Id:             ptr.To(id),
		Name:           ptr.To(name),
		Protocol:       ptr.To("openid-connect"),
		ProtocolMapper: ptr.To(mapperType),
		Config:         &config,
	}
}

// pmClient returns a client whose observedGeneration is 1.
func pmClient(strategy string, generation int64, mappers ...keycloakApi.ProtocolMapper) *keycloakApi.KeycloakClient {
	return &keycloakApi.KeycloakClient{
		ObjectMeta: metav1.ObjectMeta{
			Name:       testClientName,
			Namespace:  testClientNamespace,
			Generation: generation,
		},
		Spec: keycloakApi.KeycloakClientSpec{
			ClientId:               testClientID,
			RealmRef:               common.RealmRef{Name: testRealmName},
			ReconciliationStrategy: strategy,
			ProtocolMappers:        &mappers,
		},
		Status: keycloakApi.KeycloakClientStatus{ObservedGeneration: 1},
	}
}

func pmSynced() *metav1.Condition {
	return &metav1.Condition{
		Type:   ConditionProtocolMappersSynced,
		Status: metav1.ConditionTrue,
		Reason: ReasonProtocolMappersSynced,
	}
}

// pmUpdate is one expected UpdateClientProtocolMapper call: live id and the spec config in the body.
// The body must carry the live name, `pmType` and protocol "openid-connect" (the spec values).
type pmUpdate struct {
	id     string
	config map[string]string
}

// pmKeycloak returns a strict mock: an Update that is not listed fails the test, and so does a missing one.
func pmKeycloak(t *testing.T, live []keycloakapi.ProtocolMapperRepresentation, updates ...pmUpdate) *keycloakapi.KeycloakClient {
	t.Helper()

	clientsMock := keycloakapiMocks.NewMockClientsClient(t)
	clientsMock.On("GetClientProtocolMappers", mock.Anything, testRealmName, "client-uuid").
		Return(live, (*keycloakapi.Response)(nil), nil)

	for _, u := range updates {
		wantName := ""

		for _, l := range live {
			if ptr.Deref(l.Id, "") == u.id {
				wantName = ptr.Deref(l.Name, "")
			}
		}

		clientsMock.On("UpdateClientProtocolMapper", mock.Anything, testRealmName, "client-uuid", u.id,
			mock.MatchedBy(func(m keycloakapi.ProtocolMapperRepresentation) bool {
				return ptr.Deref(m.Id, "") == u.id &&
					ptr.Deref(m.Name, "") == wantName &&
					ptr.Deref(m.Protocol, "") == "openid-connect" &&
					ptr.Deref(m.ProtocolMapper, "") == pmType &&
					maps.Equal(ptr.Deref(m.Config, nil), u.config)
			})).
			Return((*keycloakapi.Response)(nil), nil).Once()
	}

	return &keycloakapi.KeycloakClient{Clients: clientsMock}
}
