package v1

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	keycloakAlpha "github.com/epam/edp-keycloak-operator/api/v1alpha1"
	"github.com/epam/edp-keycloak-operator/pkg/testutils"
)

// The policy rows live in pkg/clusterref; these specs prove each validator maps the resolver result to admission.
var _ = Describe("Cluster kind namespace allowlist at admission", func() {
	createClusterKeycloak := func(allowed ...common.NamespaceName) *keycloakAlpha.ClusterKeycloak {
		kc := &keycloakAlpha.ClusterKeycloak{
			ObjectMeta: metav1.ObjectMeta{Name: testutils.UniqueName("allowlist-kc")},
			Spec: keycloakAlpha.ClusterKeycloakSpec{
				Url:               "https://keycloak.example.com",
				AllowedNamespaces: ptr.To(allowed),
			},
		}
		Expect(k8sClient.Create(ctx, kc)).Should(Succeed())
		DeferCleanup(func() { Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, kc))).Should(Succeed()) })

		return kc
	}

	createClusterRealm := func(allowed ...common.NamespaceName) *keycloakAlpha.ClusterKeycloakRealm {
		realm := &keycloakAlpha.ClusterKeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{Name: testutils.UniqueName("allowlist-realm")},
			Spec: keycloakAlpha.ClusterKeycloakRealmSpec{
				ClusterKeycloakRef: "any",
				RealmName:          "any",
				AllowedNamespaces:  ptr.To(allowed),
			},
		}
		Expect(k8sClient.Create(ctx, realm)).Should(Succeed())
		DeferCleanup(func() { Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, realm))).Should(Succeed()) })

		return realm
	}

	newTenantRealm := func(namespace, realmName, clusterKeycloak string) *keycloakApi.KeycloakRealm {
		return &keycloakApi.KeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{Name: testutils.UniqueName("allowlist-tenant"), Namespace: namespace},
			Spec: keycloakApi.KeycloakRealmSpec{
				RealmName:   realmName,
				KeycloakRef: common.KeycloakRef{Kind: keycloakAlpha.ClusterKeycloakKind, Name: clusterKeycloak},
			},
		}
	}

	deniedText := func(kind, name, namespace string) string {
		return `namespace not allowed: ` + kind + ` "` + name + `" does not list namespace "` + namespace + `" in spec.allowedNamespaces`
	}

	Context("create from a namespace the cluster object does not list", func() {
		It("rejects a KeycloakRealm and admits one from a listed namespace", func() {
			kc := createClusterKeycloak("ns1")

			denied := newTenantRealm("ns2", testutils.UniqueName("realm"), kc.Name)
			err := k8sClient.Create(ctx, denied)
			Expect(err).Should(HaveOccurred())
			Expect(err.Error()).Should(ContainSubstring(deniedText("ClusterKeycloak", kc.Name, "ns2")))

			allowed := newTenantRealm("ns1", testutils.UniqueName("realm"), kc.Name)
			Expect(k8sClient.Create(ctx, allowed)).Should(Succeed())
			Expect(k8sClient.Delete(ctx, allowed)).Should(Succeed())
		})

		It("rejects a KeycloakRealmGroup and admits one from a listed namespace", func() {
			realm := createClusterRealm("ns1")

			err := k8sClient.Create(ctx, newRealmGroup("ns2", testutils.UniqueName("group"), "g-denied", withClusterRealm(realm.Name)))
			Expect(err).Should(HaveOccurred())
			Expect(err.Error()).Should(ContainSubstring(deniedText("ClusterKeycloakRealm", realm.Name, "ns2")))

			allowed := newRealmGroup("ns1", testutils.UniqueName("group"), "g-allowed", withClusterRealm(realm.Name))
			Expect(k8sClient.Create(ctx, allowed)).Should(Succeed())
			Expect(k8sClient.Delete(ctx, allowed)).Should(Succeed())
		})

		It("rejects a KeycloakClient and admits one from a listed namespace", func() {
			realm := createClusterRealm("ns1")
			setRealm := func(spec *keycloakApi.KeycloakClientSpec) {
				spec.RealmRef = common.RealmRef{Kind: keycloakAlpha.ClusterKeycloakRealmKind, Name: realm.Name}
			}

			denied := newClient(testutils.UniqueName("client"), setRealm)
			denied.Namespace = "ns2"

			err := k8sClient.Create(ctx, denied)
			Expect(err).Should(HaveOccurred())
			Expect(err.Error()).Should(ContainSubstring(deniedText("ClusterKeycloakRealm", realm.Name, "ns2")))

			allowed := newClient(testutils.UniqueName("client"), setRealm)
			Expect(k8sClient.Create(ctx, allowed)).Should(Succeed())
			Expect(k8sClient.Delete(ctx, allowed)).Should(Succeed())
		})
	})

	Context("update that moves a stored resource to a cluster object that does not list its namespace", func() {
		It("rejects a KeycloakRealm", func() {
			kc := createClusterKeycloak("ns2")

			realm := newTenantRealm("ns1", testutils.UniqueName("realm"), kc.Name)
			realm.Spec.KeycloakRef = common.KeycloakRef{Kind: keycloakApi.KeycloakKind, Name: "any"}
			Expect(k8sClient.Create(ctx, realm)).Should(Succeed())
			DeferCleanup(func() { Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, realm))).Should(Succeed()) })

			realm.Spec.KeycloakRef = common.KeycloakRef{Kind: keycloakAlpha.ClusterKeycloakKind, Name: kc.Name}
			err := k8sClient.Update(ctx, realm)
			Expect(err).Should(HaveOccurred())
			Expect(err.Error()).Should(ContainSubstring(deniedText("ClusterKeycloak", kc.Name, "ns1")))
		})

		It("rejects a KeycloakClient", func() {
			realm := createClusterRealm("ns2")

			stored := newClient(testutils.UniqueName("client"), func(*keycloakApi.KeycloakClientSpec) {})
			Expect(createClient(stored)).Should(Succeed())

			stored.Spec.RealmRef = common.RealmRef{Kind: keycloakAlpha.ClusterKeycloakRealmKind, Name: realm.Name}
			err := k8sClient.Update(ctx, stored)
			Expect(err).Should(HaveOccurred())
			Expect(err.Error()).Should(ContainSubstring(deniedText("ClusterKeycloakRealm", realm.Name, "ns1")))
		})
	})

	Context("edit of a stored resource whose namespace is no longer listed", func() {
		It("admits a metadata patch on a KeycloakRealmGroup", func() {
			realm := createClusterRealm("ns1")

			group := newRealmGroup("ns1", testutils.UniqueName("group"), "g-stored", withClusterRealm(realm.Name))
			Expect(k8sClient.Create(ctx, group)).Should(Succeed())
			DeferCleanup(func() { Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, group))).Should(Succeed()) })

			Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(realm), realm)).Should(Succeed())
			realm.Spec.AllowedNamespaces = ptr.To([]common.NamespaceName{})
			Expect(k8sClient.Update(ctx, realm)).Should(Succeed())

			patch := client.MergeFrom(group.DeepCopy())
			group.Labels = map[string]string{"touched": "true"}
			Expect(k8sClient.Patch(ctx, group, patch)).Should(Succeed())
		})
	})

	Context("duplicate realm name from a namespace the ClusterKeycloak does not list", func() {
		It("reports the denial and not the other namespace's resource", func() {
			kc := createClusterKeycloak("ns1")
			realmName := testutils.UniqueName("shared")

			existing := newTenantRealm("ns1", realmName, kc.Name)
			Expect(k8sClient.Create(ctx, existing)).Should(Succeed())
			DeferCleanup(func() { Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, existing))).Should(Succeed()) })

			err := k8sClient.Create(ctx, newTenantRealm("ns2", realmName, kc.Name))
			Expect(err).Should(HaveOccurred())
			Expect(err.Error()).Should(ContainSubstring(deniedText("ClusterKeycloak", kc.Name, "ns2")))
			Expect(err.Error()).ShouldNot(ContainSubstring("ns1/"))
			Expect(err.Error()).ShouldNot(ContainSubstring("is already used"))
		})
	})
})
