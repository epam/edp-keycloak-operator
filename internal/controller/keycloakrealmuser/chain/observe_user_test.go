package chain

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	v2mocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

func TestObserveUser_Serve(t *testing.T) {
	tests := []struct {
		name       string
		status     keycloakApi.KeycloakRealmUserStatus
		mockSetup  func(u *v2mocks.MockUsersClient)
		wantErr    require.ErrorAssertionFunc
		wantStatus keycloakApi.KeycloakRealmUserStatus
	}{
		{
			name: "invited user without password",
			mockSetup: func(u *v2mocks.MockUsersClient) {
				u.EXPECT().GetUser(context.Background(), "test-realm", "user-1").
					Return(&keycloakapi.UserRepresentation{EmailVerified: ptr.To(false), RequiredActions: &[]string{}}, nil, nil)
				u.EXPECT().GetUserCredentials(context.Background(), "test-realm", "user-1").
					Return([]keycloakapi.CredentialRepresentation{}, nil, nil)
			},
			wantErr:    require.NoError,
			wantStatus: keycloakApi.KeycloakRealmUserStatus{},
		},
		{
			name:   "user who completed the setup",
			status: keycloakApi.KeycloakRealmUserStatus{RequiredActions: []string{updatePasswordAction}},
			mockSetup: func(u *v2mocks.MockUsersClient) {
				u.EXPECT().GetUser(context.Background(), "test-realm", "user-1").
					Return(&keycloakapi.UserRepresentation{EmailVerified: ptr.To(true), RequiredActions: &[]string{}}, nil, nil)
				u.EXPECT().GetUserCredentials(context.Background(), "test-realm", "user-1").
					Return([]keycloakapi.CredentialRepresentation{{Type: ptr.To("otp")}, {Type: ptr.To("password")}}, nil, nil)
			},
			wantErr:    require.NoError,
			wantStatus: keycloakApi.KeycloakRealmUserStatus{EmailVerified: true, HasPassword: true},
		},
		{
			name: "required actions are sorted",
			mockSetup: func(u *v2mocks.MockUsersClient) {
				u.EXPECT().GetUser(context.Background(), "test-realm", "user-1").
					Return(&keycloakapi.UserRepresentation{RequiredActions: &[]string{updatePasswordAction, "CONFIGURE_TOTP"}}, nil, nil)
				u.EXPECT().GetUserCredentials(context.Background(), "test-realm", "user-1").
					Return(nil, nil, nil)
			},
			wantErr:    require.NoError,
			wantStatus: keycloakApi.KeycloakRealmUserStatus{RequiredActions: []string{"CONFIGURE_TOTP", updatePasswordAction}},
		},
		{
			name:   "failure keeps the status",
			status: keycloakApi.KeycloakRealmUserStatus{EmailVerified: true},
			mockSetup: func(u *v2mocks.MockUsersClient) {
				u.EXPECT().GetUser(context.Background(), "test-realm", "user-1").
					Return(&keycloakapi.UserRepresentation{}, nil, nil)
				u.EXPECT().GetUserCredentials(context.Background(), "test-realm", "user-1").
					Return(nil, nil, errors.New("forbidden"))
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.ErrorContains(t, err, "unable to get user credentials")
			},
			wantStatus: keycloakApi.KeycloakRealmUserStatus{EmailVerified: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsers := v2mocks.NewMockUsersClient(t)
			tt.mockSetup(mockUsers)

			user := &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{Name: testUserCRName, Namespace: defaultNamespace},
				Spec:       keycloakApi.KeycloakRealmUserSpec{Username: testUsername},
				Status:     tt.status,
			}

			err := NewObserveUser(&keycloakapi.KeycloakClient{Users: mockUsers}).
				Serve(context.Background(), user, "test-realm", &UserContext{UserID: "user-1"})

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantStatus, user.Status)
		})
	}
}
