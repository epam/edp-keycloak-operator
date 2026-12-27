package chain

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	v2mocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

const existingUserID = "existing-user-id"

func TestNewCreateOrUpdateUser(t *testing.T) {
	h := NewCreateOrUpdateUser(nil, nil)
	require.NotNil(t, h)
}

func enabledUser(enabled *bool) *keycloakApi.KeycloakRealmUser {
	return &keycloakApi.KeycloakRealmUser{
		ObjectMeta: metav1.ObjectMeta{Name: testUserCRName, Namespace: defaultNamespace},
		Spec:       keycloakApi.KeycloakRealmUserSpec{Username: testUsername, Enabled: enabled},
	}
}

func createRep(enabled *bool) keycloakapi.UserRepresentation {
	return keycloakapi.UserRepresentation{
		Username:      ptr.To(testUsername),
		Enabled:       enabled,
		EmailVerified: ptr.To(false),
	}
}

func createdResponse(userID string) *keycloakapi.Response {
	return &keycloakapi.Response{
		HTTPResponse: &http.Response{
			Header: http.Header{"Location": []string{"http://keycloak/users/" + userID}},
		},
	}
}

func existingRep(enabled *bool) *keycloakapi.UserRepresentation {
	return &keycloakapi.UserRepresentation{
		Id:       ptr.To(existingUserID),
		Username: ptr.To(testUsername),
		Enabled:  enabled,
	}
}

func updateRep(enabled *bool) *keycloakapi.UserRepresentation {
	rep := createRep(enabled)
	rep.Id = ptr.To(existingUserID)
	rep.EmailVerified = nil

	return &rep
}

func emailVerifiedUser(emailVerified *bool) *keycloakApi.KeycloakRealmUser {
	user := enabledUser(nil)
	user.Spec.EmailVerified = emailVerified

	return user
}

func createRepEmailVerified(emailVerified bool) keycloakapi.UserRepresentation {
	rep := createRep(ptr.To(true))
	rep.EmailVerified = ptr.To(emailVerified)

	return rep
}

func existingRepEmailVerified(emailVerified *bool) *keycloakapi.UserRepresentation {
	rep := existingRep(nil)
	rep.EmailVerified = emailVerified

	return rep
}

func updateRepEmailVerified(emailVerified *bool) *keycloakapi.UserRepresentation {
	rep := updateRep(nil)
	rep.EmailVerified = emailVerified

	return rep
}

const (
	fetchedFirstName = "Ext"
	fetchedLastName  = "Person"
	fetchedEmail     = "ext@example.com"
)

func stringsUser(strategy string, firstName, lastName, email *string) *keycloakApi.KeycloakRealmUser {
	user := enabledUser(nil)
	user.Spec.ReconciliationStrategy = strategy
	user.Spec.FirstName = firstName
	user.Spec.LastName = lastName
	user.Spec.Email = email

	return user
}

func existingRepStrings() *keycloakapi.UserRepresentation {
	rep := existingRep(nil)
	rep.FirstName = ptr.To(fetchedFirstName)
	rep.LastName = ptr.To(fetchedLastName)
	rep.Email = ptr.To(fetchedEmail)

	return rep
}

func updateRepStrings(firstName, lastName, email *string) *keycloakapi.UserRepresentation {
	rep := updateRep(nil)
	rep.FirstName = firstName
	rep.LastName = lastName
	rep.Email = email

	return rep
}

func actionsUser(strategy string, actions *[]string) *keycloakApi.KeycloakRealmUser {
	user := enabledUser(nil)
	user.Spec.ReconciliationStrategy = strategy
	user.Spec.RequiredUserActions = actions

	return user
}

func existingRepActions(actions ...string) *keycloakapi.UserRepresentation {
	rep := existingRep(nil)
	if actions != nil {
		rep.RequiredActions = &actions
	}

	return rep
}

func updateRepActions(actions *[]string) *keycloakapi.UserRepresentation {
	rep := updateRep(nil)
	rep.RequiredActions = actions

	return rep
}

