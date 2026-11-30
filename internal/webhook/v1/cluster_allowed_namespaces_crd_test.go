package v1

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/epam/edp-keycloak-operator/pkg/testutils"
)

// The specs use unstructured objects: they read the stored form, not the Go types.
var _ = Describe("allowedNamespaces in the cluster kind CRDs", func() {
	newClusterObject := func(kind, name string, allowed []any) *unstructured.Unstructured {
		spec := map[string]any{"allowedNamespaces": allowed}

		switch kind {
		case "ClusterKeycloak":
			spec["url"] = "https://keycloak.example.com"
		case "ClusterKeycloakRealm":
			spec["clusterKeycloakRef"] = "any"
			spec["realmName"] = name
		}

		obj := &unstructured.Unstructured{Object: map[string]any{"spec": spec}}
		obj.SetGroupVersionKind(schema.GroupVersionKind{Group: "v1.edp.epam.com", Version: "v1alpha1", Kind: kind})
		obj.SetName(name)

		return obj
	}

	for _, kind := range []string{"ClusterKeycloak", "ClusterKeycloakRealm"} {
		Context("kind "+kind, func() {
			It("stores an empty list as an empty list", func() {
				obj := newClusterObject(kind, testutils.UniqueName("cluster-empty"), []any{})
				Expect(k8sClient.Create(ctx, obj)).Should(Succeed())
				DeferCleanup(func() { Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, obj))).Should(Succeed()) })

				stored := &unstructured.Unstructured{}
				stored.SetGroupVersionKind(obj.GroupVersionKind())
				Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), stored)).Should(Succeed())

				list, found, err := unstructured.NestedSlice(stored.Object, "spec", "allowedNamespaces")
				Expect(err).ShouldNot(HaveOccurred())
				Expect(found).Should(BeTrue(), "allowedNamespaces must be stored")
				Expect(list).Should(BeEmpty())
			})

			It("stores listed namespaces", func() {
				obj := newClusterObject(kind, testutils.UniqueName("cluster-listed"), []any{"team-a", "ns1"})
				Expect(k8sClient.Create(ctx, obj)).Should(Succeed())
				DeferCleanup(func() { Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, obj))).Should(Succeed()) })

				stored := &unstructured.Unstructured{}
				stored.SetGroupVersionKind(obj.GroupVersionKind())
				Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), stored)).Should(Succeed())

				list, _, err := unstructured.NestedStringSlice(stored.Object, "spec", "allowedNamespaces")
				Expect(err).ShouldNot(HaveOccurred())
				Expect(list).Should(ConsistOf("team-a", "ns1"))
			})

			It("stores the wildcard as the sole entry", func() {
				obj := newClusterObject(kind, testutils.UniqueName("cluster-wildcard"), []any{"*"})
				Expect(k8sClient.Create(ctx, obj)).Should(Succeed())
				DeferCleanup(func() { Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, obj))).Should(Succeed()) })

				stored := &unstructured.Unstructured{}
				stored.SetGroupVersionKind(obj.GroupVersionKind())
				Expect(k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), stored)).Should(Succeed())

				list, _, err := unstructured.NestedStringSlice(stored.Object, "spec", "allowedNamespaces")
				Expect(err).ShouldNot(HaveOccurred())
				Expect(list).Should(Equal([]string{"*"}))
			})

			DescribeTable("rejects a wildcard that is not the sole entry",
				func(entries ...any) {
					obj := newClusterObject(kind, testutils.UniqueName("cluster-wildcard-mixed"), entries)

					err := k8sClient.Create(ctx, obj)
					if err == nil {
						Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, obj))).Should(Succeed())
					}

					Expect(err).Should(HaveOccurred())
					Expect(err.Error()).Should(ContainSubstring(`"*" must be the only entry`))
				},
				Entry("before another entry", "*", "a"),
				Entry("after another entry", "a", "*"),
			)

			DescribeTable("rejects an entry that is neither a wildcard nor a namespace name",
				func(entry string) {
					obj := newClusterObject(kind, testutils.UniqueName("cluster-bad"), []any{entry})

					err := k8sClient.Create(ctx, obj)
					if err == nil {
						Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, obj))).Should(Succeed())
					}

					Expect(err).Should(HaveOccurred())
					Expect(err.Error()).Should(ContainSubstring(`must be "*" or a namespace name`))
				},
				Entry("suffix wildcard", "a*"),
				Entry("prefix wildcard", "*a"),
				Entry("double wildcard", "**"),
				Entry("upper case", "Team"),
				Entry("underscore", "team_a"),
				Entry("dot", "team.a"),
				Entry("empty", ""),
			)
		})
	}
})
