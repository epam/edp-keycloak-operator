package keycloakclient

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/internal/controller/keycloakclient/chain"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/testutils"
)

func clientScopeNames(scopes []keycloakapi.ClientScopeRepresentation) []string {
	names := make([]string, 0, len(scopes))

	for _, s := range scopes {
		if s.Name != nil {
			names = append(names, *s.Name)
		}
	}

	return names
}

// Confidential clients without spec.secret: the operator's own full-object Update runs and must keep a stored [].
var _ = Describe("KeycloakClient default and optional client scopes", Ordered, func() {
	var (
		fullName   = testutils.UniqueName("scopes-full")
		addOnlyCR  = testutils.UniqueName("scopes-add")
		scopeA     = testutils.UniqueName("cs-a")
		scopeB     = testutils.UniqueName("cs-b")
		scopeIDs   []string
		realmDef   []string
		realmOpt   []string
		fullKey    types.NamespacedName
		addOnlyKey types.NamespacedName
	)

	waitReady := func(key types.NamespacedName) *keycloakApi.KeycloakClient {
		got := &keycloakApi.KeycloakClient{}

		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(ctx, key, got)).To(Succeed())
			g.Expect(got.Status.Value).To(Equal(common.StatusOK))

			ready := meta.FindStatusCondition(got.Status.Conditions, chain.ConditionReady)
			g.Expect(ready).NotTo(BeNil())
			g.Expect(ready.Status).To(Equal(metav1.ConditionTrue))
			g.Expect(ready.ObservedGeneration).To(Equal(got.Generation))
		}, timeout, interval).Should(Succeed())

		return got
	}

	keycloakScopes := func(g Gomega, clientID string) ([]string, []string) {
		kc, _, err := keycloakAdmin.Clients.GetClientByClientID(ctx, KeycloakRealmCR, clientID)
		g.Expect(err).NotTo(HaveOccurred())
		g.Expect(kc).NotTo(BeNil())
		g.Expect(kc.Id).NotTo(BeNil())

		defaults, _, err := keycloakAdmin.Clients.GetDefaultClientScopes(ctx, KeycloakRealmCR, *kc.Id)
		g.Expect(err).NotTo(HaveOccurred())

		optionals, _, err := keycloakAdmin.Clients.GetOptionalClientScopes(ctx, KeycloakRealmCR, *kc.Id)
		g.Expect(err).NotTo(HaveOccurred())

		return clientScopeNames(defaults), clientScopeNames(optionals)
	}

	setScopes := func(key types.NamespacedName, defaults, optionals *[]string) {
		cr := &keycloakApi.KeycloakClient{}
		Expect(k8sClient.Get(ctx, key, cr)).To(Succeed())

		original := cr.DeepCopy()
		cr.Spec.DefaultClientScopes = defaults
		cr.Spec.OptionalClientScopes = optionals

		Expect(k8sClient.Patch(ctx, cr, client.MergeFrom(original))).To(Succeed())
	}

	newClient := func(name, strategy string, defaults, optionals *[]string) *keycloakApi.KeycloakClient {
		return &keycloakApi.KeycloakClient{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
			Spec: keycloakApi.KeycloakClientSpec{
				ClientId: name,
				RealmRef: common.RealmRef{
					Name: KeycloakRealmCR,
					Kind: keycloakApi.KeycloakRealmKind,
				},
				ReconciliationStrategy: strategy,
				DefaultClientScopes:    defaults,
				OptionalClientScopes:   optionals,
			},
		}
	}

	BeforeAll(func() {
		fullKey = types.NamespacedName{Name: fullName, Namespace: ns}
		addOnlyKey = types.NamespacedName{Name: addOnlyCR, Namespace: ns}

		for _, name := range []string{scopeA, scopeB} {
			resp, err := keycloakAdmin.ClientScopes.CreateClientScope(ctx, KeycloakRealmCR, keycloakapi.ClientScopeRepresentation{
				Name:     ptr.To(name),
				Protocol: ptr.To("openid-connect"),
			})
			Expect(err).NotTo(HaveOccurred())

			scopeIDs = append(scopeIDs, keycloakapi.GetResourceIDFromResponse(resp))
		}

		refName := testutils.UniqueName("scopes-ref")
		resp, err := keycloakAdmin.Clients.CreateClient(ctx, KeycloakRealmCR, keycloakapi.ClientRepresentation{
			ClientId: ptr.To(refName),
			Protocol: ptr.To("openid-connect"),
		})
		Expect(err).NotTo(HaveOccurred())

		refUUID := keycloakapi.GetResourceIDFromResponse(resp)
		DeferCleanup(func() {
			_, _ = keycloakAdmin.Clients.DeleteClient(ctx, KeycloakRealmCR, refUUID)
		})

		defaults, _, err := keycloakAdmin.Clients.GetDefaultClientScopes(ctx, KeycloakRealmCR, refUUID)
		Expect(err).NotTo(HaveOccurred())

		optionals, _, err := keycloakAdmin.Clients.GetOptionalClientScopes(ctx, KeycloakRealmCR, refUUID)
		Expect(err).NotTo(HaveOccurred())

		realmDef = clientScopeNames(defaults)
		realmOpt = clientScopeNames(optionals)
		Expect(realmDef).NotTo(BeEmpty(), "a new client links the realm default scopes")
		Expect(realmOpt).NotTo(BeEmpty(), "a new client links the realm optional scopes")
	})

	AfterAll(func() {
		for _, key := range []types.NamespacedName{fullKey, addOnlyKey} {
			cr := &keycloakApi.KeycloakClient{ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace}}
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, cr))).To(Succeed())

			Eventually(func() bool {
				return k8sErrors.IsNotFound(k8sClient.Get(ctx, key, &keycloakApi.KeycloakClient{}))
			}, timeout, interval).Should(BeTrue())

			secret := &corev1.Secret{
				ObjectMeta: metav1.ObjectMeta{Name: "keycloak-client-" + key.Name + "-secret", Namespace: ns},
			}
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, secret))).To(Succeed())
		}

		for _, id := range scopeIDs {
			_, _ = keycloakAdmin.ClientScopes.DeleteClientScope(ctx, KeycloakRealmCR, id)
		}
	})

	It("Should unlink every default scope for a full client created with [] and keep the optionals", func() {
		Expect(k8sClient.Create(ctx, newClient(fullName, "", ptr.To([]string{}), nil))).To(Succeed())

		got := waitReady(fullKey)
		Expect(got.Spec.DefaultClientScopes).To(Equal(ptr.To([]string{})))
		Expect(got.Spec.OptionalClientScopes).To(BeNil())

		Eventually(func(g Gomega) {
			defaults, optionals := keycloakScopes(g, fullName)
			g.Expect(defaults).To(BeEmpty())
			g.Expect(optionals).To(ConsistOf(realmOpt))
		}, timeout, interval).Should(Succeed())
	})

	It("Should keep exactly the listed scopes of each type", func() {
		setScopes(fullKey, ptr.To([]string{scopeA}), ptr.To([]string{scopeB}))
		waitReady(fullKey)

		Eventually(func(g Gomega) {
			defaults, optionals := keycloakScopes(g, fullName)
			g.Expect(defaults).To(ConsistOf(scopeA))
			g.Expect(optionals).To(ConsistOf(scopeB))
		}, timeout, interval).Should(Succeed())
	})

	It("Should move scopes between the lists", func() {
		setScopes(fullKey, ptr.To([]string{scopeB}), ptr.To([]string{scopeA}))
		waitReady(fullKey)

		Eventually(func(g Gomega) {
			defaults, optionals := keycloakScopes(g, fullName)
			g.Expect(defaults).To(ConsistOf(scopeB))
			g.Expect(optionals).To(ConsistOf(scopeA))
		}, timeout, interval).Should(Succeed())
	})

	It("Should leave the scopes alone when both keys are removed", func() {
		setScopes(fullKey, nil, nil)
		got := waitReady(fullKey)

		Expect(got.Spec.DefaultClientScopes).To(BeNil())
		Expect(got.Spec.OptionalClientScopes).To(BeNil())

		defaults, optionals := keycloakScopes(Default, fullName)
		Expect(defaults).To(ConsistOf(scopeB))
		Expect(optionals).To(ConsistOf(scopeA))
	})

	It("Should only link scopes for an addOnly client", func() {
		Expect(k8sClient.Create(ctx, newClient(
			addOnlyCR, keycloakApi.ReconciliationStrategyAddOnly, ptr.To([]string{scopeA}), nil,
		))).To(Succeed())
		waitReady(addOnlyKey)

		Eventually(func(g Gomega) {
			defaults, _ := keycloakScopes(g, addOnlyCR)
			g.Expect(defaults).To(ConsistOf(append([]string{scopeA}, realmDef...)))
		}, timeout, interval).Should(Succeed())

		setScopes(addOnlyKey, ptr.To([]string{}), nil)
		waitReady(addOnlyKey)

		defaults, _ := keycloakScopes(Default, addOnlyCR)
		Expect(defaults).To(ConsistOf(append([]string{scopeA}, realmDef...)))
	})
})
