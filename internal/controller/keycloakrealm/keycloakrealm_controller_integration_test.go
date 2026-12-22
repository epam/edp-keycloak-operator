package keycloakrealm

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/testutils"
)

// Realm names are unique per test process: all suites share one Keycloak.
var (
	realmFullConfig = testutils.RealmName("test-realm-with-full-config")
	realmLogin      = testutils.RealmName("test-realm-login")
	realmSSOSession = testutils.RealmName("test-realm-sso-session")
	realmBruteForce = testutils.RealmName("test-realm-brute-force")

	realmFlowBindings = testutils.RealmName("test-realm-flow-bindings")
	realmFlowHoldUp   = testutils.RealmName("test-realm-flow-hold-up")
)

var _ = Describe("KeycloakRealm controller", Ordered, func() {
	const (
		keycloakRealmCR = "test-keycloak-realm-cr"
	)
	It("Should create KeycloakRealm", func() {
		By("Creating secret for email configuration")
		emailSecret := &corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "email-config",
				Namespace: ns,
			},
			StringData: map[string]string{
				"password": "test",
			},
		}
		Expect(k8sClient.Create(ctx, emailSecret)).Should(Succeed())

		By("Creating KeycloakRealm")
		keycloakRealm := &keycloakApi.KeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{
				Name:      keycloakRealmCR,
				Namespace: ns,
			},
			Spec: keycloakApi.KeycloakRealmSpec{
				RealmName: realmFullConfig,
				KeycloakRef: common.KeycloakRef{
					Name: keycloakCR,
					Kind: keycloakApi.KeycloakKind,
				},
				BrowserFlow: ptr.To("browser"),
				RealmEventConfig: &common.RealmEventConfig{
					AdminEventsDetailsEnabled: ptr.To(false),
					AdminEventsEnabled:        ptr.To(true),
					EnabledEventTypes:         []string{"UPDATE_CONSENT_ERROR", "CLIENT_LOGIN"},
					EventsEnabled:             ptr.To(true),
					EventsExpiration:          ptr.To(15000),
					EventsListeners:           []string{"jboss-logging", "email"},
					AdminEventsExpiration:     ptr.To(100),
				},
				PasswordPolicies: []common.PasswordPolicy{
					{
						Type:  "forceExpiredPasswordChange",
						Value: "365",
					},
				},
				FrontendURL: "https://test.com",
				Users: []keycloakApi.User{ //nolint:staticcheck // covers the deprecated users field
					{
						Username: "keycloakrealm-user@mail.com",
					},
				},
				TokenSettings: &common.TokenSettings{
					DefaultSignatureAlgorithm:           "RS256",
					RevokeRefreshToken:                  true,
					RefreshTokenMaxReuse:                230,
					AccessTokenLifespan:                 231,
					AccessTokenLifespanForImplicitFlow:  232,
					AccessCodeLifespan:                  233,
					ActionTokenGeneratedByUserLifespan:  234,
					ActionTokenGeneratedByAdminLifespan: 235,
				},
				DisplayName:     ptr.To("Test Realm"),
				DisplayHTMLName: ptr.To("<b>Test Realm</b>"),
				UserProfileConfig: &common.UserProfileConfig{
					Attributes: []common.UserProfileAttribute{
						{
							DisplayName: "Attribute 1",
							Group:       "test-group",
							Name:        "attr1",
							Multivalued: true,
							Permissions: &common.UserProfileAttributePermissions{
								Edit: []string{"admin"},
								View: []string{"admin"},
							},
							Required: &common.UserProfileAttributeRequired{
								Roles:  []string{"admin", "user"},
								Scopes: []string{"email"},
							},
							Selector: &common.UserProfileAttributeSelector{
								Scopes: []string{"roles"},
							},
							Annotations: map[string]string{
								"inputType": "text",
							},
							Validations: map[string]map[string]common.UserProfileAttributeValidation{
								"email": {
									"max-local-length": {
										IntVal: 64,
									},
								},
								"local-date": {},
								"multivalued": {
									"min": {
										StringVal: "1",
									},
									"max": {
										StringVal: "10",
									},
								},
								"options": {
									"options": {
										SliceVal: []string{"option1", "option2"},
									},
								},
							},
						},
						{
							Name:        "attr2",
							DisplayName: "Attribute 2",
							Permissions: &common.UserProfileAttributePermissions{
								Edit: []string{"admin"},
								View: []string{"admin"},
							},
							Validations: map[string]map[string]common.UserProfileAttributeValidation{
								"options": {
									"options": {
										SliceVal: []string{"option1", "option2"},
									},
								},
							},
						},
					},
					Groups: []common.UserProfileGroup{
						{
							Annotations:        map[string]string{"group": "test"},
							DisplayDescription: "Group description",
							DisplayHeader:      "Group header",
							Name:               "test-group",
						},
					},
				},
				Smtp: &common.SMTP{
					Template: common.EmailTemplate{
						From:               "from@mailcom",
						FromDisplayName:    "from test",
						ReplyTo:            "to@mail.com",
						ReplyToDisplayName: "to test",
						EnvelopeFrom:       "envelope@mail.com",
					},
					Connection: common.EmailConnection{
						Host:           "smtp-host",
						Port:           ptr.To(25),
						EnableSSL:      true,
						EnableStartTLS: true,
						Authentication: &common.EmailAuthentication{
							Username: common.SourceRefOrVal{
								Value: "username",
							},
							Password: common.SourceRef{
								SecretKeyRef: &common.SecretKeySelector{
									LocalObjectReference: corev1.LocalObjectReference{
										Name: "email-config",
									},
									Key: "password",
								},
							},
						},
					},
				},
				Localization: &keycloakApi.RealmLocalization{
					InternationalizationEnabled: ptr.To(true),
					SupportedLocales:            []string{"en", "nl"},
					DefaultLocale:               ptr.To("nl"),
					LocalizationTexts: map[string]map[string]string{
						"en": {"test.key": "this is a test"},
						"nl": {"test.key": "dit is een test"},
					},
				},
			},
		}
		Expect(k8sClient.Create(ctx, keycloakRealm)).Should(Succeed())
		Eventually(func() bool {
			createdKeycloakRealm := &keycloakApi.KeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: keycloakRealmCR, Namespace: ns}, createdKeycloakRealm)
			Expect(err).ShouldNot(HaveOccurred())

			if !createdKeycloakRealm.Status.Available {
				GinkgoWriter.Println("KeycloakRealm status error: ", createdKeycloakRealm.Status.Value)
			}

			return createdKeycloakRealm.Status.Available
		}, time.Minute, time.Second*5).Should(BeTrue())

		By("Verifying the Keycloak realm ID is recorded in status")
		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmFullConfig)
			g.Expect(err).ShouldNot(HaveOccurred())

			cr := &keycloakApi.KeycloakRealm{}
			g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: keycloakRealmCR, Namespace: ns}, cr)).Should(Succeed())
			g.Expect(cr.Status.ID).ShouldNot(BeEmpty())
			g.Expect(cr.Status.ID).Should(Equal(ptr.Deref(realm.Id, "")))
		}, time.Second*30, time.Second).Should(Succeed())

		By("Recreating a realm deleted out of band and refreshing the ID in status")
		previous := &keycloakApi.KeycloakRealm{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: keycloakRealmCR, Namespace: ns}, previous)).Should(Succeed())
		previousID := previous.Status.ID

		_, err := keycloakApiClient.Realms.DeleteRealm(ctx, realmFullConfig)
		Expect(err).ShouldNot(HaveOccurred())

		// A metadata change triggers the reconcile. Merge patch: a reconcile may be writing
		// status concurrently, and an optimistic-lock Update would 409.
		patched := previous.DeepCopy()
		if patched.Annotations == nil {
			patched.Annotations = map[string]string{}
		}
		patched.Annotations["test/recreate"] = "1"
		Expect(k8sClient.Patch(ctx, patched, client.MergeFrom(previous))).Should(Succeed())

		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmFullConfig)
			g.Expect(err).ShouldNot(HaveOccurred())

			cr := &keycloakApi.KeycloakRealm{}
			g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: keycloakRealmCR, Namespace: ns}, cr)).Should(Succeed())
			g.Expect(cr.Status.Available).Should(BeTrue())
			g.Expect(cr.Status.ID).ShouldNot(BeEmpty())
			g.Expect(cr.Status.ID).ShouldNot(Equal(previousID))
			g.Expect(cr.Status.ID).Should(Equal(ptr.Deref(realm.Id, "")))
		}, time.Minute, time.Second).Should(Succeed())

		By("Verifying the realm was created in Keycloak")
		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmFullConfig)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(realm).ShouldNot(BeNil())

			// Verify basic fields
			g.Expect(realm.DisplayName).Should(Equal(ptr.To("Test Realm")))
			g.Expect(realm.DisplayNameHtml).Should(Equal(ptr.To("<b>Test Realm</b>")))
			g.Expect(realm.BrowserFlow).Should(Equal(ptr.To("browser")))

			// Verify token settings
			g.Expect(realm.DefaultSignatureAlgorithm).Should(Equal(ptr.To("RS256")))
			g.Expect(realm.RevokeRefreshToken).Should(Equal(ptr.To(true)))
			g.Expect(realm.RefreshTokenMaxReuse).Should(Equal(ptr.To(int32(230))))
			g.Expect(realm.AccessTokenLifespan).Should(Equal(ptr.To(int32(231))))
			g.Expect(realm.AccessTokenLifespanForImplicitFlow).Should(Equal(ptr.To(int32(232))))
			g.Expect(realm.AccessCodeLifespan).Should(Equal(ptr.To(int32(233))))
			g.Expect(realm.ActionTokenGeneratedByUserLifespan).Should(Equal(ptr.To(int32(234))))
			g.Expect(realm.ActionTokenGeneratedByAdminLifespan).Should(Equal(ptr.To(int32(235))))

			// Verify event config
			g.Expect(realm.AdminEventsDetailsEnabled).Should(Equal(ptr.To(false)))
			g.Expect(realm.AdminEventsEnabled).Should(Equal(ptr.To(true)))
			g.Expect(realm.EventsEnabled).Should(Equal(ptr.To(true)))
			g.Expect(realm.EventsExpiration).Should(Equal(ptr.To(int64(15000))))
			g.Expect(*realm.EventsListeners).Should(ContainElements("jboss-logging", "email"))
			g.Expect(*realm.EnabledEventTypes).Should(ContainElements("UPDATE_CONSENT_ERROR", "CLIENT_LOGIN"))

			// Verify adminEventsExpiration stored as realm attribute
			g.Expect(realm.Attributes).ShouldNot(BeNil())
			g.Expect((*realm.Attributes)["adminEventsExpiration"]).Should(Equal("100"))

			// Verify frontendUrl stored as realm attribute
			g.Expect((*realm.Attributes)["frontendUrl"]).Should(Equal("https://test.com"))

			// Verify password policies
			g.Expect(realm.PasswordPolicy).ShouldNot(BeNil())
			g.Expect(*realm.PasswordPolicy).Should(ContainSubstring("forceExpiredPasswordChange(365)"))

			// Verify SMTP settings
			g.Expect(realm.SmtpServer).ShouldNot(BeNil())
			g.Expect((*realm.SmtpServer)["from"]).Should(Equal("from@mailcom"))
			g.Expect((*realm.SmtpServer)["fromDisplayName"]).Should(Equal("from test"))
			g.Expect((*realm.SmtpServer)["replyTo"]).Should(Equal("to@mail.com"))
			g.Expect((*realm.SmtpServer)["replyToDisplayName"]).Should(Equal("to test"))
			g.Expect((*realm.SmtpServer)["envelopeFrom"]).Should(Equal("envelope@mail.com"))
			g.Expect((*realm.SmtpServer)["host"]).Should(Equal("smtp-host"))
			g.Expect((*realm.SmtpServer)["port"]).Should(Equal("25"))
			g.Expect((*realm.SmtpServer)["ssl"]).Should(Equal("true"))
			g.Expect((*realm.SmtpServer)["starttls"]).Should(Equal("true"))
			g.Expect((*realm.SmtpServer)["auth"]).Should(Equal("true"))
			g.Expect((*realm.SmtpServer)["user"]).Should(Equal("username"))

			// Localization (realm representation)
			g.Expect(realm.InternationalizationEnabled).Should(Equal(ptr.To(true)))
			g.Expect(realm.SupportedLocales).ShouldNot(BeNil())
			g.Expect(*realm.SupportedLocales).Should(ConsistOf("en", "nl"))
			g.Expect(realm.DefaultLocale).Should(Equal(ptr.To("nl")))

			// localizationTexts must be verified via /localization/{locale}, not from realm representation
			enTexts, _, err := keycloakApiClient.Realms.GetRealmLocalization(ctx, realmFullConfig, "en")
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(enTexts["test.key"]).Should(Equal("this is a test"))
			nlTexts, _, err := keycloakApiClient.Realms.GetRealmLocalization(ctx, realmFullConfig, "nl")
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(nlTexts["test.key"]).Should(Equal("dit is een test"))
		}, time.Second*10, time.Second).Should(Succeed())

		By("Verifying the user profile was configured in Keycloak")
		Eventually(func(g Gomega) {
			userProfile, _, err := keycloakApiClient.Users.GetUsersProfile(ctx, realmFullConfig)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(userProfile).ShouldNot(BeNil())

			// Verify attributes
			g.Expect(userProfile.Attributes).ShouldNot(BeNil())
			attrNames := make([]string, 0, len(*userProfile.Attributes))
			for _, a := range *userProfile.Attributes {
				attrNames = append(attrNames, *a.Name)
			}
			g.Expect(attrNames).Should(ContainElements("attr1", "attr2"))

			// Verify groups
			g.Expect(userProfile.Groups).ShouldNot(BeNil())
			groupNames := make([]string, 0, len(*userProfile.Groups))
			for _, gr := range *userProfile.Groups {
				groupNames = append(groupNames, *gr.Name)
			}
			g.Expect(groupNames).Should(ContainElement("test-group"))
		}, time.Second*10, time.Second).Should(Succeed())

		By("Verifying the user was created in Keycloak")
		Eventually(func(g Gomega) {
			user, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, realmFullConfig, "keycloakrealm-user@mail.com")
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(user).ShouldNot(BeNil())
		}, time.Second*10, time.Second).Should(Succeed())
	})
	It("Should update KeycloakRealm", func() {
		By("Getting KeycloakRealm")
		keycloakRealm := &keycloakApi.KeycloakRealm{}
		err := k8sClient.Get(ctx, types.NamespacedName{Name: keycloakRealmCR, Namespace: ns}, keycloakRealm)
		Expect(err).ShouldNot(HaveOccurred())

		By("Updating KeycloakRealm")
		keycloakRealm.Spec.FrontendURL = "https://test-updated.com"
		Expect(keycloakRealm.Spec.Localization).ShouldNot(BeNil())
		keycloakRealm.Spec.Localization.DefaultLocale = ptr.To("en")
		keycloakRealm.Spec.Localization.LocalizationTexts["en"]["new.key"] = "new value"
		Expect(k8sClient.Update(ctx, keycloakRealm)).Should(Succeed())

		Eventually(func() bool {
			updatedKeycloakRealm := &keycloakApi.KeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: keycloakRealmCR, Namespace: ns}, updatedKeycloakRealm)
			Expect(err).ShouldNot(HaveOccurred())

			return updatedKeycloakRealm.Status.Available && updatedKeycloakRealm.Spec.FrontendURL == "https://test-updated.com"
		}, timeout, interval).Should(BeTrue())

		By("Verifying the realm was updated in Keycloak")
		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmFullConfig)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(realm).ShouldNot(BeNil())
			g.Expect(realm.Attributes).ShouldNot(BeNil())
			g.Expect((*realm.Attributes)["frontendUrl"]).Should(Equal("https://test-updated.com"))
			g.Expect(realm.DefaultLocale).Should(Equal(ptr.To("en")))

			enTexts, _, err := keycloakApiClient.Realms.GetRealmLocalization(ctx, realmFullConfig, "en")
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(enTexts["new.key"]).Should(Equal("new value"))
			g.Expect(enTexts["test.key"]).Should(Equal("this is a test"))
		}, time.Second*10, time.Second).Should(Succeed())
	})
	It("Should delete KeycloakRealm", func() {
		By("Getting KeycloakRealm")
		keycloakRealm := &keycloakApi.KeycloakRealm{}
		err := k8sClient.Get(ctx, types.NamespacedName{Name: keycloakRealmCR, Namespace: ns}, keycloakRealm)
		Expect(err).ShouldNot(HaveOccurred())

		By("Deleting KeycloakRealm")
		Expect(k8sClient.Delete(ctx, keycloakRealm)).Should(Succeed())
		Eventually(func() bool {
			deletedRealm := &keycloakApi.KeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: keycloakRealmCR, Namespace: ns}, deletedRealm)

			return k8sErrors.IsNotFound(err)
		}, timeout, interval).Should(BeTrue(), "KeycloakRealm should be deleted")
	})
	It("Should create KeycloakRealm with Login settings", func() {
		By("Creating KeycloakRealm with Login settings")
		keycloakRealmWithLogin := &keycloakApi.KeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-keycloak-realm-login",
				Namespace: ns,
			},
			Spec: keycloakApi.KeycloakRealmSpec{
				RealmName: realmLogin,
				KeycloakRef: common.KeycloakRef{
					Name: keycloakCR,
					Kind: keycloakApi.KeycloakKind,
				},
				Login: &keycloakApi.RealmLogin{
					UserRegistration: true,
					ForgotPassword:   true,
					RememberMe:       true,
					EmailAsUsername:  true,
					LoginWithEmail:   true,
					DuplicateEmails:  false,
					VerifyEmail:      true,
					EditUsername:     true,
				},
			},
		}
		Expect(k8sClient.Create(ctx, keycloakRealmWithLogin)).Should(Succeed())

		By("Waiting for KeycloakRealm to be available")
		Eventually(func() bool {
			createdKeycloakRealm := &keycloakApi.KeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: "test-keycloak-realm-login", Namespace: ns}, createdKeycloakRealm)
			Expect(err).ShouldNot(HaveOccurred())

			if !createdKeycloakRealm.Status.Available {
				GinkgoWriter.Println("KeycloakRealm status error: ", createdKeycloakRealm.Status.Value)
			}

			return createdKeycloakRealm.Status.Available
		}, time.Minute, time.Second*5).Should(BeTrue())

		By("Verifying the realm login settings in Keycloak")
		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmLogin)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(realm).ShouldNot(BeNil())

			// Verify login settings
			g.Expect(realm.RegistrationAllowed).Should(Equal(ptr.To(true)))
			g.Expect(realm.ResetPasswordAllowed).Should(Equal(ptr.To(true)))
			g.Expect(realm.RememberMe).Should(Equal(ptr.To(true)))
			g.Expect(realm.RegistrationEmailAsUsername).Should(Equal(ptr.To(true)))
			g.Expect(realm.LoginWithEmailAllowed).Should(Equal(ptr.To(true)))
			g.Expect(realm.DuplicateEmailsAllowed).Should(Equal(ptr.To(false)))
			g.Expect(realm.VerifyEmail).Should(Equal(ptr.To(true)))
			g.Expect(realm.EditUsernameAllowed).Should(Equal(ptr.To(true)))
		}, time.Second*10, time.Second).Should(Succeed())

		By("Deleting KeycloakRealm with Login settings")
		Expect(k8sClient.Delete(ctx, keycloakRealmWithLogin)).Should(Succeed())
		Eventually(func() bool {
			deletedRealm := &keycloakApi.KeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: "test-keycloak-realm-login", Namespace: ns}, deletedRealm)

			return k8sErrors.IsNotFound(err)
		}, timeout, interval).Should(BeTrue(), "KeycloakRealm with Login should be deleted")
	})
	It("Should create KeycloakRealm with SSO Session settings", func() {
		By("Creating KeycloakRealm with SSO Session settings")
		keycloakRealmWithSSO := &keycloakApi.KeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-keycloak-realm-sso-session",
				Namespace: ns,
			},
			Spec: keycloakApi.KeycloakRealmSpec{
				RealmName: realmSSOSession,
				KeycloakRef: common.KeycloakRef{
					Name: keycloakCR,
					Kind: keycloakApi.KeycloakKind,
				},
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
		Expect(k8sClient.Create(ctx, keycloakRealmWithSSO)).Should(Succeed())

		By("Waiting for KeycloakRealm to be available")
		Eventually(func() bool {
			createdKeycloakRealm := &keycloakApi.KeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: "test-keycloak-realm-sso-session", Namespace: ns}, createdKeycloakRealm)
			Expect(err).ShouldNot(HaveOccurred())

			if !createdKeycloakRealm.Status.Available {
				GinkgoWriter.Println("KeycloakRealm status error: ", createdKeycloakRealm.Status.Value)
			}

			return createdKeycloakRealm.Status.Available
		}, time.Minute, time.Second*5).Should(BeTrue())

		By("Verifying the realm SSO session settings in Keycloak")
		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmSSOSession)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(realm).ShouldNot(BeNil())

			// Verify SSO session settings
			g.Expect(realm.SsoSessionIdleTimeout).Should(Equal(ptr.To(int32(1801))))
			g.Expect(realm.SsoSessionMaxLifespan).Should(Equal(ptr.To(int32(36002))))
			g.Expect(realm.SsoSessionIdleTimeoutRememberMe).Should(Equal(ptr.To(int32(3603))))
			g.Expect(realm.SsoSessionMaxLifespanRememberMe).Should(Equal(ptr.To(int32(72004))))

			// Verify Offline session settings
			g.Expect(realm.OfflineSessionIdleTimeout).Should(Equal(ptr.To(int32(2592007))))
			g.Expect(realm.OfflineSessionMaxLifespanEnabled).Should(Equal(ptr.To(true)))
			g.Expect(realm.OfflineSessionMaxLifespan).Should(Equal(ptr.To(int32(5184008))))

			// Verify Login settings
			g.Expect(realm.AccessCodeLifespanLogin).Should(Equal(ptr.To(int32(1809))))
			g.Expect(realm.AccessCodeLifespanUserAction).Should(Equal(ptr.To(int32(310))))
		}, time.Second*10, time.Second).Should(Succeed())

		By("Deleting KeycloakRealm with SSO Session settings")
		Expect(k8sClient.Delete(ctx, keycloakRealmWithSSO)).Should(Succeed())
		Eventually(func() bool {
			deletedRealm := &keycloakApi.KeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: "test-keycloak-realm-sso-session", Namespace: ns}, deletedRealm)

			return k8sErrors.IsNotFound(err)
		}, timeout, interval).Should(BeTrue(), "KeycloakRealm with SSO Session should be deleted")
	})
	It("Should create KeycloakRealm with BruteForceDetection settings", func() {
		By("Creating KeycloakRealm with BruteForceDetection settings")
		keycloakRealmWithBruteForce := &keycloakApi.KeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-keycloak-realm-brute-force",
				Namespace: ns,
			},
			Spec: keycloakApi.KeycloakRealmSpec{
				RealmName: realmBruteForce,
				KeycloakRef: common.KeycloakRef{
					Name: keycloakCR,
					Kind: keycloakApi.KeycloakKind,
				},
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
		Expect(k8sClient.Create(ctx, keycloakRealmWithBruteForce)).Should(Succeed())

		By("Waiting for KeycloakRealm to be available")
		Eventually(func() bool {
			createdKeycloakRealm := &keycloakApi.KeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: "test-keycloak-realm-brute-force", Namespace: ns}, createdKeycloakRealm)
			Expect(err).ShouldNot(HaveOccurred())

			if !createdKeycloakRealm.Status.Available {
				GinkgoWriter.Println("KeycloakRealm status error: ", createdKeycloakRealm.Status.Value)
			}

			return createdKeycloakRealm.Status.Available
		}, time.Minute, time.Second*5).Should(BeTrue())

		By("Verifying the realm brute force detection settings in Keycloak")
		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmBruteForce)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(realm).ShouldNot(BeNil())

			g.Expect(realm.BruteForceProtected).Should(Equal(ptr.To(true)))
			g.Expect(realm.BruteForceStrategy).ShouldNot(BeNil())
			g.Expect(*realm.BruteForceStrategy).Should(Equal(keycloakapi.BruteForceStrategyMultiple))
			g.Expect(realm.PermanentLockout).Should(Equal(ptr.To(false)))
			g.Expect(realm.MaxFailureWaitSeconds).Should(Equal(ptr.To(int32(900))))
			g.Expect(realm.MinimumQuickLoginWaitSeconds).Should(Equal(ptr.To(int32(60))))
			g.Expect(realm.WaitIncrementSeconds).Should(Equal(ptr.To(int32(60))))
			g.Expect(realm.QuickLoginCheckMilliSeconds).Should(Equal(ptr.To(int64(1000))))
			g.Expect(realm.MaxDeltaTimeSeconds).Should(Equal(ptr.To(int32(43200))))
			g.Expect(realm.FailureFactor).Should(Equal(ptr.To(int32(30))))
			g.Expect(realm.MaxTemporaryLockouts).Should(Equal(ptr.To(int32(1))))
			g.Expect(realm.MaxSecondaryAuthFailures).Should(Equal(ptr.To(int32(5))))
		}, time.Second*10, time.Second).Should(Succeed())

		By("Updating only FailureFactor and leaving other brute force fields unset")
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "test-keycloak-realm-brute-force", Namespace: ns}, keycloakRealmWithBruteForce)).Should(Succeed())
		keycloakRealmWithBruteForce.Spec.BruteForceDetection = &common.BruteForceDetection{
			FailureFactor: ptr.To(5),
		}
		Expect(k8sClient.Update(ctx, keycloakRealmWithBruteForce)).Should(Succeed())

		By("Verifying only FailureFactor changed while other brute force fields were preserved")
		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmBruteForce)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(realm).ShouldNot(BeNil())

			g.Expect(realm.FailureFactor).Should(Equal(ptr.To(int32(5))))

			// Fields omitted from the update must retain their previously-set Keycloak values,
			// not be silently reset to zero/false.
			g.Expect(realm.BruteForceProtected).Should(Equal(ptr.To(true)))
			g.Expect(realm.BruteForceStrategy).ShouldNot(BeNil())
			g.Expect(*realm.BruteForceStrategy).Should(Equal(keycloakapi.BruteForceStrategyMultiple))
			g.Expect(realm.PermanentLockout).Should(Equal(ptr.To(false)))
			g.Expect(realm.MaxFailureWaitSeconds).Should(Equal(ptr.To(int32(900))))
			g.Expect(realm.MinimumQuickLoginWaitSeconds).Should(Equal(ptr.To(int32(60))))
			g.Expect(realm.WaitIncrementSeconds).Should(Equal(ptr.To(int32(60))))
			g.Expect(realm.QuickLoginCheckMilliSeconds).Should(Equal(ptr.To(int64(1000))))
			g.Expect(realm.MaxDeltaTimeSeconds).Should(Equal(ptr.To(int32(43200))))
			g.Expect(realm.MaxTemporaryLockouts).Should(Equal(ptr.To(int32(1))))
			g.Expect(realm.MaxSecondaryAuthFailures).Should(Equal(ptr.To(int32(5))))
		}, time.Second*10, time.Second).Should(Succeed())

		By("Deleting KeycloakRealm with BruteForceDetection settings")
		Expect(k8sClient.Delete(ctx, keycloakRealmWithBruteForce)).Should(Succeed())
		Eventually(func() bool {
			deletedRealm := &keycloakApi.KeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: "test-keycloak-realm-brute-force", Namespace: ns}, deletedRealm)

			return k8sErrors.IsNotFound(err)
		}, timeout, interval).Should(BeTrue(), "KeycloakRealm with BruteForceDetection should be deleted")
	})

	It("Should apply the user profile while a bound flow is missing", func() {
		const crName = "test-keycloak-realm-flow-hold-up"

		key := types.NamespacedName{Name: crName, Namespace: ns}

		cr := &keycloakApi.KeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{Name: crName, Namespace: ns},
			Spec: keycloakApi.KeycloakRealmSpec{
				RealmName:   realmFlowHoldUp,
				KeycloakRef: common.KeycloakRef{Name: keycloakCR, Kind: keycloakApi.KeycloakKind},
				BrowserFlow: ptr.To("flow-hold-up-missing"),
				UserProfileConfig: &common.UserProfileConfig{
					Attributes: []common.UserProfileAttribute{{Name: "hold-up-attr"}},
				},
			},
		}
		Expect(k8sClient.Create(ctx, cr)).Should(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, cr))).Should(Succeed())
			Eventually(func() bool {
				return k8sErrors.IsNotFound(k8sClient.Get(ctx, key, &keycloakApi.KeycloakRealm{}))
			}, timeout, interval).Should(BeTrue(), "KeycloakRealm should be deleted")
		})

		Eventually(func(g Gomega) {
			got := &keycloakApi.KeycloakRealm{}
			g.Expect(k8sClient.Get(ctx, key, got)).Should(Succeed())
			g.Expect(got.Status.Available).Should(BeFalse())
			g.Expect(got.Status.Value).Should(ContainSubstring("KeycloakAuthFlow with topLevel true"))

			userProfile, _, err := keycloakApiClient.Users.GetUsersProfile(ctx, realmFlowHoldUp)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(userProfile).ShouldNot(BeNil())
			g.Expect(userProfile.Attributes).ShouldNot(BeNil())

			attrNames := make([]string, 0, len(*userProfile.Attributes))
			for _, a := range *userProfile.Attributes {
				attrNames = append(attrNames, *a.Name)
			}

			g.Expect(attrNames).Should(ContainElement("hold-up-attr"))
		}, testutils.LongWait, interval).Should(Succeed())
	})

	It("Should bind the realm's authentication flows once they exist", func() {
		const crName = "test-keycloak-realm-flow-bindings"

		key := types.NamespacedName{Name: crName, Namespace: ns}

		builtIn := map[string]string{
			"registration":       "flow-bindings-registration",
			"direct grant":       "flow-bindings-direct-grant",
			"reset credentials":  "flow-bindings-reset",
			"clients":            "flow-bindings-clients",
			"docker auth":        "flow-bindings-docker",
			"first broker login": "flow-bindings-first-broker",
		}

		By("Creating KeycloakRealm whose six bindings name flows that do not exist")
		cr := &keycloakApi.KeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{Name: crName, Namespace: ns},
			Spec: keycloakApi.KeycloakRealmSpec{
				RealmName:                realmFlowBindings,
				KeycloakRef:              common.KeycloakRef{Name: keycloakCR, Kind: keycloakApi.KeycloakKind},
				RegistrationFlow:         ptr.To(builtIn["registration"]),
				DirectGrantFlow:          ptr.To(builtIn["direct grant"]),
				ResetCredentialsFlow:     ptr.To(builtIn["reset credentials"]),
				ClientAuthenticationFlow: ptr.To(builtIn["clients"]),
				DockerAuthenticationFlow: ptr.To(builtIn["docker auth"]),
				FirstBrokerLoginFlow:     ptr.To(builtIn["first broker login"]),
			},
		}
		Expect(k8sClient.Create(ctx, cr)).Should(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, cr))).Should(Succeed())
			Eventually(func() bool {
				return k8sErrors.IsNotFound(k8sClient.Get(ctx, key, &keycloakApi.KeycloakRealm{}))
			}, timeout, interval).Should(BeTrue(), "KeycloakRealm should be deleted")
		})

		By("Waiting for the flow step to report the missing flows")
		Eventually(func(g Gomega) {
			got := &keycloakApi.KeycloakRealm{}
			g.Expect(k8sClient.Get(ctx, key, got)).Should(Succeed())
			g.Expect(got.Status.Available).Should(BeFalse())
			g.Expect(got.Status.Value).Should(ContainSubstring("KeycloakAuthFlow with topLevel true"))
			g.Expect(got.Status.Value).Should(ContainSubstring("top-level authentication flows"))
		}, testutils.LongWait, interval).Should(Succeed())

		By("Verifying no binding changed")
		realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmFlowBindings)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(realm.RegistrationFlow).Should(Equal(ptr.To("registration")))
		Expect(realm.ResetCredentialsFlow).Should(Equal(ptr.To("reset credentials")))

		By("Creating the flows")
		for source, alias := range builtIn {
			_, err := keycloakApiClient.AuthFlows.CopyAuthFlow(ctx, realmFlowBindings, source, alias)
			Expect(err).ShouldNot(HaveOccurred())
		}

		By("Forcing a reconcile")
		Eventually(func() error {
			return testutils.Nudge(ctx, k8sClient, key, &keycloakApi.KeycloakRealm{})
		}, testutils.LongWait, interval).Should(Succeed())

		By("Verifying the six bindings in Keycloak")
		Eventually(func(g Gomega) {
			got := &keycloakApi.KeycloakRealm{}
			g.Expect(k8sClient.Get(ctx, key, got)).Should(Succeed())
			g.Expect(got.Status.Available).Should(BeTrue())

			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmFlowBindings)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(realm.RegistrationFlow).Should(Equal(ptr.To(builtIn["registration"])))
			g.Expect(realm.DirectGrantFlow).Should(Equal(ptr.To(builtIn["direct grant"])))
			g.Expect(realm.ResetCredentialsFlow).Should(Equal(ptr.To(builtIn["reset credentials"])))
			g.Expect(realm.ClientAuthenticationFlow).Should(Equal(ptr.To(builtIn["clients"])))
			g.Expect(realm.DockerAuthenticationFlow).Should(Equal(ptr.To(builtIn["docker auth"])))
			g.Expect(realm.FirstBrokerLoginFlow).Should(Equal(ptr.To(builtIn["first broker login"])))
		}, testutils.LongWait, interval).Should(Succeed())
	})
})
