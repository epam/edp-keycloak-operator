package realmbuilder

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"k8s.io/utils/ptr"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/api/v1alpha1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	v2mocks "github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi/mocks"
)

func TestBuildRealmRepresentationFromV1(t *testing.T) {
	loginTheme := "custom-login"
	accountTheme := "custom-account"

	tests := []struct {
		name  string
		realm *keycloakApi.KeycloakRealm
		check func(t *testing.T, got keycloakapi.RealmRepresentation)
	}{
		{
			name: "minimal configuration",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					DisplayName:     ptr.To("Test Realm"),
					DisplayHTMLName: ptr.To("<b>Test</b>"),
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To("Test Realm"), got.DisplayName)
				assert.Equal(t, ptr.To("<b>Test</b>"), got.DisplayNameHtml)
				assert.Nil(t, got.OrganizationsEnabled)
				assert.Nil(t, got.LoginTheme)
				assert.Nil(t, got.Attributes)
			},
		},
		{
			name: "unset display fields stay nil to preserve live Keycloak values",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{RealmName: "test"},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Nil(t, got.DisplayName)
				assert.Nil(t, got.DisplayNameHtml)
				assert.Nil(t, got.OrganizationsEnabled)
			},
		},
		{
			name: "empty display values explicitly clear the fields",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					DisplayName:          ptr.To(""),
					DisplayHTMLName:      ptr.To(""),
					OrganizationsEnabled: ptr.To(false),
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To(""), got.DisplayName)
				assert.Equal(t, ptr.To(""), got.DisplayNameHtml)
				assert.Equal(t, ptr.To(false), got.OrganizationsEnabled)
			},
		},
		{
			name: "with themes",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					Themes: &keycloakApi.RealmThemes{
						LoginTheme:                  &loginTheme,
						AccountTheme:                &accountTheme,
						InternationalizationEnabled: ptr.To(true), //nolint:staticcheck // covers the deprecated themes field
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, &loginTheme, got.LoginTheme)
				assert.Equal(t, &accountTheme, got.AccountTheme)
				assert.Equal(t, ptr.To(true), got.InternationalizationEnabled)
			},
		},
		{
			name: "with frontend URL stored in attributes",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					FrontendURL: "https://example.com",
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				require.NotNil(t, got.Attributes)
				assert.Equal(t, "https://example.com", (*got.Attributes)["frontendUrl"])
			},
		},
		{
			name: "with realm attributes, frontendUrl wins over the same key",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					FrontendURL: "https://example.com",
					Attributes: map[string]string{
						"allowedProtocolMapperTypesForClientAdministrators": "oidc-audience-mapper",
						"frontendUrl": "https://ignored.example.com",
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				require.NotNil(t, got.Attributes)
				assert.Equal(t, map[string]string{
					"allowedProtocolMapperTypesForClientAdministrators": "oidc-audience-mapper",
					"frontendUrl": "https://example.com",
				}, *got.Attributes)
			},
		},
		{
			name: "with browser security headers",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					BrowserSecurityHeaders: &map[string]string{
						"X-Frame-Options": "SAMEORIGIN",
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				require.NotNil(t, got.BrowserSecurityHeaders)
				assert.Equal(t, "SAMEORIGIN", (*got.BrowserSecurityHeaders)["X-Frame-Options"])
			},
		},
		{
			name: "with password policies formatted as string",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					PasswordPolicies: []common.PasswordPolicy{
						{Type: "length", Value: "8"},
						{Type: "upperCase", Value: "1"},
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				require.NotNil(t, got.PasswordPolicy)
				assert.Equal(t, "length(8) and upperCase(1)", *got.PasswordPolicy)
			},
		},
		{
			name: "with token settings",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					TokenSettings: &common.TokenSettings{
						DefaultSignatureAlgorithm:           "RS256",
						RevokeRefreshToken:                  true,
						RefreshTokenMaxReuse:                3,
						AccessTokenLifespan:                 300,
						AccessTokenLifespanForImplicitFlow:  900,
						AccessCodeLifespan:                  60,
						ActionTokenGeneratedByUserLifespan:  300,
						ActionTokenGeneratedByAdminLifespan: 43200,
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To("RS256"), got.DefaultSignatureAlgorithm)
				assert.Equal(t, ptr.To(true), got.RevokeRefreshToken)
				assert.Equal(t, ptr.To(int32(3)), got.RefreshTokenMaxReuse)
				assert.Equal(t, ptr.To(int32(300)), got.AccessTokenLifespan)
				assert.Equal(t, ptr.To(int32(900)), got.AccessTokenLifespanForImplicitFlow)
				assert.Equal(t, ptr.To(int32(60)), got.AccessCodeLifespan)
				assert.Equal(t, ptr.To(int32(300)), got.ActionTokenGeneratedByUserLifespan)
				assert.Equal(t, ptr.To(int32(43200)), got.ActionTokenGeneratedByAdminLifespan)
			},
		},
		{
			name: "with admin events expiration stored in attributes",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmEventConfig: &common.RealmEventConfig{
						AdminEventsEnabled:    ptr.To(true),
						AdminEventsExpiration: ptr.To(3600),
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				require.NotNil(t, got.Attributes)
				assert.Equal(t, "3600", (*got.Attributes)["adminEventsExpiration"])
			},
		},
		{
			name: "unset admin events expiration is not written when admin events enabled",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmEventConfig: &common.RealmEventConfig{
						AdminEventsEnabled: ptr.To(true),
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				if got.Attributes != nil {
					assert.NotContains(t, *got.Attributes, "adminEventsExpiration")
				}
			},
		},
		{
			name: "admin events expiration not set when admin events disabled",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmEventConfig: &common.RealmEventConfig{
						AdminEventsEnabled:    ptr.To(false),
						AdminEventsExpiration: ptr.To(3600),
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				if got.Attributes != nil {
					assert.NotContains(t, *got.Attributes, "adminEventsExpiration")
				}
			},
		},
		{
			name: "admin events expiration not set when admin events nil (omitted)",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmEventConfig: &common.RealmEventConfig{
						AdminEventsExpiration: ptr.To(3600),
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				if got.Attributes != nil {
					assert.NotContains(t, *got.Attributes, "adminEventsExpiration")
				}
			},
		},
		{
			name: "with login settings",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					Login: &keycloakApi.RealmLogin{
						UserRegistration: true,
						ForgotPassword:   true,
						RememberMe:       true,
						EmailAsUsername:  false,
						LoginWithEmail:   true,
						DuplicateEmails:  false,
						VerifyEmail:      true,
						EditUsername:     false,
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To(true), got.RegistrationAllowed)
				assert.Equal(t, ptr.To(true), got.ResetPasswordAllowed)
				assert.Equal(t, ptr.To(true), got.RememberMe)
				assert.Equal(t, ptr.To(false), got.RegistrationEmailAsUsername)
				assert.Equal(t, ptr.To(true), got.LoginWithEmailAllowed)
				assert.Equal(t, ptr.To(false), got.DuplicateEmailsAllowed)
				assert.Equal(t, ptr.To(true), got.VerifyEmail)
				assert.Equal(t, ptr.To(false), got.EditUsernameAllowed)
			},
		},
		{
			name: "with session settings",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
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
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To(int32(1800)), got.SsoSessionIdleTimeout)
				assert.Equal(t, ptr.To(int32(36000)), got.SsoSessionMaxLifespan)
				assert.Equal(t, ptr.To(int32(3600)), got.SsoSessionIdleTimeoutRememberMe)
				assert.Equal(t, ptr.To(int32(72000)), got.SsoSessionMaxLifespanRememberMe)
				assert.Equal(t, ptr.To(int32(2592000)), got.OfflineSessionIdleTimeout)
				assert.Equal(t, ptr.To(true), got.OfflineSessionMaxLifespanEnabled)
				assert.Equal(t, ptr.To(int32(5184000)), got.OfflineSessionMaxLifespan)
				assert.Equal(t, ptr.To(int32(1800)), got.AccessCodeLifespanLogin)
				assert.Equal(t, ptr.To(int32(300)), got.AccessCodeLifespanUserAction)
			},
		},
		{
			name: "with localization — spec.localization overrides themes.internationalizationEnabled",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					Themes: &keycloakApi.RealmThemes{
						InternationalizationEnabled: ptr.To(false), //nolint:staticcheck // covers the deprecated themes field
					},
					Localization: &keycloakApi.RealmLocalization{
						InternationalizationEnabled: ptr.To(true),
						SupportedLocales:            []string{"en", "nl"},
						DefaultLocale:               ptr.To("nl"),
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To(true), got.InternationalizationEnabled)
				require.NotNil(t, got.SupportedLocales)
				assert.Equal(t, []string{"en", "nl"}, *got.SupportedLocales)
				assert.Equal(t, ptr.To("nl"), got.DefaultLocale)
				assert.Nil(t, got.LocalizationTexts)
			},
		},
		{
			name: "with brute force detection",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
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
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To(true), got.BruteForceProtected)
				assert.Equal(t, ptr.To(keycloakapi.BruteForceStrategyMultiple), got.BruteForceStrategy)
				assert.Equal(t, ptr.To(false), got.PermanentLockout)
				assert.Equal(t, ptr.To(int32(900)), got.MaxFailureWaitSeconds)
				assert.Equal(t, ptr.To(int32(60)), got.MinimumQuickLoginWaitSeconds)
				assert.Equal(t, ptr.To(int32(60)), got.WaitIncrementSeconds)
				assert.Equal(t, ptr.To(int64(1000)), got.QuickLoginCheckMilliSeconds)
				assert.Equal(t, ptr.To(int32(43200)), got.MaxDeltaTimeSeconds)
				assert.Equal(t, ptr.To(int32(30)), got.FailureFactor)
				assert.Equal(t, ptr.To(int32(1)), got.MaxTemporaryLockouts)
			},
		},
		{
			name: "brute force detection nil fields left unset",
			realm: &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					BruteForceDetection: &common.BruteForceDetection{
						FailureFactor: ptr.To(5),
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To(int32(5)), got.FailureFactor)
				assert.Nil(t, got.BruteForceProtected)
				assert.Nil(t, got.BruteForceStrategy)
				assert.Nil(t, got.MaxTemporaryLockouts)
				assert.Nil(t, got.PermanentLockout)
				assert.Nil(t, got.MaxFailureWaitSeconds)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildRealmRepresentationFromV1(tt.realm)
			tt.check(t, got)
		})
	}
}

