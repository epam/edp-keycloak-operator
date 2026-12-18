package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

func TestCreateOrUpdateRole_Serve_CreateNew(t *testing.T) {
	mockRoles := mocks.NewMockRolesClient(t)
	kClient := &keycloakapi.KeycloakClient{Roles: mockRoles}
	roleCtx := &RoleContext{}

	role := &keycloakApi.KeycloakRealmRole{}
	role.Spec.Name = testRoleName
	role.Spec.Description = "Test description"
	role.Spec.Composite = false
	role.Spec.Attributes = map[string][]string{"key": {"val"}}

	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(nil, nil, keycloakapi.ErrNotFound).Once()

	desc := "Test description"
	composite := false
	attrs := map[string][]string{"key": {"val"}}

	mockRoles.EXPECT().CreateRealmRole(
		context.Background(), "test-realm",
		keycloakapi.RoleRepresentation{
			Name:        ptr.To(testRoleName),
			Description: &desc,
			Composite:   &composite,
			Attributes:  &attrs,
		},
	).Return(nil, nil)

	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(&keycloakapi.RoleRepresentation{
		Id:   ptr.To("role-id-123"),
		Name: ptr.To(testRoleName),
	}, nil, nil).Once()

	h := NewCreateOrUpdateRole(kClient)
	err := h.Serve(context.Background(), role, "test-realm", roleCtx)
	require.NoError(t, err)
	assert.Equal(t, "role-id-123", roleCtx.RoleID)
}

func TestCreateOrUpdateRole_Serve_UpdateExisting(t *testing.T) {
	mockRoles := mocks.NewMockRolesClient(t)
	kClient := &keycloakapi.KeycloakClient{Roles: mockRoles}
	roleCtx := &RoleContext{}

	role := &keycloakApi.KeycloakRealmRole{}
	role.Spec.Name = testRoleName
	role.Spec.Description = "Updated description"
	role.Spec.Composite = true
	role.Spec.Attributes = map[string][]string{"key": {"new-val"}}

	existingRole := &keycloakapi.RoleRepresentation{
		Id:   ptr.To("role-id-123"),
		Name: ptr.To(testRoleName),
	}

	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(existingRole, nil, nil)

	desc := "Updated description"
	composite := true
	attrs := map[string][]string{"key": {"new-val"}}

	mockRoles.EXPECT().UpdateRealmRole(
		context.Background(), "test-realm", testRoleName,
		keycloakapi.RoleRepresentation{
			Id:          ptr.To("role-id-123"),
			Name:        ptr.To(testRoleName),
			Description: &desc,
			Composite:   &composite,
			Attributes:  &attrs,
		},
	).Return(nil, nil)

	h := NewCreateOrUpdateRole(kClient)
	err := h.Serve(context.Background(), role, "test-realm", roleCtx)
	require.NoError(t, err)
	assert.Equal(t, "role-id-123", roleCtx.RoleID)
}

