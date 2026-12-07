package chain

import (
	"context"
	"errors"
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