func TestBuildRealmRepresentationFromV1KeepsSpecAttributes(t *testing.T) {
	t.Parallel()

	realm := &keycloakApi.KeycloakRealm{
		Spec: keycloakApi.KeycloakRealmSpec{
			FrontendURL: "https://example.com",
			Attributes:  map[string]string{"cibaInterval": "5"},
		},
	}

	got := BuildRealmRepresentationFromV1(realm)

	require.NotNil(t, got.Attributes)
	assert.Equal(t, "https://example.com", (*got.Attributes)["frontendUrl"])
	assert.Equal(t, map[string]string{"cibaInterval": "5"}, realm.Spec.Attributes)
}

func TestBuildRealmRepresentationFromV1Alpha1(t *testing.T) {
	loginTheme := "custom-login"

	tests := []struct {
		name  string
		realm *v1alpha1.ClusterKeycloakRealm
		check func(t *testing.T, got keycloakapi.RealmRepresentation)
	}{
		{
			name: "minimal configuration",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					DisplayName:     ptr.To("Test Realm"),
					DisplayHTMLName: ptr.To("<b>Test</b>"),
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To("Test Realm"), got.DisplayName)
				assert.Equal(t, ptr.To("<b>Test</b>"), got.DisplayNameHtml)
				assert.Nil(t, got.OrganizationsEnabled)
			},
		},
		{
			name: "unset display fields stay nil to preserve live Keycloak values",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{RealmName: "test"},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Nil(t, got.DisplayName)
				assert.Nil(t, got.DisplayNameHtml)
				assert.Nil(t, got.OrganizationsEnabled)
			},
		},
		{
			name: "with themes",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					Themes: &v1alpha1.ClusterRealmThemes{
						LoginTheme: &loginTheme,
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, &loginTheme, got.LoginTheme)
				assert.Nil(t, got.InternationalizationEnabled)
			},
		},
		{
			name: "with localization separate from themes",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					Localization: &v1alpha1.RealmLocalization{
						InternationalizationEnabled: ptr.To(true),
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To(true), got.InternationalizationEnabled)
				assert.Nil(t, got.LoginTheme)
			},
		},
		{
			name: "with localization — supportedLocales and defaultLocale mapped, localizationTexts excluded from PUT overlay",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					Localization: &v1alpha1.RealmLocalization{
						SupportedLocales: []string{"fr"},
						DefaultLocale:    ptr.To("fr"),
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				require.NotNil(t, got.SupportedLocales)
				assert.Equal(t, []string{"fr"}, *got.SupportedLocales)
				assert.Equal(t, ptr.To("fr"), got.DefaultLocale)
				assert.Nil(t, got.LocalizationTexts)
			},
		},
		{
			name: "with frontend URL stored in attributes",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					FrontendURL: "https://example.com",
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				require.NotNil(t, got.Attributes)
				assert.Equal(t, "https://example.com", (*got.Attributes)["frontendUrl"])
			},
		},
		{
			name: "with realm attributes",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					Attributes: map[string]string{
						"allowedProtocolMapperTypesForClientAdministrators": "oidc-audience-mapper",
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				require.NotNil(t, got.Attributes)
				assert.Equal(t, "oidc-audience-mapper", (*got.Attributes)["allowedProtocolMapperTypesForClientAdministrators"])
			},
		},
		{
			name: "with password policies formatted as string",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					PasswordPolicies: []common.PasswordPolicy{
						{Type: "length", Value: "8"},
						{Type: "digits", Value: "1"},
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				require.NotNil(t, got.PasswordPolicy)
				assert.Equal(t, "length(8) and digits(1)", *got.PasswordPolicy)
			},
		},
		{
			name: "with token settings",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					TokenSettings: &common.TokenSettings{
						DefaultSignatureAlgorithm: "ES256",
						AccessTokenLifespan:       600,
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To("ES256"), got.DefaultSignatureAlgorithm)
				assert.Equal(t, ptr.To(int32(600)), got.AccessTokenLifespan)
			},
		},
		{
			name: "with admin events expiration stored in attributes",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					RealmEventConfig: &common.RealmEventConfig{
						AdminEventsEnabled:    ptr.To(true),
						AdminEventsExpiration: ptr.To(7200),
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				require.NotNil(t, got.Attributes)
				assert.Equal(t, "7200", (*got.Attributes)["adminEventsExpiration"])
			},
		},
		{
			name: "with login settings",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					Login: &keycloakApi.RealmLogin{
						UserRegistration: true,
						RememberMe:       true,
						EditUsername:     false,
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To(true), got.RegistrationAllowed)
				assert.Equal(t, ptr.To(true), got.RememberMe)
				assert.Equal(t, ptr.To(false), got.EditUsernameAllowed)
			},
		},
		{
			name: "with session settings",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					Sessions: &common.RealmSessions{
						SSOSessionSettings: &common.RealmSSOSessionSettings{
							IdleTimeout: 900,
							MaxLifespan: 18000,
						},
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To(int32(900)), got.SsoSessionIdleTimeout)
				assert.Equal(t, ptr.To(int32(18000)), got.SsoSessionMaxLifespan)
			},
		},
		{
			name: "with brute force detection",
			realm: &v1alpha1.ClusterKeycloakRealm{
				Spec: v1alpha1.ClusterKeycloakRealmSpec{
					BruteForceDetection: &common.BruteForceDetection{
						BruteForceProtected:  ptr.To(true),
						FailureFactor:        ptr.To(10),
						MaxTemporaryLockouts: ptr.To(2),
					},
				},
			},
			check: func(t *testing.T, got keycloakapi.RealmRepresentation) {
				t.Helper()
				assert.Equal(t, ptr.To(true), got.BruteForceProtected)
				assert.Equal(t, ptr.To(int32(10)), got.FailureFactor)
				assert.Equal(t, ptr.To(int32(2)), got.MaxTemporaryLockouts)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := BuildRealmRepresentationFromV1Alpha1(tt.realm)
			tt.check(t, got)
		})
	}
}