func TestCreateOrUpdateRole_Serve_ExistingRole(t *testing.T) {
	t.Parallel()

	const roleID = "role-id-123"

	tests := []struct {
		name          string
		specDesc      string
		specAttrs     map[string][]string
		specComposite bool
		liveDesc      *string
		liveAttrs     *map[string][]string
		liveComposite *bool
		wantUpdate    bool
	}{
		{
			name:      "attribute value order differs, no write",
			specDesc:  "d",
			specAttrs: map[string][]string{"k": {"a", "b"}},
			liveDesc:  ptr.To("d"),
			liveAttrs: &map[string][]string{"k": {"b", "a"}},
		},
		{
			name: "empty description and nil attributes against a bare role, no write",
		},
		{
			name:      "nil spec attributes leave live attributes alone, no write",
			liveDesc:  ptr.To(""),
			liveAttrs: &map[string][]string{"x": {"1"}},
		},
		{
			name:      "empty-valued spec key equals an absent key, no write",
			specAttrs: map[string][]string{"k": {"v"}, "e": {}},
			liveAttrs: &map[string][]string{"k": {"v"}},
		},
		{
			name:      "empty-valued live key equals an absent key, no write",
			specAttrs: map[string][]string{},
			liveAttrs: &map[string][]string{"e": {}},
		},
		{
			name:      "blank value matches, no write",
			specAttrs: map[string][]string{"k": {""}},
			liveAttrs: &map[string][]string{"k": {""}},
		},
		{
			name:          "spec composite true, live composite false: flag not compared, no write",
			specDesc:      "d",
			specComposite: true,
			liveDesc:      ptr.To("d"),
			liveComposite: ptr.To(false),
		},
		{
			name:          "spec composite false, live composite true: flag not compared, no write",
			specDesc:      "d",
			liveDesc:      ptr.To("d"),
			liveComposite: ptr.To(true),
		},
		{
			name:      "empty spec attributes against nil live attributes, no write",
			specAttrs: map[string][]string{},
		},
		{
			name:      "empty spec attributes against empty live attributes, no write",
			specAttrs: map[string][]string{},
			liveAttrs: &map[string][]string{},
		},
		{
			name:       "description differs, write",
			specDesc:   "d2",
			liveDesc:   ptr.To("d"),
			wantUpdate: true,
		},
		{
			name:       "live description nil, write",
			specDesc:   "d",
			wantUpdate: true,
		},
		{
			name:       "description removed from spec, write",
			liveDesc:   ptr.To("d"),
			wantUpdate: true,
		},
		{
			name:       "extra live attribute key, write",
			specAttrs:  map[string][]string{"k": {"a"}},
			liveAttrs:  &map[string][]string{"k": {"a"}, "x": {"1"}},
			wantUpdate: true,
		},
		{
			name:       "missing live attribute key, write",
			specAttrs:  map[string][]string{"k": {"a"}, "j": {"b"}},
			liveAttrs:  &map[string][]string{"k": {"a"}},
			wantUpdate: true,
		},
		{
			name:       "attribute value differs, write",
			specAttrs:  map[string][]string{"k": {"a"}},
			liveAttrs:  &map[string][]string{"k": {"b"}},
			wantUpdate: true,
		},
		{
			name:       "attribute value count differs, write",
			specAttrs:  map[string][]string{"k": {"a", "a"}},
			liveAttrs:  &map[string][]string{"k": {"a"}},
			wantUpdate: true,
		},
		{
			name:       "spec attributes against nil live attributes, write",
			specAttrs:  map[string][]string{"k": {"a"}},
			wantUpdate: true,
		},
		{
			name:       "empty spec attributes clear live attributes, write",
			specAttrs:  map[string][]string{},
			liveAttrs:  &map[string][]string{"x": {"1"}},
			wantUpdate: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockRoles := mocks.NewMockRolesClient(t)
			kClient := &keycloakapi.KeycloakClient{Roles: mockRoles}
			roleCtx := &RoleContext{}

			role := &keycloakApi.KeycloakRealmRole{}
			role.Spec.Name = testRoleName
			role.Spec.Description = tt.specDesc
			role.Spec.Attributes = tt.specAttrs
			role.Spec.Composite = tt.specComposite

			live := func() *keycloakapi.RoleRepresentation {
				return &keycloakapi.RoleRepresentation{
					Id:          ptr.To(roleID),
					Name:        ptr.To(testRoleName),
					Description: tt.liveDesc,
					Attributes:  tt.liveAttrs,
					Composite:   tt.liveComposite,
				}
			}

			mockRoles.EXPECT().GetRealmRole(
				context.Background(), "test-realm", testRoleName,
			).Return(live(), nil, nil)

			if tt.wantUpdate {
				want := live()
				want.Description = ptr.To(tt.specDesc)
				want.Composite = ptr.To(tt.specComposite)
				want.Attributes = &tt.specAttrs

				mockRoles.EXPECT().UpdateRealmRole(
					context.Background(), "test-realm", testRoleName, *want,
				).Return(nil, nil).Once()
			}

			err := NewCreateOrUpdateRole(kClient).Serve(context.Background(), role, "test-realm", roleCtx)
			require.NoError(t, err)
			assert.Equal(t, roleID, roleCtx.RoleID)
		})
	}
}

