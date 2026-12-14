package chain

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	v2mocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
	"github.com/epam/edp-keycloak-operator/pkg/objectmeta"
)

const modeRealm = "test-realm"

func createOnlyUser() *keycloakApi.KeycloakRealmUser {
	user := stringsUser("", ptr.To("Spec"), ptr.To("Name"), ptr.To("spec@example.com"))
	user.Annotations = map[string]string{objectmeta.ManagementModeAnnotation: string(objectmeta.ModeCreateOnly)}

	return user
}

func TestCreateOrUpdateUser_CreateOnlyKeepsExisting(t *testing.T) {
	users := v2mocks.NewMockUsersClient(t)
	users.EXPECT().FindUserByUsername(context.Background(), modeRealm, testUsername).
		Return(existingRepStrings(), nil, nil)

	user := createOnlyUser()
	userCtx := &UserContext{CreateOnly: true}

	// No UpdateUser expectation: an update fails the test.
	h := NewCreateOrUpdateUser(nil, &keycloakapi.KeycloakClient{Users: users})
	require.NoError(t, h.Serve(context.Background(), user, modeRealm, userCtx))

	assert.Equal(t, existingUserID, userCtx.UserID)
	assert.True(t, userCtx.Existed)
}

func TestCreateOrUpdateUser_CreateOnlyCreatesMissing(t *testing.T) {
	users := v2mocks.NewMockUsersClient(t)
	users.EXPECT().FindUserByUsername(context.Background(), modeRealm, testUsername).
		Return(nil, nil, keycloakapi.ErrNotFound)
	users.EXPECT().CreateUser(context.Background(), modeRealm, keycloakapi.UserRepresentation{
		Username:      ptr.To(testUsername),
		Enabled:       ptr.To(true),
		EmailVerified: ptr.To(false),
		FirstName:     ptr.To("Spec"),
		LastName:      ptr.To("Name"),
		Email:         ptr.To("spec@example.com"),
	}).Return(createdResponse("new-id"), nil)

	userCtx := &UserContext{CreateOnly: true}

	h := NewCreateOrUpdateUser(nil, &keycloakapi.KeycloakClient{Users: users})
	require.NoError(t, h.Serve(context.Background(), createOnlyUser(), modeRealm, userCtx))

	assert.Equal(t, "new-id", userCtx.UserID)
	assert.False(t, userCtx.Existed)
}

func TestCreateOnly_MembershipsAreAddOnly(t *testing.T) {
	ctx := context.Background()
	userCtx := &UserContext{UserID: existingUserID, CreateOnly: true, Existed: true}

	t.Run("realm roles", func(t *testing.T) {
		users := v2mocks.NewMockUsersClient(t)
		roles := v2mocks.NewMockRolesClient(t)

		users.EXPECT().GetUserRealmRoleMappings(ctx, modeRealm, existingUserID).
			Return([]keycloakapi.RoleRepresentation{{Id: ptr.To("app-id"), Name: ptr.To("added-by-app")}}, nil, nil)
		roles.EXPECT().GetRealmRole(ctx, modeRealm, "declared").
			Return(&keycloakapi.RoleRepresentation{Id: ptr.To("d-id"), Name: ptr.To("declared")}, nil, nil)
		users.EXPECT().AddUserRealmRoles(ctx, modeRealm, existingUserID, []keycloakapi.RoleRepresentation{
			{Id: ptr.To("d-id"), Name: ptr.To("declared")},
		}).Return(nil, nil)

		user := createOnlyUser()
		user.Spec.Roles = &[]string{"declared"}

		// No DeleteUserRealmRoles expectation: removing the app role fails the test.
		h := NewSyncUserRoles(&keycloakapi.KeycloakClient{Users: users, Roles: roles})
		require.NoError(t, h.Serve(ctx, user, modeRealm, userCtx))
	})

	t.Run("groups", func(t *testing.T) {
		users := v2mocks.NewMockUsersClient(t)
		groups := v2mocks.NewMockGroupsClient(t)

		users.EXPECT().GetUserGroups(ctx, modeRealm, existingUserID).
			Return([]keycloakapi.GroupRepresentation{{Id: ptr.To("g-app"), Name: ptr.To("added-by-app")}}, nil, nil)
		groups.EXPECT().FindGroupByName(ctx, modeRealm, "declared").
			Return(&keycloakapi.GroupRepresentation{Id: ptr.To("g-declared"), Name: ptr.To("declared")}, nil, nil)
		users.EXPECT().AddUserToGroup(ctx, modeRealm, existingUserID, "g-declared").Return(nil, nil)

		user := createOnlyUser()
		user.Spec.Groups = &[]string{"declared"}

		// No RemoveUserFromGroup expectation: removing the app membership fails the test.
		h := NewSyncUserGroups(&keycloakapi.KeycloakClient{Users: users, Groups: groups})
		require.NoError(t, h.Serve(ctx, user, modeRealm, userCtx))
	})

	t.Run("identity providers", func(t *testing.T) {
		users := v2mocks.NewMockUsersClient(t)

		users.EXPECT().GetUserFederatedIdentities(ctx, modeRealm, existingUserID).
			Return([]keycloakapi.FederatedIdentityRepresentation{
				{IdentityProvider: ptr.To("linked-by-app")},
				{IdentityProvider: ptr.To("declared")},
			}, nil, nil)

		user := createOnlyUser()
		user.Spec.IdentityProviders = &[]string{"declared"}

		// No DeleteUserFederatedIdentity expectation: removing the app link fails the test.
		h := NewSyncUserIdentityProviders(&keycloakapi.KeycloakClient{Users: users})
		require.NoError(t, h.Serve(ctx, user, modeRealm, userCtx))
	})
}

func TestCreateOnly_ExistingUserSkipsPasswordAndAttributeCheck(t *testing.T) {
	ctx := context.Background()
	userCtx := &UserContext{UserID: existingUserID, CreateOnly: true, Existed: true}

	user := createOnlyUser()
	user.Spec.Password = "declared"
	user.Spec.AttributesV2 = map[string][]string{"department": {"a"}}

	// Nil clients: any Keycloak or Kubernetes call panics.
	require.NoError(t, NewSetUserPassword(nil, &keycloakapi.KeycloakClient{}).Serve(ctx, user, modeRealm, userCtx))
	require.NoError(t, NewVerifyUserAttributes(&keycloakapi.KeycloakClient{}).Serve(ctx, user, modeRealm, userCtx))
}