func TestMergeRealmRepresentation(t *testing.T) {
	t.Run("nil overlay pointer fields do not overwrite base", func(t *testing.T) {
		base := keycloakapi.RealmRepresentation{
			DisplayName:          ptr.To("Original"),
			OrganizationsEnabled: ptr.To(true),
		}
		overlay := keycloakapi.RealmRepresentation{
			DisplayName: nil,
		}

		MergeRealmRepresentation(&base, &overlay)

		assert.Equal(t, ptr.To("Original"), base.DisplayName)
		assert.Equal(t, ptr.To(true), base.OrganizationsEnabled)
	})

	t.Run("non-nil overlay pointer fields overwrite base", func(t *testing.T) {
		base := keycloakapi.RealmRepresentation{
			DisplayName: ptr.To("Original"),
			LoginTheme:  ptr.To("old-theme"),
		}
		overlay := keycloakapi.RealmRepresentation{
			DisplayName: ptr.To("Updated"),
			LoginTheme:  ptr.To("new-theme"),
		}

		MergeRealmRepresentation(&base, &overlay)

		assert.Equal(t, ptr.To("Updated"), base.DisplayName)
		assert.Equal(t, ptr.To("new-theme"), base.LoginTheme)
	})

	t.Run("BrowserSecurityHeaders keys merged preserving base-only keys", func(t *testing.T) {
		baseHeaders := map[string]string{
			"X-Frame-Options":        "SAMEORIGIN",
			"X-Content-Type-Options": "nosniff",
		}
		overlayHeaders := map[string]string{
			"X-Frame-Options":           "DENY",
			"Strict-Transport-Security": "max-age=31536000",
		}
		base := keycloakapi.RealmRepresentation{
			BrowserSecurityHeaders: &baseHeaders,
		}
		overlay := keycloakapi.RealmRepresentation{
			BrowserSecurityHeaders: &overlayHeaders,
		}

		MergeRealmRepresentation(&base, &overlay)

		require.NotNil(t, base.BrowserSecurityHeaders)
		// base-only key preserved
		assert.Equal(t, "nosniff", (*base.BrowserSecurityHeaders)["X-Content-Type-Options"])
		// shared key overwritten by overlay
		assert.Equal(t, "DENY", (*base.BrowserSecurityHeaders)["X-Frame-Options"])
		// overlay-only key added
		assert.Equal(t, "max-age=31536000", (*base.BrowserSecurityHeaders)["Strict-Transport-Security"])
	})

	t.Run("nil base BrowserSecurityHeaders initialised from overlay", func(t *testing.T) {
		overlayHeaders := map[string]string{"X-Frame-Options": "DENY"}
		base := keycloakapi.RealmRepresentation{}
		overlay := keycloakapi.RealmRepresentation{
			BrowserSecurityHeaders: &overlayHeaders,
		}

		MergeRealmRepresentation(&base, &overlay)

		require.NotNil(t, base.BrowserSecurityHeaders)
		assert.Equal(t, "DENY", (*base.BrowserSecurityHeaders)["X-Frame-Options"])
	})

	t.Run("Attributes keys merged preserving base-only keys", func(t *testing.T) {
		baseAttrs := map[string]string{
			"frontendUrl":           "https://existing.com",
			"adminEventsExpiration": "3600",
		}
		overlayAttrs := map[string]string{
			"frontendUrl": "https://new.com",
		}
		base := keycloakapi.RealmRepresentation{Attributes: &baseAttrs}
		overlay := keycloakapi.RealmRepresentation{Attributes: &overlayAttrs}

		MergeRealmRepresentation(&base, &overlay)

		require.NotNil(t, base.Attributes)
		assert.Equal(t, "https://new.com", (*base.Attributes)["frontendUrl"])
		assert.Equal(t, "3600", (*base.Attributes)["adminEventsExpiration"])
	})

	t.Run("PasswordPolicy string replaced not merged", func(t *testing.T) {
		base := keycloakapi.RealmRepresentation{
			PasswordPolicy: ptr.To("length(6)"),
		}
		overlay := keycloakapi.RealmRepresentation{
			PasswordPolicy: ptr.To("length(8) and upperCase(1)"),
		}

		MergeRealmRepresentation(&base, &overlay)

		assert.Equal(t, ptr.To("length(8) and upperCase(1)"), base.PasswordPolicy)
	})

	t.Run("token settings merged correctly", func(t *testing.T) {
		base := keycloakapi.RealmRepresentation{
			AccessTokenLifespan: ptr.To(int32(300)),
			RevokeRefreshToken:  ptr.To(false),
		}
		overlay := keycloakapi.RealmRepresentation{
			AccessTokenLifespan: ptr.To(int32(600)),
			RevokeRefreshToken:  ptr.To(true),
		}

		MergeRealmRepresentation(&base, &overlay)

		assert.Equal(t, ptr.To(int32(600)), base.AccessTokenLifespan)
		assert.Equal(t, ptr.To(true), base.RevokeRefreshToken)
	})

	t.Run("brute force settings merged correctly", func(t *testing.T) {
		base := keycloakapi.RealmRepresentation{
			BruteForceProtected:   ptr.To(true),
			BruteForceStrategy:    ptr.To(keycloakapi.BruteForceStrategyMultiple),
			FailureFactor:         ptr.To(int32(30)),
			MaxFailureWaitSeconds: ptr.To(int32(900)),
			MaxTemporaryLockouts:  ptr.To(int32(1)),
		}
		overlay := keycloakapi.RealmRepresentation{
			// Only FailureFactor is explicitly overridden; every other field is left nil.
			FailureFactor: ptr.To(int32(5)),
		}

		MergeRealmRepresentation(&base, &overlay)

		// overlay-set field overwrites base
		assert.Equal(t, ptr.To(int32(5)), base.FailureFactor)
		// overlay-nil fields preserve the existing base value instead of being reset to zero/false
		assert.Equal(t, ptr.To(true), base.BruteForceProtected)
		assert.Equal(t, ptr.To(keycloakapi.BruteForceStrategyMultiple), base.BruteForceStrategy)
		assert.Equal(t, ptr.To(int32(900)), base.MaxFailureWaitSeconds)
		assert.Equal(t, ptr.To(int32(1)), base.MaxTemporaryLockouts)
	})

	t.Run("supportedLocales with duplicates equal to base as a set keep base", func(t *testing.T) {
		orig := &[]string{"en"}
		base := keycloakapi.RealmRepresentation{SupportedLocales: orig}
		overlayLocales := []string{"en", "en"}
		overlay := keycloakapi.RealmRepresentation{SupportedLocales: &overlayLocales}

		MergeRealmRepresentation(&base, &overlay)

		assert.Same(t, orig, base.SupportedLocales)
		assert.Equal(t, []string{"en", "en"}, overlayLocales)
	})
}

