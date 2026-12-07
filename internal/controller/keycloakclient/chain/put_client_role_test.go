package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	keycloakapiMocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

func TestPutClientRole_Serve(t *testing.T) {
	s := runtime.NewScheme()
	require.NoError(t, keycloakApi.AddToScheme(s))

	tests := []struct {
		name           string
		keycloakClient *keycloakApi.KeycloakClient
		kClient        func(t *testing.T) *keycloakapi.KeycloakClient
		realmName      string
		expectedError  string
	}{
		{
			name: "success - sync client roles with ClientRoles (v1 only, no ClientRolesV2) returns early",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId:    testClientID,
					ClientRoles: []string{"role1", "role2"},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				return &keycloakapi.KeycloakClient{
					Clients: keycloakapiMocks.NewMockClientsClient(t),
				}
			},
			realmName:     testRealmName,
			expectedError: "",
		},
		{
			name: "success - sync client roles with ClientRolesV2",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name:        "admin-role",
							Description: "Administrator role",
						},
						{
							Name:        "user-role",
							Description: "User role",
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("CreateClientRole", mock.Anything, testRealmName, "client-uuid", mock.MatchedBy(func(r keycloakapi.RoleRepresentation) bool {
					return r.Name != nil && *r.Name == "admin-role"
				})).Return((*keycloakapi.Response)(nil), nil)
				clientsMock.On("CreateClientRole", mock.Anything, testRealmName, "client-uuid", mock.MatchedBy(func(r keycloakapi.RoleRepresentation) bool {
					return r.Name != nil && *r.Name == "user-role"
				})).Return((*keycloakapi.Response)(nil), nil)

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "",
		},
		{
			name: "success - no client roles",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				return &keycloakapi.KeycloakClient{
					Clients: keycloakapiMocks.NewMockClientsClient(t),
				}
			},
			realmName:     testRealmName,
			expectedError: "",
		},
		{
			name: "success - empty client roles arrays",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId:      testClientID,
					ClientRoles:   []string{},
					ClientRolesV2: []keycloakApi.ClientRole{},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				return &keycloakapi.KeycloakClient{
					Clients: keycloakapiMocks.NewMockClientsClient(t),
				}
			},
			realmName:     testRealmName,
			expectedError: "",
		},
		{
			name: "error - GetClientRoles fails",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name: "role1",
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return(([]keycloakapi.RoleRepresentation)(nil), (*keycloakapi.Response)(nil), errors.New("keycloak API error"))

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "unable to get existing client roles",
		},
		{
			name: "error - CreateClientRole fails",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name: "new-role",
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("CreateClientRole", mock.Anything, testRealmName, "client-uuid", mock.Anything).
					Return((*keycloakapi.Response)(nil), errors.New("creation failed"))

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "unable to create client role new-role",
		},
		{
			name: "success - deletes extra roles when not addOnly",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name:        "keep-role",
							Description: "Role to keep",
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{
						{Name: ptr.To("keep-role"), Description: ptr.To("Role to keep")},
						{Name: ptr.To("extra-role")},
					}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("DeleteClientRole", mock.Anything, testRealmName, "client-uuid", "extra-role").
					Return((*keycloakapi.Response)(nil), nil)

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "",
		},
		{
			name: "success - addOnly does not delete extra roles",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId:               testClientID,
					ReconciliationStrategy: keycloakApi.ReconciliationStrategyAddOnly,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name:        "keep-role",
							Description: "Role to keep",
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{
						{Name: ptr.To("keep-role"), Description: ptr.To("Role to keep")},
						{Name: ptr.To("extra-role")},
					}, (*keycloakapi.Response)(nil), nil)
				// No DeleteClientRole call expected

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "",
		},
		{
			name: "success - client roles with associated roles (composites)",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name:                  "composite-role",
							Description:           "Composite role",
							AssociatedClientRoles: []string{"role1", "role2"},
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{
						{Name: ptr.To("composite-role"), Description: ptr.To("Composite role")},
					}, (*keycloakapi.Response)(nil), nil)
				// Sync composites
				clientsMock.On("GetClientRoleComposites", mock.Anything, testRealmName, "client-uuid", "composite-role").
					Return([]keycloakapi.RoleRepresentation{}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("GetClientRole", mock.Anything, testRealmName, "client-uuid", "role1").
					Return(&keycloakapi.RoleRepresentation{Id: ptr.To("role1-id"), Name: ptr.To("role1")}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("GetClientRole", mock.Anything, testRealmName, "client-uuid", "role2").
					Return(&keycloakapi.RoleRepresentation{Id: ptr.To("role2-id"), Name: ptr.To("role2")}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("AddClientRoleComposites", mock.Anything, testRealmName, "client-uuid", "composite-role", mock.Anything).
					Return((*keycloakapi.Response)(nil), nil)

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "",
		},
		{
			name: "error - composite client role lookup returns no role",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name:                  "composite-role",
							Description:           "Composite role",
							AssociatedClientRoles: []string{"role1"},
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{
						{Name: ptr.To("composite-role"), Description: ptr.To("Composite role")},
					}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("GetClientRoleComposites", mock.Anything, testRealmName, "client-uuid", "composite-role").
					Return([]keycloakapi.RoleRepresentation{}, (*keycloakapi.Response)(nil), nil)
				// No role, no error.
				clientsMock.On("GetClientRole", mock.Anything, testRealmName, "client-uuid", "role1").
					Return((*keycloakapi.RoleRepresentation)(nil), (*keycloakapi.Response)(nil), nil)

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: `client role "role1" not found for client "test-client-id"`,
		},
		{
			name: "error - composite client role has no id",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name:                  "composite-role",
							Description:           "Composite role",
							AssociatedClientRoles: []string{"role1"},
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{
						{Name: ptr.To("composite-role"), Description: ptr.To("Composite role")},
					}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("GetClientRoleComposites", mock.Anything, testRealmName, "client-uuid", "composite-role").
					Return([]keycloakapi.RoleRepresentation{}, (*keycloakapi.Response)(nil), nil)
				// No AddClientRoleComposites expectation: reaching it fails the test.
				clientsMock.On("GetClientRole", mock.Anything, testRealmName, "client-uuid", "role1").
					Return(&keycloakapi.RoleRepresentation{Name: ptr.To("role1")}, (*keycloakapi.Response)(nil), nil)

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: `client role "role1" has no id`,
		},
		{
			name: "success - composites already exist, removes extra",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name:                  "composite-role",
							Description:           "Composite role",
							AssociatedClientRoles: []string{"role1"},
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{
						{Name: ptr.To("composite-role"), Description: ptr.To("Composite role")},
					}, (*keycloakapi.Response)(nil), nil)
				// Existing composites include role1 (desired) and role2 (extra)
				clientsMock.On("GetClientRoleComposites", mock.Anything, testRealmName, "client-uuid", "composite-role").
					Return([]keycloakapi.RoleRepresentation{
						{Id: ptr.To("role1-id"), Name: ptr.To("role1")},
						{Id: ptr.To("role2-id"), Name: ptr.To("role2")},
					}, (*keycloakapi.Response)(nil), nil)
				// role1 already exists, no add needed; role2 is extra and gets removed
				clientsMock.On("DeleteClientRoleComposites", mock.Anything, testRealmName, "client-uuid", "composite-role",
					mock.MatchedBy(func(roles []keycloakapi.RoleRepresentation) bool {
						return len(roles) == 1 && roles[0].Name != nil && *roles[0].Name == "role2"
					})).
					Return((*keycloakapi.Response)(nil), nil)

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "",
		},
		{
			name: "success - addOnly keeps composites not in associatedClientRoles",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId:               testClientID,
					ReconciliationStrategy: keycloakApi.ReconciliationStrategyAddOnly,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name:                  "composite-role",
							Description:           "Composite role",
							AssociatedClientRoles: []string{"role1"},
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{
						{Name: ptr.To("composite-role"), Description: ptr.To("Composite role")},
					}, (*keycloakapi.Response)(nil), nil)
				// role1 is listed; role2 (same client) and offline_access (realm role) are extra.
				clientsMock.On("GetClientRoleComposites", mock.Anything, testRealmName, "client-uuid", "composite-role").
					Return([]keycloakapi.RoleRepresentation{
						{Id: ptr.To("role1-id"), Name: ptr.To("role1")},
						{Id: ptr.To("role2-id"), Name: ptr.To("role2")},
						{Id: ptr.To("realm-role-id"), Name: ptr.To("offline_access"), ClientRole: ptr.To(false)},
					}, (*keycloakapi.Response)(nil), nil)
				// No AddClientRoleComposites expectation: reaching it fails the test.
				// No DeleteClientRoleComposites expectation: reaching it fails the test.

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "",
		},
		{
			name: "success - addOnly adds a missing listed composite and keeps the rest",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId:               testClientID,
					ReconciliationStrategy: keycloakApi.ReconciliationStrategyAddOnly,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name:                  "composite-role",
							Description:           "Composite role",
							AssociatedClientRoles: []string{"role1"},
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{
						{Name: ptr.To("composite-role"), Description: ptr.To("Composite role")},
					}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("GetClientRoleComposites", mock.Anything, testRealmName, "client-uuid", "composite-role").
					Return([]keycloakapi.RoleRepresentation{
						{Id: ptr.To("role2-id"), Name: ptr.To("role2")},
					}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("GetClientRole", mock.Anything, testRealmName, "client-uuid", "role1").
					Return(&keycloakapi.RoleRepresentation{Id: ptr.To("role1-id"), Name: ptr.To("role1")}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("AddClientRoleComposites", mock.Anything, testRealmName, "client-uuid", "composite-role",
					mock.MatchedBy(func(roles []keycloakapi.RoleRepresentation) bool {
						return len(roles) == 1 && roles[0].Id != nil && *roles[0].Id == "role1-id"
					})).
					Return((*keycloakapi.Response)(nil), nil)
				// No DeleteClientRoleComposites expectation: reaching it fails the test.

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "",
		},
		{
			name: "error - GetClientRoleComposites fails",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name:                  "composite-role",
							AssociatedClientRoles: []string{"role1"},
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{
						{Name: ptr.To("composite-role"), Description: ptr.To("")},
					}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("GetClientRoleComposites", mock.Anything, testRealmName, "client-uuid", "composite-role").
					Return(([]keycloakapi.RoleRepresentation)(nil), (*keycloakapi.Response)(nil), errors.New("composites API error"))

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "unable to get composites for role composite-role",
		},
		{
			name: "success - updates existing role when description changes",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name:        "existing-role",
							Description: "Updated description",
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{
						{Id: ptr.To("role-id"), Name: ptr.To("existing-role"), Description: ptr.To("Old description")},
					}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("UpdateClientRole", mock.Anything, testRealmName, "client-uuid", "existing-role", mock.MatchedBy(func(r keycloakapi.RoleRepresentation) bool {
					return r.Name != nil && *r.Name == "existing-role" && r.Description != nil && *r.Description == "Updated description"
				})).Return((*keycloakapi.Response)(nil), nil)

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "",
		},
		{
			name: "error - UpdateClientRole fails",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name:        "existing-role",
							Description: "Updated description",
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{
						{Id: ptr.To("role-id"), Name: ptr.To("existing-role"), Description: ptr.To("Old description")},
					}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("UpdateClientRole", mock.Anything, testRealmName, "client-uuid", "existing-role", mock.Anything).
					Return((*keycloakapi.Response)(nil), errors.New("update failed"))

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "unable to update client role existing-role",
		},
		{
			name: "error - DeleteClientRole fails",
			keycloakClient: &keycloakApi.KeycloakClient{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testClientName,
					Namespace: testClientNamespace,
				},
				Spec: keycloakApi.KeycloakClientSpec{
					ClientId: testClientID,
					ClientRolesV2: []keycloakApi.ClientRole{
						{
							Name: "keep-role",
						},
					},
				},
			},
			kClient: func(t *testing.T) *keycloakapi.KeycloakClient {
				clientsMock := keycloakapiMocks.NewMockClientsClient(t)
				clientsMock.On("GetClientRoles", mock.Anything, testRealmName, "client-uuid", (*keycloakapi.GetClientRolesParams)(nil)).
					Return([]keycloakapi.RoleRepresentation{
						{Name: ptr.To("keep-role"), Description: ptr.To("")},
						{Name: ptr.To("extra-role")},
					}, (*keycloakapi.Response)(nil), nil)
				clientsMock.On("DeleteClientRole", mock.Anything, testRealmName, "client-uuid", "extra-role").
					Return((*keycloakapi.Response)(nil), errors.New("delete failed"))

				return &keycloakapi.KeycloakClient{Clients: clientsMock}
			},
			realmName:     testRealmName,
			expectedError: "unable to delete client role extra-role",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k8sClient := fake.NewClientBuilder().
				WithScheme(s).
				WithObjects(tt.keycloakClient).
				WithStatusSubresource(tt.keycloakClient).
				Build()

			kClient := tt.kClient(t)

			service := NewPutClientRole(kClient, k8sClient)

			ctx := ctrl.LoggerInto(context.Background(), logr.Discard())

			err := service.Serve(ctx, tt.keycloakClient, tt.realmName, &ClientContext{ClientUUID: "client-uuid"})

			if tt.expectedError != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