// deletedUser returns a user that the operator created before. When sent is not nil, the spec requests the actions
// e-mail "r1" and the status records sent as the last sent request.
func deletedUser(sent *keycloakApi.ActionsEmailStatus) *keycloakApi.KeycloakRealmUser {
	user := enabledUser(nil)
	user.Status.UserID = "deleted-user-id"

	if sent != nil {
		user.Spec.ActionsEmail = &keycloakApi.ActionsEmail{RequestID: "r1"}
		user.Status.ActionsEmail = sent
	}

	return user
}

func TestRequiredActionsUpdate(t *testing.T) {
	tests := []struct {
		name     string
		spec     *[]string
		fetched  *[]string
		addOnly  bool
		expected *[]string
	}{
		{name: "nil spec", fetched: ptr.To([]string{"A"}), expected: nil},
		{name: "nil spec addOnly", fetched: ptr.To([]string{"A"}), addOnly: true, expected: nil},
		{
			name:     "full sets exactly the listed actions",
			spec:     ptr.To([]string{"B"}),
			fetched:  ptr.To([]string{"A"}),
			expected: ptr.To([]string{"B"}),
		},
		{
			name:     "full keeps held UPDATE_PASSWORD",
			spec:     ptr.To([]string{"B"}),
			fetched:  ptr.To([]string{"UPDATE_PASSWORD", "A"}),
			expected: ptr.To([]string{"B", "UPDATE_PASSWORD"}),
		},
		{
			name:     "full does not double a listed UPDATE_PASSWORD",
			spec:     ptr.To([]string{"UPDATE_PASSWORD"}),
			fetched:  ptr.To([]string{"UPDATE_PASSWORD"}),
			expected: ptr.To([]string{"UPDATE_PASSWORD"}),
		},
		{
			name:     "full empty list clears every action",
			spec:     ptr.To([]string{}),
			fetched:  ptr.To([]string{"A"}),
			expected: ptr.To([]string{}),
		},
		{
			name:     "full empty list keeps held UPDATE_PASSWORD",
			spec:     ptr.To([]string{}),
			fetched:  ptr.To([]string{"A", "UPDATE_PASSWORD"}),
			expected: ptr.To([]string{"UPDATE_PASSWORD"}),
		},
		{
			name:     "full nil fetched",
			spec:     ptr.To([]string{"B"}),
			expected: ptr.To([]string{"B"}),
		},
		{
			name:     "addOnly puts fetched first and appends the missing",
			spec:     ptr.To([]string{"B", "C"}),
			fetched:  ptr.To([]string{"A", "C"}),
			addOnly:  true,
			expected: ptr.To([]string{"A", "C", "B"}),
		},
		{
			name:     "addOnly nil fetched returns the spec list",
			spec:     ptr.To([]string{"B"}),
			addOnly:  true,
			expected: ptr.To([]string{"B"}),
		},
		{
			name:     "addOnly does not double a duplicated spec entry",
			spec:     ptr.To([]string{"B", "B"}),
			fetched:  ptr.To([]string{"A"}),
			addOnly:  true,
			expected: ptr.To([]string{"A", "B"}),
		},
		{
			name:    "addOnly returns nil when every spec entry is fetched",
			spec:    ptr.To([]string{"A"}),
			fetched: ptr.To([]string{"A", "B"}),
			addOnly: true,
		},
		{
			name:    "addOnly skips a blank spec entry",
			spec:    ptr.To([]string{"", "A"}),
			fetched: ptr.To([]string{"A"}),
			addOnly: true,
		},
		{
			name:     "addOnly skips a blank spec entry next to a missing one",
			spec:     ptr.To([]string{" ", "B"}),
			fetched:  ptr.To([]string{"A"}),
			addOnly:  true,
			expected: ptr.To([]string{"A", "B"}),
		},
		{
			name:    "addOnly empty list returns nil",
			spec:    ptr.To([]string{}),
			fetched: ptr.To([]string{"A"}),
			addOnly: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, requiredActionsUpdate(tt.spec, tt.fetched, tt.addOnly))
		})
	}
}