func TestEqualStringSets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		a    []string
		b    []string
		want bool
	}{
		{name: "duplicates on both sides collapse", a: []string{"a", "a", "b"}, b: []string{"a", "b", "b"}, want: true},
		{name: "duplicates do not mask a missing element", a: []string{"a", "a"}, b: []string{"a", "b"}, want: false},
		{name: "nil equals empty", a: nil, b: []string{}, want: true},
		{name: "duplicates on the first argument only", a: []string{"en", "en"}, b: []string{"en"}, want: true},
		{name: "duplicates on the second argument only", a: []string{"en"}, b: []string{"en", "en"}, want: true},
		{name: "order is ignored", a: []string{"b", "a"}, b: []string{"a", "b"}, want: true},
		{name: "different sets are not equal", a: []string{"a"}, b: []string{"b"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, EqualStringSets(tt.a, tt.b))
		})
	}
}

func TestApplyRealmEventConfig(t *testing.T) {
	t.Parallel()

	baseConfig := &keycloakapi.RealmEventsConfigRepresentation{
		AdminEventsDetailsEnabled: ptr.To(true),
		AdminEventsEnabled:        ptr.To(true),
		EventsEnabled:             ptr.To(true),
	}

	tests := []struct {
		name      string
		cfg       *common.RealmEventConfig
		setupMock func(*v2mocks.MockEventsClient)
		wantErr   require.ErrorAssertionFunc
	}{
		{
			name:      "nil config — no-op",
			cfg:       nil,
			setupMock: func(_ *v2mocks.MockEventsClient) {},
			wantErr:   require.NoError,
		},
		{
			name: "full config — all booleans propagated",
			cfg: &common.RealmEventConfig{
				AdminEventsDetailsEnabled: ptr.To(true),
				AdminEventsEnabled:        ptr.To(true),
				EventsEnabled:             ptr.To(true),
				EventsExpiration:          ptr.To(3600),
				EnabledEventTypes:         []string{"LOGIN", "LOGOUT"},
				EventsListeners:           []string{"jboss-logging"},
			},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{}, nil, nil)
				m.EXPECT().SetEventsConfig(mock.Anything, "test-realm",
					mock.MatchedBy(func(rep keycloakapi.RealmEventsConfigRepresentation) bool {
						return rep.AdminEventsDetailsEnabled != nil && *rep.AdminEventsDetailsEnabled &&
							rep.AdminEventsEnabled != nil && *rep.AdminEventsEnabled &&
							rep.EventsEnabled != nil && *rep.EventsEnabled &&
							rep.EventsExpiration != nil && *rep.EventsExpiration == 3600 &&
							rep.EnabledEventTypes != nil && len(*rep.EnabledEventTypes) == 2 &&
							rep.EventsListeners != nil && len(*rep.EventsListeners) == 1
					})).Return(nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			// Keycloak stores enabledEventTypes as a set and returns it in arbitrary order:
			// SetEventsConfig is intentionally not stubbed here.
			name: "in sync — enabledEventTypes differ only in order, no write",
			cfg: &common.RealmEventConfig{
				EnabledEventTypes: []string{"LOGIN", "LOGOUT"},
			},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{
						EnabledEventTypes: &[]string{"LOGOUT", "LOGIN"},
					}, nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			// eventsListeners is a set too; SetEventsConfig is intentionally not stubbed here.
			name: "in sync — eventsListeners differ only in order, no write",
			cfg: &common.RealmEventConfig{
				EventsListeners: []string{"jboss-logging", "email"},
			},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{
						EventsListeners: &[]string{"email", "jboss-logging"},
					}, nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			// SetEventsConfig is intentionally not stubbed here.
			name: "in sync — enabledEventTypes differ only by duplicates, no write",
			cfg: &common.RealmEventConfig{
				EnabledEventTypes: []string{"LOGIN", "LOGIN", "LOGOUT"},
			},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{
						EnabledEventTypes: &[]string{"LOGOUT", "LOGIN"},
					}, nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			// SetEventsConfig is intentionally not stubbed here.
			name: "in sync — eventsListeners differ only by duplicates, no write",
			cfg: &common.RealmEventConfig{
				EventsListeners: []string{"jboss-logging", "jboss-logging"},
			},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{
						EventsListeners: &[]string{"jboss-logging"},
					}, nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			name: "drift — enabledEventTypes sets differ, write applied",
			cfg: &common.RealmEventConfig{
				EnabledEventTypes: []string{"LOGIN", "LOGOUT"},
			},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{
						EnabledEventTypes: &[]string{"LOGIN"},
					}, nil, nil)
				m.EXPECT().SetEventsConfig(mock.Anything, "test-realm",
					mock.MatchedBy(func(rep keycloakapi.RealmEventsConfigRepresentation) bool {
						return rep.EnabledEventTypes != nil &&
							slices.Equal(*rep.EnabledEventTypes, []string{"LOGIN", "LOGOUT"})
					})).Return(nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			name: "explicit false propagated for all boolean fields",
			cfg: &common.RealmEventConfig{
				AdminEventsDetailsEnabled: ptr.To(false),
				AdminEventsEnabled:        ptr.To(false),
				EventsEnabled:             ptr.To(false),
			},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{
						AdminEventsDetailsEnabled: ptr.To(true),
						AdminEventsEnabled:        ptr.To(true),
						EventsEnabled:             ptr.To(true),
					}, nil, nil)
				m.EXPECT().SetEventsConfig(mock.Anything, "test-realm",
					mock.MatchedBy(func(rep keycloakapi.RealmEventsConfigRepresentation) bool {
						return rep.AdminEventsDetailsEnabled != nil && !*rep.AdminEventsDetailsEnabled &&
							rep.AdminEventsEnabled != nil && !*rep.AdminEventsEnabled &&
							rep.EventsEnabled != nil && !*rep.EventsEnabled
					})).Return(nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			name: "nil booleans preserve current Keycloak values",
			cfg: &common.RealmEventConfig{
				EventsExpiration: ptr.To(3600),
				// all three boolean fields omitted (nil)
			},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(baseConfig, nil, nil)
				m.EXPECT().SetEventsConfig(mock.Anything, "test-realm",
					mock.MatchedBy(func(rep keycloakapi.RealmEventsConfigRepresentation) bool {
						// booleans must stay as returned by GetEventsConfig (all true)
						return rep.AdminEventsDetailsEnabled != nil && *rep.AdminEventsDetailsEnabled &&
							rep.AdminEventsEnabled != nil && *rep.AdminEventsEnabled &&
							rep.EventsEnabled != nil && *rep.EventsEnabled &&
							// expiration overwritten
							rep.EventsExpiration != nil && *rep.EventsExpiration == 3600
					})).Return(nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			name: "nil expiration preserves current Keycloak value",
			cfg: &common.RealmEventConfig{
				EventsEnabled: ptr.To(true),
				// EventsExpiration omitted (nil)
			},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{
						EventsExpiration: ptr.To(int64(9000)),
					}, nil, nil)
				m.EXPECT().SetEventsConfig(mock.Anything, "test-realm",
					mock.MatchedBy(func(rep keycloakapi.RealmEventsConfigRepresentation) bool {
						// expiration must stay as returned by GetEventsConfig
						return rep.EventsExpiration != nil && *rep.EventsExpiration == 9000
					})).Return(nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			name: "config without optional slices — slices not overwritten",
			cfg: &common.RealmEventConfig{
				EventsEnabled:    ptr.To(true),
				EventsExpiration: ptr.To(600),
			},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{}, nil, nil)
				m.EXPECT().SetEventsConfig(mock.Anything, "test-realm",
					mock.MatchedBy(func(rep keycloakapi.RealmEventsConfigRepresentation) bool {
						return rep.EnabledEventTypes == nil && rep.EventsListeners == nil
					})).Return(nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			name: "in sync — cfg already matches current, no write",
			cfg: &common.RealmEventConfig{
				AdminEventsDetailsEnabled: ptr.To(true),
				AdminEventsEnabled:        ptr.To(true),
				EventsEnabled:             ptr.To(true),
			},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{
						AdminEventsDetailsEnabled: ptr.To(true),
						AdminEventsEnabled:        ptr.To(true),
						EventsEnabled:             ptr.To(true),
					}, nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			name: "GetEventsConfig fails — error returned",
			cfg:  &common.RealmEventConfig{EventsEnabled: ptr.To(true)},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(nil, nil, assert.AnError)
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unable to get current realm event config")
			},
		},
		{
			name: "SetEventsConfig fails — error returned",
			cfg:  &common.RealmEventConfig{EventsEnabled: ptr.To(true)},
			setupMock: func(m *v2mocks.MockEventsClient) {
				m.EXPECT().GetEventsConfig(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmEventsConfigRepresentation{}, nil, nil)
				m.EXPECT().SetEventsConfig(mock.Anything, "test-realm", mock.Anything).
					Return(nil, assert.AnError)
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unable to set realm event config")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := v2mocks.NewMockEventsClient(t)
			tt.setupMock(m)

			err := ApplyRealmEventConfig(context.Background(), "test-realm", tt.cfg, m)
			tt.wantErr(t, err)
		})
	}
}

