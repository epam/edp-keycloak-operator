package clusterkeycloakrealm

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	keycloakAlpha "github.com/epam/edp-keycloak-operator/api/v1alpha1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/objectmeta"
	"github.com/epam/edp-keycloak-operator/pkg/testutils"
)

// Realm names are unique per test process: all suites share one Keycloak.
var (
	realmMain       = testutils.RealmName("test-realm")
	realmPreserved  = testutils.RealmName("test-realm2")
	realmLogin      = testutils.RealmName("test-realm-login")
	realmSSOSession = testutils.RealmName("test-realm-sso-session")
	realmBruteForce = testutils.RealmName("test-realm-brute-force")

	realmFlowBindings = testutils.RealmName("test-realm-flow-bindings")
)

var _ = Describe("ClusterKeycloakRealm controller", func() {
	const (
		clusterKeycloakCR = "test-cluster-keycloak-realm"
	)
	It("Should reconcile ClusterKeycloakRealm", func() {
		By("Creating a ClusterKeycloakRealm")
		keycloakRealm := &keycloakAlpha.ClusterKeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{
				Name: clusterKeycloakCR,
			},
			Spec: keycloakAlpha.ClusterKeycloakRealmSpec{
				ClusterKeycloakRef: ClusterKeycloakCR,
				RealmName:          realmMain,
				FrontendURL:        "https://test.com",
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
				RealmEventConfig: &common.RealmEventConfig{
					AdminEventsEnabled:    ptr.To(true),
					AdminEventsExpiration: ptr.To(100),
				},
			},
		}
		Expect(k8sClient.Create(ctx, keycloakRealm)).Should(Succeed())
		Eventually(func() bool {
			createdKeycloakRealm := &keycloakAlpha.ClusterKeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: clusterKeycloakCR}, createdKeycloakRealm)
			Expect(err).ShouldNot(HaveOccurred())

			return createdKeycloakRealm.Status.Available
		}, timeout, interval).Should(BeTrue())

		By("Verifying the realm was created in Keycloak")
		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmMain)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(realm).ShouldNot(BeNil())

			// Verify basic fields
			g.Expect(realm.DisplayName).Should(Equal(ptr.To("Test Realm")))
			g.Expect(realm.DisplayNameHtml).Should(Equal(ptr.To("<b>Test Realm</b>")))
			g.Expect(realm.Attributes).ShouldNot(BeNil())
			g.Expect((*realm.Attributes)["frontendUrl"]).Should(Equal("https://test.com"))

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
			g.Expect(realm.AdminEventsEnabled).Should(Equal(ptr.To(true)))
		}, time.Second*30, time.Second).Should(Succeed())

		By("Verifying the Keycloak realm ID is recorded in status")
		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmMain)
			g.Expect(err).ShouldNot(HaveOccurred())

			cr := &keycloakAlpha.ClusterKeycloakRealm{}
			g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: clusterKeycloakCR}, cr)).Should(Succeed())
			g.Expect(cr.Status.ID).ShouldNot(BeEmpty())
			g.Expect(cr.Status.ID).Should(Equal(ptr.Deref(realm.Id, "")))
		}, timeout, interval).Should(Succeed())

		By("Recreating a realm deleted out of band and refreshing the ID in status")
		previous := &keycloakAlpha.ClusterKeycloakRealm{}
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: clusterKeycloakCR}, previous)).Should(Succeed())
		previousID := previous.Status.ID

		_, delErr := keycloakApiClient.Realms.DeleteRealm(ctx, realmMain)
		Expect(delErr).ShouldNot(HaveOccurred())

		// A metadata change triggers the reconcile. Merge patch: a reconcile may be writing
		// status concurrently, and an optimistic-lock Update would 409.
		patched := previous.DeepCopy()
		if patched.Annotations == nil {
			patched.Annotations = map[string]string{}
		}
		patched.Annotations["test/recreate"] = "1"
		Expect(k8sClient.Patch(ctx, patched, client.MergeFrom(previous))).Should(Succeed())

		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmMain)
			g.Expect(err).ShouldNot(HaveOccurred())

			cr := &keycloakAlpha.ClusterKeycloakRealm{}
			g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: clusterKeycloakCR}, cr)).Should(Succeed())
			g.Expect(cr.Status.Available).Should(BeTrue())
			g.Expect(cr.Status.ID).ShouldNot(BeEmpty())
			g.Expect(cr.Status.ID).ShouldNot(Equal(previousID))
			g.Expect(cr.Status.ID).Should(Equal(ptr.Deref(realm.Id, "")))
		}, timeout, interval).Should(Succeed())

		By("Updating ClusterKeycloakRealm with authentication flow")
		By("Getting ClusterKeycloakRealm")
		createdKeycloakRealm := &keycloakAlpha.ClusterKeycloakRealm{}
		err := k8sClient.Get(ctx, types.NamespacedName{Name: clusterKeycloakCR}, createdKeycloakRealm)
		Expect(err).ShouldNot(HaveOccurred())

		createdKeycloakRealm.Spec.AuthenticationFlow = &keycloakAlpha.AuthenticationFlow{
			BrowserFlow: "browser",
		}
		Expect(k8sClient.Update(ctx, createdKeycloakRealm)).Should(Succeed())
		Consistently(func() bool {
			updatedKeycloakRealm := &keycloakAlpha.ClusterKeycloakRealm{}

			Expect(k8sClient.Get(
				ctx,
				types.NamespacedName{Name: clusterKeycloakCR},
				updatedKeycloakRealm,
			)).ShouldNot(HaveOccurred())

			return updatedKeycloakRealm.Status.Available
		}, time.Second*3, time.Second).Should(BeTrue())

		By("Checking realm configuration")
		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmMain)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(realm.BrowserFlow).Should(Equal(ptr.To("browser")))
		}, time.Second*30, time.Second).Should(Succeed())

		By("By deleting ClusterKeycloakRealm")
		Expect(k8sClient.Delete(ctx, keycloakRealm)).Should(Succeed())
		Eventually(func() bool {
			deletedRealm := &keycloakAlpha.ClusterKeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: clusterKeycloakCR}, deletedRealm)

			return k8sErrors.IsNotFound(err)
		}, timeout, interval).Should(BeTrue(), "ClusterKeycloakRealm should be deleted")
	})
	It("Should skip keycloak resource removing if preserveResourcesOnDeletion is set", func() {
		By("By creating a ClusterKeycloakRealm")
		keycloakRealm := &keycloakAlpha.ClusterKeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{
				Name: "test-cluster-keycloak-realm-preserve-resources",
				Annotations: map[string]string{
					objectmeta.PreserveResourcesOnDeletionAnnotation: "true",
				},
			},
			Spec: keycloakAlpha.ClusterKeycloakRealmSpec{
				ClusterKeycloakRef: ClusterKeycloakCR,
				RealmName:          realmPreserved,
				FrontendURL:        "https://test.com",
			},
		}
		Expect(k8sClient.Create(ctx, keycloakRealm)).Should(Succeed())
		Eventually(func() bool {
			createdKeycloakRealm := &keycloakAlpha.ClusterKeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: keycloakRealm.Name}, createdKeycloakRealm)
			Expect(err).ShouldNot(HaveOccurred())

			return createdKeycloakRealm.Status.Available
		}, timeout, interval).Should(BeTrue())
		By("By deleting ClusterKeycloakRealm")
		Expect(k8sClient.Delete(ctx, keycloakRealm)).Should(Succeed())
		Eventually(func() bool {
			deletedRealm := &keycloakAlpha.ClusterKeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: keycloakRealm.Name}, deletedRealm)

			return k8sErrors.IsNotFound(err)
		}, timeout, interval).Should(BeTrue(), "ClusterKeycloakRealm with preserveResourcesOnDeletion annotation should be deleted")
	})
	It("Should create ClusterKeycloakRealm with Login settings", func() {
		By("Creating ClusterKeycloakRealm with Login settings")
		keycloakRealmWithLogin := &keycloakAlpha.ClusterKeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{
				Name: "test-cluster-keycloak-realm-login",
			},
			Spec: keycloakAlpha.ClusterKeycloakRealmSpec{
				ClusterKeycloakRef: ClusterKeycloakCR,
				RealmName:          realmLogin,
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
		}
		Expect(k8sClient.Create(ctx, keycloakRealmWithLogin)).Should(Succeed())

		By("Waiting for ClusterKeycloakRealm to be available")
		Eventually(func() bool {
			createdKeycloakRealm := &keycloakAlpha.ClusterKeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: "test-cluster-keycloak-realm-login"}, createdKeycloakRealm)
			Expect(err).ShouldNot(HaveOccurred())

			return createdKeycloakRealm.Status.Available
		}, timeout, interval).Should(BeTrue())

		By("Verifying the realm login settings in Keycloak")
		Eventually(func(g Gomega) {
			realm, _, err := keycloakApiClient.Realms.GetRealm(ctx, realmLogin)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(realm).ShouldNot(BeNil())

			// Verify login settings
			g.Expect(realm.RegistrationAllowed).Should(Equal(ptr.To(true)))
			g.Expect(realm.ResetPasswordAllowed).Should(Equal(ptr.To(true)))
			g.Expect(realm.RememberMe).Should(Equal(ptr.To(true)))
			g.Expect(realm.RegistrationEmailAsUsername).Should(Equal(ptr.To(false)))
			g.Expect(realm.LoginWithEmailAllowed).Should(Equal(ptr.To(true)))
			g.Expect(realm.DuplicateEmailsAllowed).Should(Equal(ptr.To(false)))
			g.Expect(realm.VerifyEmail).Should(Equal(ptr.To(true)))
			g.Expect(realm.EditUsernameAllowed).Should(Equal(ptr.To(false)))
		}, time.Second*30, time.Second).Should(Succeed())

		By("Deleting ClusterKeycloakRealm with Login settings")
		Expect(k8sClient.Delete(ctx, keycloakRealmWithLogin)).Should(Succeed())
		Eventually(func() bool {
			deletedRealm := &keycloakAlpha.ClusterKeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: "test-cluster-keycloak-realm-login"}, deletedRealm)

			return k8sErrors.IsNotFound(err)
		}, timeout, interval).Should(BeTrue(), "ClusterKeycloakRealm with Login should be deleted")
	})
	It("Should create ClusterKeycloakRealm with SSO Session settings", func() {
		By("Creating ClusterKeycloakRealm with SSO Session settings")
		keycloakRealmWithSSO := &keycloakAlpha.ClusterKeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{
				Name: "test-cluster-keycloak-realm-sso-session",
			},
			Spec: keycloakAlpha.ClusterKeycloakRealmSpec{
				ClusterKeycloakRef: ClusterKeycloakCR,
				RealmName:          realmSSOSession,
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

		By("Waiting for ClusterKeycloakRealm to be available")
		Eventually(func() bool {
			createdKeycloakRealm := &keycloakAlpha.ClusterKeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: "test-cluster-keycloak-realm-sso-session"}, createdKeycloakRealm)
			Expect(err).ShouldNot(HaveOccurred())

			return createdKeycloakRealm.Status.Available
		}, timeout, interval).Should(BeTrue())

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
		}, time.Second*30, time.Second).Should(Succeed())

		By("Deleting ClusterKeycloakRealm with SSO Session settings")
		Expect(k8sClient.Delete(ctx, keycloakRealmWithSSO)).Should(Succeed())
		Eventually(func() bool {
			deletedRealm := &keycloakAlpha.ClusterKeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: "test-cluster-keycloak-realm-sso-session"}, deletedRealm)

			return k8sErrors.IsNotFound(err)
		}, timeout, interval).Should(BeTrue(), "ClusterKeycloakRealm with SSO Session should be deleted")
	})
	It("Should create ClusterKeycloakRealm with BruteForceDetection settings", func() {
		By("Creating ClusterKeycloakRealm with BruteForceDetection settings")
		keycloakRealmWithBruteForce := &keycloakAlpha.ClusterKeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{
				Name: "test-cluster-keycloak-realm-brute-force",
			},
			Spec: keycloakAlpha.ClusterKeycloakRealmSpec{
				ClusterKeycloakRef: ClusterKeycloakCR,
				RealmName:          realmBruteForce,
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

		By("Waiting for ClusterKeycloakRealm to be available")
		Eventually(func() bool {
			createdKeycloakRealm := &keycloakAlpha.ClusterKeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: "test-cluster-keycloak-realm-brute-force"}, createdKeycloakRealm)
			Expect(err).ShouldNot(HaveOccurred())

			return createdKeycloakRealm.Status.Available
		}, timeout, interval).Should(BeTrue())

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
		}, time.Second*30, time.Second).Should(Succeed())

		By("Updating only FailureFactor and leaving other brute force fields unset")
		Expect(k8sClient.Get(ctx, types.NamespacedName{Name: "test-cluster-keycloak-realm-brute-force"}, keycloakRealmWithBruteForce)).Should(Succeed())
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
		}, time.Second*30, time.Second).Should(Succeed())

		By("Deleting ClusterKeycloakRealm with BruteForceDetection settings")
		Expect(k8sClient.Delete(ctx, keycloakRealmWithBruteForce)).Should(Succeed())
		Eventually(func() bool {
			deletedRealm := &keycloakAlpha.ClusterKeycloakRealm{}
			err := k8sClient.Get(ctx, types.NamespacedName{Name: "test-cluster-keycloak-realm-brute-force"}, deletedRealm)

			return k8sErrors.IsNotFound(err)
		}, timeout, interval).Should(BeTrue(), "ClusterKeycloakRealm with BruteForceDetection should be deleted")
	})

	It("Should bind the realm's authentication flows once they exist", func() {
		const crName = "test-cluster-keycloak-realm-flow-bindings"

		key := types.NamespacedName{Name: crName}

		builtIn := map[string]string{
			"registration":       "flow-bindings-registration",
			"direct grant":       "flow-bindings-direct-grant",
			"reset credentials":  "flow-bindings-reset",
			"clients":            "flow-bindings-clients",
			"docker auth":        "flow-bindings-docker",
			"first broker login": "flow-bindings-first-broker",
		}

		By("Creating ClusterKeycloakRealm whose six bindings name flows that do not exist")
		cr := &keycloakAlpha.ClusterKeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{Name: crName},
			Spec: keycloakAlpha.ClusterKeycloakRealmSpec{
				ClusterKeycloakRef: ClusterKeycloakCR,
				RealmName:          realmFlowBindings,
				AuthenticationFlow: &keycloakAlpha.AuthenticationFlow{
					RegistrationFlow:         builtIn["registration"],
					DirectGrantFlow:          builtIn["direct grant"],
					ResetCredentialsFlow:     builtIn["reset credentials"],
					ClientAuthenticationFlow: builtIn["clients"],
					DockerAuthenticationFlow: builtIn["docker auth"],
					FirstBrokerLoginFlow:     builtIn["first broker login"],
				},
			},
		}
		Expect(k8sClient.Create(ctx, cr)).Should(Succeed())
		DeferCleanup(func() {
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, cr))).Should(Succeed())
			Eventually(func() bool {
				return k8sErrors.IsNotFound(k8sClient.Get(ctx, key, &keycloakAlpha.ClusterKeycloakRealm{}))
			}, timeout, interval).Should(BeTrue(), "ClusterKeycloakRealm should be deleted")
		})

		By("Waiting for the flow step to report the missing flows")
		Eventually(func(g Gomega) {
			got := &keycloakAlpha.ClusterKeycloakRealm{}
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
			return testutils.Nudge(ctx, k8sClient, key, &keycloakAlpha.ClusterKeycloakRealm{})
		}, testutils.LongWait, interval).Should(Succeed())

		By("Verifying the six bindings in Keycloak")
		Eventually(func(g Gomega) {
			got := &keycloakAlpha.ClusterKeycloakRealm{}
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