func TestSpecOrFetched(t *testing.T) {
	tests := []struct {
		name    string
		spec    *string
		fetched *string
		want    *string
	}{
		{name: "both nil", want: nil},
		{name: "spec nil keeps fetched", fetched: ptr.To("x"), want: ptr.To("x")},
		{name: "empty spec replaces fetched", spec: ptr.To(""), fetched: ptr.To("x"), want: ptr.To("")},
		{name: "set spec replaces fetched", spec: ptr.To("y"), fetched: ptr.To("x"), want: ptr.To("y")},
		{name: "set spec without fetched", spec: ptr.To("y"), want: ptr.To("y")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, specOrFetched(tt.spec, tt.fetched))
		})
	}
}

func TestCreateOrUpdateUser_Serve(t *testing.T) {
	tests := []struct {
		name       string
		user       *keycloakApi.KeycloakRealmUser
		mockSetup  func(*v2mocks.MockUsersClient)
		wantErr    require.ErrorAssertionFunc
		expectedID string
	}{
		{
			name: "success - create new user",
			user: &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testUserCRName,
					Namespace: defaultNamespace,
				},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username:      testUsername,
					Email:         ptr.To("test@example.com"),
					FirstName:     ptr.To("Test"),
					LastName:      ptr.To("User"),
					Enabled:       ptr.To(true),
					EmailVerified: ptr.To(true),
				},
			},
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", keycloakapi.UserRepresentation{
					Username:      ptr.To(testUsername),
					Enabled:       ptr.To(true),
					EmailVerified: ptr.To(true),
					FirstName:     ptr.To("Test"),
					LastName:      ptr.To("User"),
					Email:         ptr.To("test@example.com"),
				}).Return(createdResponse("user-123"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-123",
		},
		{
			name: "success - create user with required actions",
			user: &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testUserCRName,
					Namespace: defaultNamespace,
				},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username:            testUsername,
					RequiredUserActions: ptr.To([]string{"UPDATE_PASSWORD", "VERIFY_EMAIL"}),
				},
			},
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", keycloakapi.UserRepresentation{
					Username:        ptr.To(testUsername),
					Enabled:         ptr.To(true),
					EmailVerified:   ptr.To(false),
					RequiredActions: ptr.To([]string{"UPDATE_PASSWORD", "VERIFY_EMAIL"}),
				}).Return(createdResponse("user-456"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-456",
		},
		{
			name: "success - update existing user",
			user: &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testUserCRName,
					Namespace: defaultNamespace,
				},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username:      testUsername,
					Email:         ptr.To("updated@example.com"),
					FirstName:     ptr.To("Updated"),
					LastName:      ptr.To("User"),
					Enabled:       ptr.To(true),
					EmailVerified: ptr.To(true),
				},
			},
			mockSetup: func(m *v2mocks.MockUsersClient) {
				existingUser := &keycloakapi.UserRepresentation{
					Id:       ptr.To(existingUserID),
					Username: ptr.To(testUsername),
					Email:    ptr.To("old@example.com"),
				}
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingUser, nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, keycloakapi.UserRepresentation{
					Id:            ptr.To(existingUserID),
					Username:      ptr.To(testUsername),
					Enabled:       ptr.To(true),
					EmailVerified: ptr.To(true),
					FirstName:     ptr.To("Updated"),
					LastName:      ptr.To("User"),
					Email:         ptr.To("updated@example.com"),
				}).Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "success - update user preserves UPDATE_PASSWORD action",
			user: &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testUserCRName,
					Namespace: defaultNamespace,
				},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username:            testUsername,
					RequiredUserActions: ptr.To([]string{"VERIFY_EMAIL"}),
				},
			},
			mockSetup: func(m *v2mocks.MockUsersClient) {
				existingUser := &keycloakapi.UserRepresentation{
					Id:              ptr.To(existingUserID),
					Username:        ptr.To(testUsername),
					RequiredActions: ptr.To([]string{"UPDATE_PASSWORD", "VERIFY_EMAIL"}),
				}
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingUser, nil, nil)
				// UPDATE_PASSWORD should be preserved
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, keycloakapi.UserRepresentation{
					Id:              ptr.To(existingUserID),
					Username:        ptr.To(testUsername),
					RequiredActions: ptr.To([]string{"VERIFY_EMAIL", "UPDATE_PASSWORD"}),
				}).Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "success - create user with add-only reconciliation strategy",
			user: &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testUserCRName,
					Namespace: defaultNamespace,
				},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username:               testUsername,
					ReconciliationStrategy: keycloakApi.ReconciliationStrategyAddOnly,
				},
			},
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", createRep(ptr.To(true))).Return(createdResponse("user-add-only"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-add-only",
		},
		{
			name: "error - FindUserByUsername fails",
			user: &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testUserCRName,
					Namespace: defaultNamespace,
				},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username: testUsername,
				},
			},
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, errors.New("keycloak api error"))
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unable to find user by username")
			},
		},
		{
			name: "error - CreateUser fails",
			user: &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testUserCRName,
					Namespace: defaultNamespace,
				},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username: testUsername,
				},
			},
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", createRep(ptr.To(true))).Return(nil, errors.New("keycloak api error"))
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unable to create user")
			},
		},
		{
			name: "error - UpdateUser fails",
			user: &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testUserCRName,
					Namespace: defaultNamespace,
				},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username: testUsername,
				},
			},
			mockSetup: func(m *v2mocks.MockUsersClient) {
				existingUser := &keycloakapi.UserRepresentation{
					Id:       ptr.To(existingUserID),
					Username: ptr.To(testUsername),
				}
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingUser, nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRep(nil)).Return(nil, errors.New("keycloak api error"))
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unable to update user")
			},
		},
		{
			name: "error - CreateUser returns no Location header (empty userID)",
			user: &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testUserCRName,
					Namespace: defaultNamespace,
				},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username: testUsername,
				},
			},
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", createRep(ptr.To(true))).Return(&keycloakapi.Response{
					HTTPResponse: &http.Response{Header: http.Header{}},
				}, nil)
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unable to get user ID from response")
			},
		},
		{
			name: "success - create user with attributes",
			user: &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testUserCRName,
					Namespace: defaultNamespace,
				},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username:     testUsername,
					AttributesV2: map[string][]string{"dept": {"engineering"}},
				},
			},
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				attrs := map[string][]string{"dept": {"engineering"}}
				m.EXPECT().CreateUser(context.Background(), "test-realm", keycloakapi.UserRepresentation{
					Username:      ptr.To(testUsername),
					Enabled:       ptr.To(true),
					EmailVerified: ptr.To(false),
					Attributes:    &attrs,
				}).Return(createdResponse("user-attr-123"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-attr-123",
		},
		{
			name: "success - update user with attributes (non-addOnly removes stale keys)",
			user: &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testUserCRName,
					Namespace: defaultNamespace,
				},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username:     testUsername,
					AttributesV2: map[string][]string{"dept": {"engineering"}},
				},
			},
			mockSetup: func(m *v2mocks.MockUsersClient) {
				existingAttrs := map[string][]string{
					"dept":  {"old-value"},
					"stale": {"should-be-removed"},
				}
				existingUser := &keycloakapi.UserRepresentation{
					Id:         ptr.To(existingUserID),
					Username:   ptr.To(testUsername),
					Attributes: &existingAttrs,
				}
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingUser, nil, nil)
				mergedAttrs := map[string][]string{"dept": {"engineering"}}
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, keycloakapi.UserRepresentation{
					Id:         ptr.To(existingUserID),
					Username:   ptr.To(testUsername),
					Attributes: &mergedAttrs,
				}).Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "success - update user with attributes (addOnly merges without removing)",
			user: &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{
					Name:      testUserCRName,
					Namespace: defaultNamespace,
				},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username:               testUsername,
					ReconciliationStrategy: keycloakApi.ReconciliationStrategyAddOnly,
					AttributesV2:           map[string][]string{"dept": {"engineering", "existing-val"}},
				},
			},
			mockSetup: func(m *v2mocks.MockUsersClient) {
				existingAttrs := map[string][]string{
					"dept":  {"existing-val"},
					"extra": {"kept"},
				}
				existingUser := &keycloakapi.UserRepresentation{
					Id:         ptr.To(existingUserID),
					Username:   ptr.To(testUsername),
					Attributes: &existingAttrs,
				}
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingUser, nil, nil)
				// addOnly: merges new values, keeps extra key, deduplicates
				mergedAttrs := map[string][]string{
					"dept":  {"existing-val", "engineering"},
					"extra": {"kept"},
				}
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, keycloakapi.UserRepresentation{
					Id:         ptr.To(existingUserID),
					Username:   ptr.To(testUsername),
					Attributes: &mergedAttrs,
				}).Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "create - enabled omitted is sent as true",
			user: enabledUser(nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", createRep(ptr.To(true))).
					Return(createdResponse("user-h1"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-h1",
		},
		{
			name: "create - enabled false is sent as false",
			user: enabledUser(ptr.To(false)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", createRep(ptr.To(false))).
					Return(createdResponse("user-h2"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-h2",
		},
		{
			name: "create - enabled true is sent as true",
			user: enabledUser(ptr.To(true)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", createRep(ptr.To(true))).
					Return(createdResponse("user-h3"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-h3",
		},
		{
			name: "update - enabled omitted sends no enabled when fetched true",
			user: enabledUser(nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRep(ptr.To(true)), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRep(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - enabled omitted sends no enabled when fetched false",
			user: enabledUser(nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRep(ptr.To(false)), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRep(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - enabled true sends no enabled when fetched true",
			user: enabledUser(ptr.To(true)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRep(ptr.To(true)), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRep(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - enabled false is sent when fetched nil",
			user: enabledUser(ptr.To(false)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRep(nil), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRep(ptr.To(false))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - enabled false sends no enabled when fetched false",
			user: enabledUser(ptr.To(false)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRep(ptr.To(false)), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRep(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - enabled false overrides fetched true",
			user: enabledUser(ptr.To(false)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRep(ptr.To(true)), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRep(ptr.To(false))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - enabled true overrides fetched false",
			user: enabledUser(ptr.To(true)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRep(ptr.To(false)), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRep(ptr.To(true))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "create - emailVerified omitted is sent as false",
			user: emailVerifiedUser(nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", createRepEmailVerified(false)).
					Return(createdResponse("user-ev"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-ev",
		},
		{
			name: "create - emailVerified false is sent as false",
			user: emailVerifiedUser(ptr.To(false)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", createRepEmailVerified(false)).
					Return(createdResponse("user-ev"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-ev",
		},
		{
			name: "create - emailVerified true is sent as true",
			user: emailVerifiedUser(ptr.To(true)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", createRepEmailVerified(true)).
					Return(createdResponse("user-ev"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-ev",
		},
		{
			name: "update - emailVerified omitted sends no emailVerified when fetched true",
			user: emailVerifiedUser(nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepEmailVerified(ptr.To(true)), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepEmailVerified(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - emailVerified omitted sends no emailVerified when fetched false",
			user: emailVerifiedUser(nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepEmailVerified(ptr.To(false)), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepEmailVerified(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - emailVerified true sends no emailVerified when fetched true",
			user: emailVerifiedUser(ptr.To(true)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepEmailVerified(ptr.To(true)), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepEmailVerified(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - emailVerified true is sent when fetched false",
			user: emailVerifiedUser(ptr.To(true)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepEmailVerified(ptr.To(false)), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepEmailVerified(ptr.To(true))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - emailVerified true is sent when fetched nil",
			user: emailVerifiedUser(ptr.To(true)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepEmailVerified(nil), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepEmailVerified(ptr.To(true))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - emailVerified false sends no emailVerified when fetched false",
			user: emailVerifiedUser(ptr.To(false)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepEmailVerified(ptr.To(false)), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepEmailVerified(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - emailVerified false overrides fetched true",
			user: emailVerifiedUser(ptr.To(false)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepEmailVerified(ptr.To(true)), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepEmailVerified(ptr.To(false))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - emailVerified false is sent when fetched nil",
			user: emailVerifiedUser(ptr.To(false)),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepEmailVerified(nil), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepEmailVerified(ptr.To(false))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - omitted email, firstName and lastName keep the fetched values",
			user: stringsUser("", nil, nil, nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepStrings(), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID,
					*updateRepStrings(ptr.To(fetchedFirstName), ptr.To(fetchedLastName), ptr.To(fetchedEmail))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - omitted strings keep the fetched values next to attributesV2",
			user: func() *keycloakApi.KeycloakRealmUser {
				u := stringsUser("", nil, nil, nil)
				u.Spec.AttributesV2 = map[string][]string{"dept": {"engineering"}}

				return u
			}(),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepStrings(), nil, nil)

				rep := updateRepStrings(ptr.To(fetchedFirstName), ptr.To(fetchedLastName), ptr.To(fetchedEmail))
				rep.Attributes = &map[string][]string{"dept": {"engineering"}}

				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *rep).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - set firstName is written, omitted lastName and email keep the fetched values",
			user: stringsUser("", ptr.To("New"), nil, nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepStrings(), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID,
					*updateRepStrings(ptr.To("New"), ptr.To(fetchedLastName), ptr.To(fetchedEmail))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - empty firstName clears the value",
			user: stringsUser("", ptr.To(""), nil, nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepStrings(), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID,
					*updateRepStrings(ptr.To(""), ptr.To(fetchedLastName), ptr.To(fetchedEmail))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - empty email clears the value",
			user: stringsUser("", nil, nil, ptr.To("")),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepStrings(), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID,
					*updateRepStrings(ptr.To(fetchedFirstName), ptr.To(fetchedLastName), ptr.To(""))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - omitted strings and nothing fetched send no strings",
			user: stringsUser("", nil, nil, nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRep(nil), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRep(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update addOnly - omitted strings keep the fetched values",
			user: stringsUser(keycloakApi.ReconciliationStrategyAddOnly, nil, nil, nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepStrings(), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID,
					*updateRepStrings(ptr.To(fetchedFirstName), ptr.To(fetchedLastName), ptr.To(fetchedEmail))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update addOnly - set lastName is written",
			user: stringsUser(keycloakApi.ReconciliationStrategyAddOnly, nil, ptr.To("New"), nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepStrings(), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID,
					*updateRepStrings(ptr.To(fetchedFirstName), ptr.To("New"), ptr.To(fetchedEmail))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "create - omitted strings are not sent",
			user: stringsUser("", nil, nil, nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", createRep(ptr.To(true))).
					Return(createdResponse("user-omitted-strings"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-omitted-strings",
		},
		{
			name: "create - empty strings are sent",
			user: stringsUser("", ptr.To(""), ptr.To(""), ptr.To("")),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)

				rep := createRep(ptr.To(true))
				rep.FirstName = ptr.To("")
				rep.LastName = ptr.To("")
				rep.Email = ptr.To("")

				m.EXPECT().CreateUser(context.Background(), "test-realm", rep).
					Return(createdResponse("user-empty-strings"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-empty-strings",
		},
		{
			name: "update - omitted requiredUserActions keep the fetched actions",
			user: actionsUser("", nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepActions("CONFIGURE_TOTP"), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepActions(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - omitted requiredUserActions send no actions when UPDATE_PASSWORD is held",
			user: actionsUser("", nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepActions("UPDATE_PASSWORD", "CONFIGURE_TOTP"), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepActions(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - null requiredUserActions keep the fetched actions",
			user: func() *keycloakApi.KeycloakRealmUser {
				u := enabledUser(nil)
				require.NoError(t, json.Unmarshal([]byte(`{"username":"u","requiredUserActions":null}`), &u.Spec))
				u.Spec.Username = testUsername

				return u
			}(),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepActions("CONFIGURE_TOTP"), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepActions(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - listed requiredUserActions replace the fetched actions",
			user: actionsUser("", ptr.To([]string{"VERIFY_EMAIL"})),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepActions("CONFIGURE_TOTP"), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID,
					*updateRepActions(ptr.To([]string{"VERIFY_EMAIL"}))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - empty requiredUserActions remove every action",
			user: actionsUser("", ptr.To([]string{})),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepActions("CONFIGURE_TOTP"), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID,
					*updateRepActions(ptr.To([]string{}))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update - empty requiredUserActions keep a held UPDATE_PASSWORD",
			user: actionsUser("", ptr.To([]string{})),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepActions("UPDATE_PASSWORD", "CONFIGURE_TOTP"), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID,
					*updateRepActions(ptr.To([]string{"UPDATE_PASSWORD"}))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update addOnly - listed requiredUserActions are added to the fetched actions",
			user: actionsUser(keycloakApi.ReconciliationStrategyAddOnly, ptr.To([]string{"VERIFY_EMAIL"})),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepActions("CONFIGURE_TOTP"), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID,
					*updateRepActions(ptr.To([]string{"CONFIGURE_TOTP", "VERIFY_EMAIL"}))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update addOnly - held listed requiredUserActions send no actions",
			user: actionsUser(keycloakApi.ReconciliationStrategyAddOnly, ptr.To([]string{"VERIFY_EMAIL"})),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepActions("VERIFY_EMAIL", "CONFIGURE_TOTP"), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepActions(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update addOnly - empty requiredUserActions send no actions",
			user: actionsUser(keycloakApi.ReconciliationStrategyAddOnly, ptr.To([]string{})),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepActions("CONFIGURE_TOTP"), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepActions(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update addOnly - blank listed requiredUserActions send no actions",
			user: actionsUser(keycloakApi.ReconciliationStrategyAddOnly, ptr.To([]string{""})),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepActions("CONFIGURE_TOTP"), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepActions(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update addOnly - omitted requiredUserActions send no actions when UPDATE_PASSWORD is held",
			user: actionsUser(keycloakApi.ReconciliationStrategyAddOnly, nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepActions("UPDATE_PASSWORD", "CONFIGURE_TOTP"), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID, *updateRepActions(nil)).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "update addOnly - listed requiredUserActions on a user without actions",
			user: actionsUser(keycloakApi.ReconciliationStrategyAddOnly, ptr.To([]string{"VERIFY_EMAIL"})),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(existingRepActions(), nil, nil)
				m.EXPECT().UpdateUser(context.Background(), "test-realm", existingUserID,
					*updateRepActions(ptr.To([]string{"VERIFY_EMAIL"}))).
					Return(nil, nil)
			},
			wantErr:    require.NoError,
			expectedID: existingUserID,
		},
		{
			name: "create - omitted requiredUserActions are not sent",
			user: actionsUser("", nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", createRep(ptr.To(true))).
					Return(createdResponse("user-omitted-actions"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-omitted-actions",
		},
		{
			name: "create - empty requiredUserActions are sent as an empty list",
			user: actionsUser("", ptr.To([]string{})),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)

				rep := createRep(ptr.To(true))
				rep.RequiredActions = ptr.To([]string{})

				m.EXPECT().CreateUser(context.Background(), "test-realm", rep).
					Return(createdResponse("user-empty-actions"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-empty-actions",
		},
		{
			name: "create - a user deleted in Keycloak is not created again",
			user: deletedUser(nil),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.ErrorIs(t, err, ErrUserDeletedInKeycloak)
			},
		},
		{
			name: "create - a user deleted in Keycloak is not created again for an e-mail already sent",
			user: deletedUser(&keycloakApi.ActionsEmailStatus{RequestID: "r1"}),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.ErrorIs(t, err, ErrUserDeletedInKeycloak)
			},
		},
		{
			name: "create - a new actions e-mail request creates a user deleted in Keycloak again",
			user: deletedUser(&keycloakApi.ActionsEmailStatus{RequestID: "r0"}),
			mockSetup: func(m *v2mocks.MockUsersClient) {
				m.EXPECT().FindUserByUsername(context.Background(), "test-realm", testUsername).
					Return(nil, nil, keycloakapi.ErrNotFound)
				m.EXPECT().CreateUser(context.Background(), "test-realm", createRep(ptr.To(true))).
					Return(createdResponse("user-recreated"), nil)
			},
			wantErr:    require.NoError,
			expectedID: "user-recreated",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsers := v2mocks.NewMockUsersClient(t)
			tt.mockSetup(mockUsers)

			h := NewCreateOrUpdateUser(nil, &keycloakapi.KeycloakClient{Users: mockUsers})
			userCtx := &UserContext{}

			err := h.Serve(
				context.Background(),
				tt.user,
				"test-realm",
				userCtx,
			)

			tt.wantErr(t, err)

			if err == nil && tt.expectedID != "" {
				assert.Equal(t, tt.expectedID, userCtx.UserID)
				assert.Equal(t, tt.expectedID, tt.user.Status.UserID)
			}
		})
	}
}