func TestApplyRealmSettings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		overlay   keycloakapi.RealmRepresentation
		setupMock func(*v2mocks.MockRealmClient)
		wantErr   require.ErrorAssertionFunc
	}{
		{
			name:    "successful — GetRealm, merge, UpdateRealm",
			overlay: keycloakapi.RealmRepresentation{DisplayName: ptr.To("My Realm")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "test-realm", mock.MatchedBy(func(rep keycloakapi.RealmRepresentation) bool {
					return rep.DisplayName != nil && *rep.DisplayName == "My Realm"
				})).Return(nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			// Overlay fields are unset (nil), so the merge leaves current untouched; current
			// already carries these values, so the before/after JSON snapshots are equal and
			// the write is skipped. UpdateRealm is intentionally not stubbed: a merge
			// regression that clobbers these fields triggers an unexpected mock call and
			// fails the test.
			name: "in sync — unset overlay fields already match externally-set Keycloak values, no write",
			overlay: BuildRealmRepresentationFromV1(&keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{RealmName: "test-realm"},
			}),
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{
						DisplayName:          ptr.To("Externally Set"),
						DisplayNameHtml:      ptr.To("<b>Externally Set</b>"),
						OrganizationsEnabled: ptr.To(true),
					}, nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			// Attributes set outside the CR (here by Keycloak itself) must survive; only the listed key is written.
			name: "drift — realm attribute missing, written and foreign attributes kept",
			overlay: BuildRealmRepresentationFromV1(&keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName:  "test-realm",
					Attributes: map[string]string{"allowedProtocolMapperTypesForClientAdministrators": "oidc-audience-mapper"},
				},
			}),
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{
						Attributes: &map[string]string{"cibaInterval": "5"},
					}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "test-realm", mock.MatchedBy(func(rep keycloakapi.RealmRepresentation) bool {
					return rep.Attributes != nil &&
						(*rep.Attributes)["cibaInterval"] == "5" &&
						(*rep.Attributes)["allowedProtocolMapperTypesForClientAdministrators"] == "oidc-audience-mapper"
				})).Return(nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			// UpdateRealm is not stubbed: an attribute that already has the wanted value must not cause a write.
			name: "in sync — realm attribute already set, no write",
			overlay: BuildRealmRepresentationFromV1(&keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName:  "test-realm",
					Attributes: map[string]string{"allowedProtocolMapperTypesForClientAdministrators": "oidc-audience-mapper"},
				},
			}),
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{
						Attributes: &map[string]string{
							"allowedProtocolMapperTypesForClientAdministrators": "oidc-audience-mapper",
							"cibaInterval": "5",
						},
					}, nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			// Keycloak stores supportedLocales as a set and returns it in arbitrary order:
			// an order-only difference must not trigger a write.
			name: "in sync — supportedLocales differ only in order, no write",
			overlay: keycloakapi.RealmRepresentation{
				InternationalizationEnabled: ptr.To(true),
				SupportedLocales:            &[]string{"en", "de"},
			},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{
						InternationalizationEnabled: ptr.To(true),
						SupportedLocales:            &[]string{"de", "en"},
					}, nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			name: "drift — supportedLocales sets differ, write applied",
			overlay: keycloakapi.RealmRepresentation{
				SupportedLocales: &[]string{"en", "fr"},
			},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{
						SupportedLocales: &[]string{"de", "en"},
					}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "test-realm", mock.MatchedBy(func(rep keycloakapi.RealmRepresentation) bool {
					return rep.SupportedLocales != nil && slices.Equal(*rep.SupportedLocales, []string{"en", "fr"})
				})).Return(nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			// UpdateRealm is intentionally not stubbed here.
			name: "in sync — supportedLocales differ only by duplicates, no write",
			overlay: keycloakapi.RealmRepresentation{
				SupportedLocales: &[]string{"en", "en", "de"},
			},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{
						SupportedLocales: &[]string{"de", "en"},
					}, nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			name: "drift — supportedLocales with duplicates differ as sets, write applied",
			overlay: keycloakapi.RealmRepresentation{
				SupportedLocales: &[]string{"en", "en"},
			},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{
						SupportedLocales: &[]string{"de", "en"},
					}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "test-realm", mock.MatchedBy(func(rep keycloakapi.RealmRepresentation) bool {
					return rep.SupportedLocales != nil && slices.Equal(*rep.SupportedLocales, []string{"en", "en"})
				})).Return(nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			name:    "drift — overlay differs from current, write applied",
			overlay: keycloakapi.RealmRepresentation{DisplayName: ptr.To("New Name")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{DisplayName: ptr.To("Old Name")}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "test-realm", mock.MatchedBy(func(rep keycloakapi.RealmRepresentation) bool {
					return rep.DisplayName != nil && *rep.DisplayName == "New Name"
				})).Return(nil, nil)
			},
			wantErr: require.NoError,
		},
		{
			name:    "GetRealm fails — error returned",
			overlay: keycloakapi.RealmRepresentation{},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(nil, nil, assert.AnError)
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unable to get realm")
			},
		},
		{
			name:    "UpdateRealm fails — error returned",
			overlay: keycloakapi.RealmRepresentation{DisplayName: ptr.To("New Name")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").
					Return(&keycloakapi.RealmRepresentation{}, nil, nil)
				m.EXPECT().UpdateRealm(mock.Anything, "test-realm", mock.Anything).
					Return(nil, assert.AnError)
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "unable to update realm settings")
			},
		},
		{
			name:    "GetRealm returns no realm body — error, no write",
			overlay: keycloakapi.RealmRepresentation{DisplayName: ptr.To("My Realm")},
			setupMock: func(m *v2mocks.MockRealmClient) {
				m.EXPECT().GetRealm(mock.Anything, "test-realm").Return(nil, nil, nil)
			},
			wantErr: func(t require.TestingT, err error, _ ...any) {
				require.ErrorIs(t, err, keycloakapi.ErrNilRealmRepresentation)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := v2mocks.NewMockRealmClient(t)
			tt.setupMock(m)

			err := ApplyRealmSettings(context.Background(), "test-realm", tt.overlay, m)
			tt.wantErr(t, err)
		})
	}
}
