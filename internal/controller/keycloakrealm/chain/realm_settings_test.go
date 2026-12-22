package chain

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	v2mocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

func TestRealmSettings_ServeRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		realm           *keycloakApi.KeycloakRealm
		setupMock       func(*v2mocks.MockRealmClient)
		setupEventsMock func(*v2mocks.MockEventsClient)
		wantErr         require.ErrorAssertionFunc
	}{
		{
			// Empty spec overlaid on an empty current realm produces no diff, so
			// UpdateRealm is intentionally not stubbed here.
			name:  "minimal realm — no event config, no diff, no write",
			realm: &keycloakApi.KeycloakRealm{},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "").
					Return(&keycloakapi.RealmRepresentation{}, nil, nil)
			},
			setupEventsMock: func(_ *v2mocks.MockEventsClient) {},
			wantErr:         require.NoError,
		},
		{
			name: "with themes, security headers and password policies",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "realm1",
					Themes: &keycloakApi.RealmThemes{
						LoginTheme: ptr.To("LoginTheme test"),
					},
					BrowserSecurityHeaders: &map[string]string{
						"foo": "bar",
					},
					PasswordPolicies: []common.PasswordPolicy{
						{Type: "foo", Value: "bar"},
					},
					DisplayHTMLName: ptr.To("<div class=\"kc-logo-text\"><span>Example</span></div>"),
					FrontendURL:     "http://example.com",
				},
			},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "realm1").
					Return(&keycloakapi.RealmRepresentation{}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "realm1", mock.Anything).
					Return(nil, nil)
			},
			setupEventsMock: func(_ *v2mocks.MockEventsClient) {},
			wantErr:         require.NoError,
		},
		{
			name: "with event config — SetEventsConfig called",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "realm1",
					RealmEventConfig: &common.RealmEventConfig{
						EventsListeners:       []string{"foo", "bar"},
						AdminEventsEnabled:    ptr.To(true),
						AdminEventsExpiration: ptr.To(100),
					},
				},
			},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "realm1").
					Return(&keycloakapi.RealmRepresentation{}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "realm1", mock.Anything).
					Return(nil, nil)
			},
			setupEventsMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "realm1").
					Return(&keycloakapi.RealmEventsConfigRepresentation{}, nil, nil)
				m.EXPECT().SetEventsConfig(mock.Anything, "realm1", mock.Anything).
					Return(nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			name: "SetEventsConfig fails",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "realm1",
					RealmEventConfig: &common.RealmEventConfig{
						EventsListeners:    []string{"foo", "bar"},
						AdminEventsEnabled: ptr.To(true),
					},
				},
			},
			setupMock: func(_ *v2mocks.MockRealmClient) {},
			setupEventsMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "realm1").
					Return(&keycloakapi.RealmEventsConfigRepresentation{}, nil, nil)
				m.EXPECT().SetEventsConfig(mock.Anything, "realm1", mock.Anything).
					Return(nil, assert.AnError)
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unable to set realm event config")
			},
		},
		{
			name:  "GetRealm fails",
			realm: &keycloakApi.KeycloakRealm{},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "").
					Return(nil, nil, assert.AnError)
			},
			setupEventsMock: func(_ *v2mocks.MockEventsClient) {},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unable to get realm")
			},
		},
		{
			name: "UpdateRealm fails",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					DisplayName: ptr.To("New Name"),
				},
			},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "").
					Return(&keycloakapi.RealmRepresentation{}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "", mock.Anything).
					Return(nil, assert.AnError)
			},
			setupEventsMock: func(_ *v2mocks.MockEventsClient) {},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unable to update realm settings")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockRealm := v2mocks.NewMockRealmClient(t)
			tt.setupMock(mockRealm)

			mockEvents := v2mocks.NewMockEventsClient(t)
			tt.setupEventsMock(mockEvents)

			rs := RealmSettings{}
			kClient := &keycloakapi.KeycloakClient{Realms: mockRealm, Events: mockEvents}

			err := rs.ServeRequest(context.Background(), tt.realm, kClient)
			tt.wantErr(t, err)
		})
	}
}

func TestRealmSettings_ServeRequest_WithLogin(t *testing.T) {
	t.Parallel()

	realm := keycloakApi.KeycloakRealm{
		Spec: keycloakApi.KeycloakRealmSpec{
			RealmName: "realm-with-login",
			Login: &keycloakApi.RealmLogin{
				UserRegistration: true,
				ForgotPassword:   true,
				RememberMe:       true,
				LoginWithEmail:   true,
				VerifyEmail:      true,
			},
		},
	}

	mockRealm := v2mocks.NewMockRealmClient(t)
	mockRealm.EXPECT().GetRealm(mock.Anything, "realm-with-login").
		Return(&keycloakapi.RealmRepresentation{}, nil, nil)
	mockRealm.EXPECT().UpdateRealm(mock.Anything, "realm-with-login", mock.Anything).
		Return(nil, nil)

	rs := RealmSettings{}
	kClient := &keycloakapi.KeycloakClient{Realms: mockRealm}

	err := rs.ServeRequest(context.Background(), &realm, kClient)
	require.NoError(t, err)
}

