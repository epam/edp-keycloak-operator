package chain

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	v2mocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

func TestSendActionsEmail_Serve(t *testing.T) {
	sentAt := metav1.NewTime(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
	earlier := metav1.NewTime(sentAt.Add(-time.Hour))

	request := func(id string) *keycloakApi.ActionsEmail {
		return &keycloakApi.ActionsEmail{
			RequestID:   id,
			Actions:     []string{"VERIFY_EMAIL", "UPDATE_PASSWORD"},
			Lifespan:    ptr.To[int32](259200),
			ClientID:    "my-app",
			RedirectURI: "https://my-app.example.com/",
		}
	}

	wantParams := &keycloakapi.ExecuteActionsEmailParams{
		Lifespan:    ptr.To[int32](259200),
		ClientId:    ptr.To("my-app"),
		RedirectUri: ptr.To("https://my-app.example.com/"),
	}

	tests := []struct {
		name       string
		spec       *keycloakApi.ActionsEmail
		status     *keycloakApi.ActionsEmailStatus
		mockSetup  func(u *v2mocks.MockUsersClient)
		wantErr    require.ErrorAssertionFunc
		wantStatus *keycloakApi.ActionsEmailStatus
	}{
		{
			name:       "no request sends nothing",
			mockSetup:  func(u *v2mocks.MockUsersClient) {},
			wantErr:    require.NoError,
			wantStatus: nil,
		},
		{
			name: "new request sends the e-mail and records it",
			spec: request("1"),
			mockSetup: func(u *v2mocks.MockUsersClient) {
				u.EXPECT().ExecuteActionsEmail(
					context.Background(), "test-realm", "user-1",
					[]string{"VERIFY_EMAIL", "UPDATE_PASSWORD"}, wantParams,
				).Return(nil, nil)
			},
			wantErr: require.NoError,
			wantStatus: &keycloakApi.ActionsEmailStatus{
				RequestID: "1",
				SentAt:    &sentAt,
				Message:   actionsEmailSentMessage,
			},
		},
		{
			name: "request already sent sends nothing",
			spec: request("1"),
			status: &keycloakApi.ActionsEmailStatus{
				RequestID: "1",
				SentAt:    &earlier,
				Message:   actionsEmailSentMessage,
			},
			mockSetup: func(u *v2mocks.MockUsersClient) {},
			wantErr:   require.NoError,
			wantStatus: &keycloakApi.ActionsEmailStatus{
				RequestID: "1",
				SentAt:    &earlier,
				Message:   actionsEmailSentMessage,
			},
		},
		{
			name: "changed request sends the e-mail again",
			spec: request("2"),
			status: &keycloakApi.ActionsEmailStatus{
				RequestID: "1",
				SentAt:    &earlier,
				Message:   actionsEmailSentMessage,
			},
			mockSetup: func(u *v2mocks.MockUsersClient) {
				u.EXPECT().ExecuteActionsEmail(
					context.Background(), "test-realm", "user-1",
					[]string{"VERIFY_EMAIL", "UPDATE_PASSWORD"}, wantParams,
				).Return(nil, nil)
			},
			wantErr: require.NoError,
			wantStatus: &keycloakApi.ActionsEmailStatus{
				RequestID: "2",
				SentAt:    &sentAt,
				Message:   actionsEmailSentMessage,
			},
		},
		{
			name: "optional parameters are omitted when empty",
			spec: &keycloakApi.ActionsEmail{RequestID: "1", Actions: []string{"UPDATE_PASSWORD"}},
			mockSetup: func(u *v2mocks.MockUsersClient) {
				u.EXPECT().ExecuteActionsEmail(
					context.Background(), "test-realm", "user-1",
					[]string{"UPDATE_PASSWORD"}, &keycloakapi.ExecuteActionsEmailParams{},
				).Return(nil, nil)
			},
			wantErr: require.NoError,
			wantStatus: &keycloakApi.ActionsEmailStatus{
				RequestID: "1",
				SentAt:    &sentAt,
				Message:   actionsEmailSentMessage,
			},
		},
		{
			name: "failure keeps the last sent request and records the error",
			spec: request("2"),
			status: &keycloakApi.ActionsEmailStatus{
				RequestID: "1",
				SentAt:    &earlier,
				Message:   actionsEmailSentMessage,
			},
			mockSetup: func(u *v2mocks.MockUsersClient) {
				u.EXPECT().ExecuteActionsEmail(
					context.Background(), "test-realm", "user-1",
					[]string{"VERIFY_EMAIL", "UPDATE_PASSWORD"}, wantParams,
				).Return(nil, errors.New("failed to send execute actions email"))
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), `unable to send actions e-mail for request "2"`)
			},
			wantStatus: &keycloakApi.ActionsEmailStatus{
				RequestID: "1",
				SentAt:    &earlier,
				Message:   `unable to send actions e-mail for request "2": failed to send execute actions email`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockUsers := v2mocks.NewMockUsersClient(t)
			tt.mockSetup(mockUsers)

			h := NewSendActionsEmail(&keycloakapi.KeycloakClient{Users: mockUsers})
			h.now = func() metav1.Time { return sentAt }

			user := &keycloakApi.KeycloakRealmUser{
				ObjectMeta: metav1.ObjectMeta{Name: testUserCRName, Namespace: defaultNamespace},
				Spec: keycloakApi.KeycloakRealmUserSpec{
					Username:     testUsername,
					ActionsEmail: tt.spec,
				},
				Status: keycloakApi.KeycloakRealmUserStatus{ActionsEmail: tt.status},
			}

			err := h.Serve(context.Background(), user, "test-realm", &UserContext{UserID: "user-1"})

			tt.wantErr(t, err)
			assert.Equal(t, tt.wantStatus, user.Status.ActionsEmail)
		})
	}
}
