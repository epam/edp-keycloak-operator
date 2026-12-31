package chain

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	"github.com/epam/edp-keycloak-operator/api/common"
	v1 "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/api/v1alpha1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	v2mocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

func TestPutRealmSettings_ServeRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		realm           *v1alpha1.ClusterKeycloakRealm
		setupMocks      func(*v2mocks.MockRealmClient)
		setupEventsMock func(*v2mocks.MockEventsClient)
		expectedError   string
	}{
		{
			// Empty spec overlaid on an empty current realm produces no diff, so
			// UpdateRealm is intentionally not stubbed here.
			name: "successful realm settings update with minimal configuration, no diff, no write",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					RealmName: "test-realm",
				},
			},
			setupMocks: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{}, nil, nil)
			},
			setupEventsMock: func(_ *v2mocks.MockEventsClient) {},
		},
		{
			name: "successful realm settings update with full configuration",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					RealmName:            "test-realm",
					FrontendURL:          "https://example.com",
					DisplayHTMLName:      ptr.To("<div>Test</div>"),
					DisplayName:          ptr.To("Test Realm"),
					OrganizationsEnabled: ptr.To(true),
					RealmEventConfig: &common.RealmEventConfig{
						AdminEventsDetailsEnabled: ptr.To(true),
						AdminEventsEnabled:        ptr.To(true),
						AdminEventsExpiration:     ptr.To(3600),
						EnabledEventTypes:         []string{"LOGIN", "LOGOUT"},
						EventsEnabled:             ptr.To(true),
						EventsExpiration:          ptr.To(7200),
						EventsListeners:           []string{"jboss-logging"},
					},
					Themes: &v1alpha1.ClusterRealmThemes{
						LoginTheme:        ptr.To("keycloak"),
						AccountTheme:      ptr.To("keycloak"),
						AdminConsoleTheme: ptr.To("keycloak"),
						EmailTheme:        ptr.To("keycloak"),
					},
					Localization: &v1alpha1.RealmLocalization{
						InternationalizationEnabled: ptr.To(true),
					},
					BrowserSecurityHeaders: &map[string]string{
						"X-Frame-Options": "SAMEORIGIN",
					},
					PasswordPolicies: []common.PasswordPolicy{
						{Type: "length", Value: "8"},
					},
					TokenSettings: &common.TokenSettings{
						DefaultSignatureAlgorithm: "RS256",
						RevokeRefreshToken:        true,
					},
				},
			},
			setupMocks: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "test-realm", mock.Anything).
					Return(nil, nil)
			},
			setupEventsMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{}, nil, nil)
				m.EXPECT().SetEventsConfig(mock.Anything, "test-realm", mock.Anything).
					Return(nil, nil)
			},
		},
		{
			name: "error when SetEventsConfig fails",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					RealmName: "test-realm",
					RealmEventConfig: &common.RealmEventConfig{
						EventsEnabled: ptr.To(true),
					},
				},
			},
			setupMocks: func(_ *v2mocks.MockRealmClient) {},
			setupEventsMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{}, nil, nil)
				m.EXPECT().SetEventsConfig(mock.Anything, "test-realm", mock.Anything).
					Return(nil, assert.AnError)
			},
			expectedError: "unable to set realm event config",
		},
		{
			name: "error when GetRealm fails",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					RealmName: "test-realm",
				},
			},
			setupMocks: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(nil, nil, assert.AnError)
			},
			setupEventsMock: func(_ *v2mocks.MockEventsClient) {},
			expectedError:   "unable to get realm",
		},
		{
			name: "error when UpdateRealm fails",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					RealmName:   "test-realm",
					DisplayName: ptr.To("New Name"),
				},
			},
			setupMocks: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "test-realm", mock.Anything).
					Return(nil, assert.AnError)
			},
			setupEventsMock: func(_ *v2mocks.MockEventsClient) {},
			expectedError:   "unable to update realm settings",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockRealm := v2mocks.NewMockRealmClient(t)
			tt.setupMocks(mockRealm)

			mockEvents := v2mocks.NewMockEventsClient(t)
			tt.setupEventsMock(mockEvents)

			handler := NewPutRealmSettings()
			kClient := &keycloakapi.KeycloakClient{Realms: mockRealm, Events: mockEvents}

			err := handler.ServeRequest(context.Background(), tt.realm, kClient)

			if tt.expectedError != "" {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestPutRealmSettings_ServeRequest_WithLogin(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		realm         *v1alpha1.ClusterKeycloakRealm
		expectedError require.ErrorAssertionFunc
	}{
		{
			name: "successful realm settings update with login configuration",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					RealmName: "test-realm",
					Login: &v1.RealmLogin{
						UserRegistration: true,
						ForgotPassword:   true,
						RememberMe:       true,
						LoginWithEmail:   true,
						VerifyEmail:      true,
					},
				},
			},
			expectedError: require.NoError,
		},
		{
			name: "successful realm settings update with partial login configuration",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					RealmName: "test-realm",
					Login: &v1.RealmLogin{
						UserRegistration: true,
						RememberMe:       true,
					},
				},
			},
			expectedError: require.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockRealm := v2mocks.NewMockRealmClient(t)
			mockRealm.EXPECT().GetRealm(mock.Anything, "test-realm").
				Return(&keycloakapi.RealmRepresentation{}, nil, nil)
			mockRealm.EXPECT().UpdateRealm(mock.Anything, "test-realm", mock.Anything).
				Return(nil, nil)

			handler := NewPutRealmSettings()
			kClient := &keycloakapi.KeycloakClient{Realms: mockRealm}

			err := handler.ServeRequest(context.Background(), tt.realm, kClient)
			tt.expectedError(t, err)
		})
	}
}