func TestCreateOrUpdateRole_Serve_GetRealmRoleError(t *testing.T) {
	mockRoles := mocks.NewMockRolesClient(t)
	kClient := &keycloakapi.KeycloakClient{Roles: mockRoles}

	role := &keycloakApi.KeycloakRealmRole{}
	role.Spec.Name = testRoleName

	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(nil, nil, errors.New("api error"))

	h := NewCreateOrUpdateRole(kClient)
	err := h.Serve(context.Background(), role, "test-realm", &RoleContext{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get realm role")
}

func TestCreateOrUpdateRole_Serve_MissingAfterCreate(t *testing.T) {
	mockRoles := mocks.NewMockRolesClient(t)
	kClient := &keycloakapi.KeycloakClient{Roles: mockRoles}
	roleCtx := &RoleContext{}

	role := &keycloakApi.KeycloakRealmRole{}
	role.Spec.Name = testRoleName

	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(nil, nil, keycloakapi.ErrNotFound).Once()

	mockRoles.EXPECT().CreateRealmRole(
		context.Background(), "test-realm", mock.Anything,
	).Return(nil, nil)

	// No role and no error on the re-read. Report it instead of dereferencing nil.
	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(nil, nil, nil).Once()

	h := NewCreateOrUpdateRole(kClient)
	err := h.Serve(context.Background(), role, "test-realm", roleCtx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not addressable after sync")
	assert.Empty(t, roleCtx.RoleID)
}

func TestCreateOrUpdateRole_Serve_ExistingRoleWithoutID_Matching(t *testing.T) {
	mockRoles := mocks.NewMockRolesClient(t)
	kClient := &keycloakapi.KeycloakClient{Roles: mockRoles}
	roleCtx := &RoleContext{}

	role := &keycloakApi.KeycloakRealmRole{}
	role.Spec.Name = testRoleName

	// The role matches the spec and has no id: no update, still an error.
	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(&keycloakapi.RoleRepresentation{Name: ptr.To(testRoleName)}, nil, nil)

	h := NewCreateOrUpdateRole(kClient)
	err := h.Serve(context.Background(), role, "test-realm", roleCtx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `realm role "test-role" has no id`)
	assert.Empty(t, roleCtx.RoleID)
}

func TestCreateOrUpdateRole_Serve_ExistingRoleWithoutID_Differing(t *testing.T) {
	mockRoles := mocks.NewMockRolesClient(t)
	kClient := &keycloakapi.KeycloakClient{Roles: mockRoles}
	roleCtx := &RoleContext{}

	role := &keycloakApi.KeycloakRealmRole{}
	role.Spec.Name = testRoleName
	role.Spec.Description = "new"

	// The role comes back without an id after the update.
	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(&keycloakapi.RoleRepresentation{Name: ptr.To(testRoleName), Description: ptr.To("old")}, nil, nil)

	mockRoles.EXPECT().UpdateRealmRole(
		context.Background(), "test-realm", testRoleName, mock.Anything,
	).Return(nil, nil)

	h := NewCreateOrUpdateRole(kClient)
	err := h.Serve(context.Background(), role, "test-realm", roleCtx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `realm role "test-role" has no id`)
	assert.Empty(t, roleCtx.RoleID)
}

func TestCreateOrUpdateRole_Serve_CreateError(t *testing.T) {
	mockRoles := mocks.NewMockRolesClient(t)
	kClient := &keycloakapi.KeycloakClient{Roles: mockRoles}

	role := &keycloakApi.KeycloakRealmRole{}
	role.Spec.Name = testRoleName

	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(nil, nil, keycloakapi.ErrNotFound)

	var nilAttrs map[string][]string

	mockRoles.EXPECT().CreateRealmRole(
		context.Background(), "test-realm",
		keycloakapi.RoleRepresentation{
			Name:        ptr.To(testRoleName),
			Description: ptr.To(""),
			Composite:   ptr.To(false),
			Attributes:  &nilAttrs,
		},
	).Return(nil, errors.New("create error"))

	h := NewCreateOrUpdateRole(kClient)
	err := h.Serve(context.Background(), role, "test-realm", &RoleContext{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create realm role")
}

func TestCreateOrUpdateRole_Serve_UpdateError(t *testing.T) {
	mockRoles := mocks.NewMockRolesClient(t)
	kClient := &keycloakapi.KeycloakClient{Roles: mockRoles}

	role := &keycloakApi.KeycloakRealmRole{}
	role.Spec.Name = testRoleName

	// Description differs from the spec, so the update runs.
	existingRole := &keycloakapi.RoleRepresentation{
		Id:          ptr.To("role-id-123"),
		Name:        ptr.To(testRoleName),
		Description: ptr.To("old"),
	}

	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(existingRole, nil, nil)

	var nilAttrs map[string][]string

	mockRoles.EXPECT().UpdateRealmRole(
		context.Background(), "test-realm", testRoleName,
		keycloakapi.RoleRepresentation{
			Id:          ptr.To("role-id-123"),
			Name:        ptr.To(testRoleName),
			Description: ptr.To(""),
			Composite:   ptr.To(false),
			Attributes:  &nilAttrs,
		},
	).Return(nil, errors.New("update error"))

	h := NewCreateOrUpdateRole(kClient)
	err := h.Serve(context.Background(), role, "test-realm", &RoleContext{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to update realm role")
}

func TestCreateOrUpdateRole_Serve_CreateOnlyKeepsExisting(t *testing.T) {
	mockRoles := mocks.NewMockRolesClient(t)
	kClient := &keycloakapi.KeycloakClient{Roles: mockRoles}
	roleCtx := &RoleContext{CreateOnly: true}

	role := &keycloakApi.KeycloakRealmRole{}
	role.Spec.Name = testRoleName
	role.Spec.Description = "Declared description"

	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(&keycloakapi.RoleRepresentation{
		Id:          ptr.To("role-id-123"),
		Name:        ptr.To(testRoleName),
		Description: ptr.To("Changed by the app"),
	}, nil, nil)

	h := NewCreateOrUpdateRole(kClient)
	err := h.Serve(context.Background(), role, "test-realm", roleCtx)
	require.NoError(t, err)
	assert.Equal(t, "role-id-123", roleCtx.RoleID)
	assert.True(t, roleCtx.SkipRemaining)
	mockRoles.AssertNotCalled(t, "UpdateRealmRole", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestCreateOrUpdateRole_Serve_CreateOnlyCreatesMissing(t *testing.T) {
	mockRoles := mocks.NewMockRolesClient(t)
	kClient := &keycloakapi.KeycloakClient{Roles: mockRoles}
	roleCtx := &RoleContext{CreateOnly: true}

	role := &keycloakApi.KeycloakRealmRole{}
	role.Spec.Name = testRoleName

	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(nil, nil, keycloakapi.ErrNotFound).Once()
	mockRoles.EXPECT().CreateRealmRole(context.Background(), "test-realm", mock.Anything).Return(nil, nil)
	mockRoles.EXPECT().GetRealmRole(
		context.Background(), "test-realm", testRoleName,
	).Return(&keycloakapi.RoleRepresentation{Id: ptr.To("role-id-new"), Name: ptr.To(testRoleName)}, nil, nil).Once()

	h := NewCreateOrUpdateRole(kClient)
	err := h.Serve(context.Background(), role, "test-realm", roleCtx)
	require.NoError(t, err)
	assert.Equal(t, "role-id-new", roleCtx.RoleID)
	assert.False(t, roleCtx.SkipRemaining)
}