func TestRealmSettings_ServeRequest_WithBruteForceDetection(t *testing.T) {
	t.Parallel()

	realm := keycloakApi.KeycloakRealm{
		Spec: keycloakApi.KeycloakRealmSpec{
			RealmName: "realm-with-brute-force",
			BruteForceDetection: &common.BruteForceDetection{
				BruteForceProtected:          ptr.To(true),
				BruteForceStrategy:           string(keycloakapi.BruteForceStrategyMultiple),
				PermanentLockout:             ptr.To(false),
				MaxFailureWaitSeconds:        ptr.To(900),
				MinimumQuickLoginWaitSeconds: ptr.To(60),
				WaitIncrementSeconds:         ptr.To(60),
				QuickLoginCheckMilliSeconds:  ptr.To(int64(1000)),
				MaxDeltaTimeSeconds:          ptr.To(43200),
				FailureFactor:                ptr.To(30),
				MaxTemporaryLockouts:         ptr.To(1),
				MaxSecondaryAuthFailures:     ptr.To(5),
			},
		},
	}

	mockRealm := v2mocks.NewMockRealmClient(t)
	mockRealm.EXPECT().GetRealm(mock.Anything, "realm-with-brute-force").
		Return(&keycloakapi.RealmRepresentation{}, nil, nil)
	mockRealm.EXPECT().UpdateRealm(mock.Anything, "realm-with-brute-force", mock.MatchedBy(func(rep keycloakapi.RealmRepresentation) bool {
		return assert.Equal(t, ptr.To(true), rep.BruteForceProtected) &&
			assert.Equal(t, ptr.To(keycloakapi.BruteForceStrategyMultiple), rep.BruteForceStrategy) &&
			assert.Equal(t, ptr.To(false), rep.PermanentLockout) &&
			assert.Equal(t, ptr.To(int32(900)), rep.MaxFailureWaitSeconds) &&
			assert.Equal(t, ptr.To(int32(60)), rep.MinimumQuickLoginWaitSeconds) &&
			assert.Equal(t, ptr.To(int32(60)), rep.WaitIncrementSeconds) &&
			assert.Equal(t, ptr.To(int64(1000)), rep.QuickLoginCheckMilliSeconds) &&
			assert.Equal(t, ptr.To(int32(43200)), rep.MaxDeltaTimeSeconds) &&
			assert.Equal(t, ptr.To(int32(30)), rep.FailureFactor) &&
			assert.Equal(t, ptr.To(int32(1)), rep.MaxTemporaryLockouts) &&
			assert.Equal(t, ptr.To(int32(5)), rep.MaxSecondaryAuthFailures)
	})).Return(nil, nil)

	rs := RealmSettings{}
	kClient := &keycloakapi.KeycloakClient{Realms: mockRealm}

	err := rs.ServeRequest(context.Background(), &realm, kClient)
	require.NoError(t, err)
}

func TestRealmSettings_ServeRequest_WithSSOSessionSettings(t *testing.T) {
	t.Parallel()

	realm := keycloakApi.KeycloakRealm{
		Spec: keycloakApi.KeycloakRealmSpec{
			RealmName: "realm-with-sso-session",
			Login: &keycloakApi.RealmLogin{
				RememberMe: true,
			},
			Sessions: &common.RealmSessions{
				SSOSessionSettings: &common.RealmSSOSessionSettings{
					IdleTimeout:           1801,
					MaxLifespan:           36002,
					IdleTimeoutRememberMe: 3603,
					MaxLifespanRememberMe: 72004,
				},
				SSOOfflineSessionSettings: &common.RealmSSOOfflineSessionSettings{
					IdleTimeout:        2592007,
					MaxLifespanEnabled: true,
					MaxLifespan:        5184008,
				},
				SSOLoginSettings: &common.RealmSSOLoginSettings{
					AccessCodeLifespanLogin:      1809,
					AccessCodeLifespanUserAction: 310,
				},
			},
		},
	}

	mockRealm := v2mocks.NewMockRealmClient(t)
	mockRealm.EXPECT().GetRealm(mock.Anything, "realm-with-sso-session").
		Return(&keycloakapi.RealmRepresentation{}, nil, nil)
	mockRealm.EXPECT().UpdateRealm(mock.Anything, "realm-with-sso-session", mock.Anything).
		Return(nil, nil)

	rs := RealmSettings{}
	kClient := &keycloakapi.KeycloakClient{Realms: mockRealm}

	err := rs.ServeRequest(context.Background(), &realm, kClient)
	require.NoError(t, err)
}