func TestPutRealmSettings_ServeRequest_WithBruteForceDetection(t *testing.T) {
	t.Parallel()

	realm := &v1alpha1.ClusterKeycloakRealm{
		Spec: v1alpha1.ClusterKeycloakRealmSpec{
			RealmName: "test-realm",
			BruteForceDetection: &common.BruteForceDetection{
				BruteForceProtected:          ptr.To(true),
				BruteForceStrategy:           string(keycloakapi.BruteForceStrategyLinear),
				PermanentLockout:             ptr.To(true),
				MaxFailureWaitSeconds:        ptr.To(600),
				MinimumQuickLoginWaitSeconds: ptr.To(30),
				WaitIncrementSeconds:         ptr.To(30),
				QuickLoginCheckMilliSeconds:  ptr.To(int64(500)),
				MaxDeltaTimeSeconds:          ptr.To(21600),
				FailureFactor:                ptr.To(10),
				MaxTemporaryLockouts:         ptr.To(2),
				MaxSecondaryAuthFailures:     ptr.To(5),
			},
		},
	}

	mockRealm := v2mocks.NewMockRealmClient(t)
	mockRealm.EXPECT().GetRealm(mock.Anything, "test-realm").
		Return(&keycloakapi.RealmRepresentation{}, nil, nil)
	mockRealm.EXPECT().UpdateRealm(mock.Anything, "test-realm", mock.MatchedBy(func(rep keycloakapi.RealmRepresentation) bool {
		return assert.Equal(t, ptr.To(true), rep.BruteForceProtected) &&
			assert.Equal(t, ptr.To(keycloakapi.BruteForceStrategyLinear), rep.BruteForceStrategy) &&
			assert.Equal(t, ptr.To(true), rep.PermanentLockout) &&
			assert.Equal(t, ptr.To(int32(600)), rep.MaxFailureWaitSeconds) &&
			assert.Equal(t, ptr.To(int32(30)), rep.MinimumQuickLoginWaitSeconds) &&
			assert.Equal(t, ptr.To(int32(30)), rep.WaitIncrementSeconds) &&
			assert.Equal(t, ptr.To(int64(500)), rep.QuickLoginCheckMilliSeconds) &&
			assert.Equal(t, ptr.To(int32(21600)), rep.MaxDeltaTimeSeconds) &&
			assert.Equal(t, ptr.To(int32(10)), rep.FailureFactor) &&
			assert.Equal(t, ptr.To(int32(2)), rep.MaxTemporaryLockouts) &&
			assert.Equal(t, ptr.To(int32(5)), rep.MaxSecondaryAuthFailures)
	})).Return(nil, nil)

	handler := NewPutRealmSettings()
	kClient := &keycloakapi.KeycloakClient{Realms: mockRealm}

	err := handler.ServeRequest(context.Background(), realm, kClient)
	require.NoError(t, err)
}

func TestPutRealmSettings_ServeRequest_WithSSOSessionSettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		realm         *v1alpha1.ClusterKeycloakRealm
		expectedError require.ErrorAssertionFunc
	}{
		{
			name: "successful realm settings update with all session types",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					RealmName: "test-realm",
					Sessions: &common.RealmSessions{
						SSOSessionSettings: &common.RealmSSOSessionSettings{
							IdleTimeout:           1800,
							MaxLifespan:           36000,
							IdleTimeoutRememberMe: 3600,
							MaxLifespanRememberMe: 72000,
						},
						SSOOfflineSessionSettings: &common.RealmSSOOfflineSessionSettings{
							IdleTimeout:        2592000,
							MaxLifespanEnabled: true,
							MaxLifespan:        5184000,
						},
						SSOLoginSettings: &common.RealmSSOLoginSettings{
							AccessCodeLifespanLogin:      1800,
							AccessCodeLifespanUserAction: 300,
						},
					},
				},
			},
			expectedError: require.NoError,
		},
		{
			name: "successful realm settings update with all session types and login",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					RealmName: "test-realm",
					Login: &v1.RealmLogin{
						RememberMe: true,
					},
					Sessions: &common.RealmSessions{
						SSOSessionSettings: &common.RealmSSOSessionSettings{
							IdleTimeout: 1800,
							MaxLifespan: 36000,
						},
					},
				},
			},
			expectedError: require.NoError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mockRealm := v2mocks.NewMockRealmClient(t)
			mockRealm.EXPECT().GetRealm(mock.Anything, "test-realm").
				Return(&keycloakapi.RealmRepresentation{}, nil, nil)
			mockRealm.EXPECT().UpdateRealm(mock.Anything, "test-realm", mock.Anything).
				Return(nil, nil)

			handler := NewPutRealmSettings()
			kClient := &keycloakapi.KeycloakClient{Realms: mockRealm}

			err := handler.ServeRequest(context.Background(), tt.realm, kClient)
			tt.expectedError(t, err)
		})
	}
}
