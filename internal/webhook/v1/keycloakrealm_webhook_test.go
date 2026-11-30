package v1

import (
	"context"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	keycloakAlpha "github.com/epam/edp-keycloak-operator/api/v1alpha1"
	"github.com/epam/edp-keycloak-operator/pkg/clusterref"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func newFakeBackedRealmValidator() *KeycloakRealmCustomValidator {
	c := fake.NewClientBuilder().Build()

	return NewKeycloakRealmCustomValidator(c, clusterref.New(c, webhookOperatorNamespace, clusterref.EnableClusterMode(true)))
}

// Namespaced mode: the resolver serves no cluster kind. The cluster reference check is skipped; uniqueness stays.
var _ = Describe("KeycloakRealm Webhook in namespaced mode", func() {
	const (
		clusterKeycloak = "namespaced-mode-keycloak"
		realmName       = "namespaced-mode-realm"
	)

	newRealm := func(namespace, name string) *keycloakApi.KeycloakRealm {
		return &keycloakApi.KeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: namespace},
			Spec: keycloakApi.KeycloakRealmSpec{
				RealmName:   realmName,
				KeycloakRef: common.KeycloakRef{Kind: keycloakAlpha.ClusterKeycloakKind, Name: clusterKeycloak},
			},
		}
	}

	newValidators := func(objects ...client.Object) (modeOff, modeOn *KeycloakRealmCustomValidator) {
		c := fake.NewClientBuilder().WithScheme(scheme.Scheme).WithObjects(objects...).Build()

		return NewKeycloakRealmCustomValidator(c, clusterref.New(c, webhookOperatorNamespace)),
			NewKeycloakRealmCustomValidator(c, clusterref.New(c, webhookOperatorNamespace, clusterref.EnableClusterMode(true)))
	}

	clusterObject := func() *keycloakAlpha.ClusterKeycloak {
		return &keycloakAlpha.ClusterKeycloak{
			ObjectMeta: metav1.ObjectMeta{Name: clusterKeycloak},
			Spec: keycloakAlpha.ClusterKeycloakSpec{
				Url:               "https://keycloak.example.com",
				AllowedNamespaces: ptr.To([]common.NamespaceName{"other"}),
			},
		}
	}

	It("admits a reference to a ClusterKeycloak whose list excludes the namespace", func() {
		modeOff, modeOn := newValidators(clusterObject())

		_, err := modeOff.ValidateCreate(context.Background(), newRealm("ns1", "tenant"))
		Expect(err).ShouldNot(HaveOccurred())

		_, err = modeOn.ValidateCreate(context.Background(), newRealm("ns1", "tenant"))
		Expect(err).Should(HaveOccurred(), "the fixture must be denied in cluster mode")
		Expect(err.Error()).Should(ContainSubstring("namespace not allowed"))
	})

	It("still rejects a duplicate realm name", func() {
		existing := newRealm("ns2", "first")
		modeOff, _ := newValidators(clusterObject(), existing)

		_, err := modeOff.ValidateCreate(context.Background(), newRealm("ns1", "second"))
		Expect(err).Should(HaveOccurred())
		Expect(err.Error()).Should(ContainSubstring(`realm name "` + realmName + `" is already used by KeycloakRealm ns2/first`))
	})
})

var _ = Describe("KeycloakRealm Webhook", func() {
	var objInNs1 *keycloakApi.KeycloakRealm
	BeforeEach(func() {
		objInNs1 = &keycloakApi.KeycloakRealm{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "test-realm",
				Namespace: "ns1",
			},
			Spec: keycloakApi.KeycloakRealmSpec{
				RealmName: "test-realm",
				KeycloakRef: common.KeycloakRef{
					Kind: keycloakApi.KeycloakKind,
					Name: "test-keycloak",
				},
			},
		}

		Expect(k8sClient.Create(ctx, objInNs1)).Should(Succeed(), "failed to create initial KeycloakRealm in ns1")
	})
	AfterEach(func() {
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, objInNs1))).Should(Succeed(), "failed to delete initial KeycloakRealm in ns1")
	})

	Context("When creating KeycloakRealm", func() {
		It("Should deny creation with the same RealmName for the same Keycloak in the same namespace", func() {
			duplicateObj := &keycloakApi.KeycloakRealm{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "duplicate-realm",
					Namespace: "ns1",
				},
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "test-realm", // Same RealmName as the existing one in ns1
					KeycloakRef: common.KeycloakRef{
						Kind: keycloakApi.KeycloakKind,
						Name: "test-keycloak",
					},
				},
			}

			err := k8sClient.Create(ctx, duplicateObj)
			Expect(err).Should(HaveOccurred(), "expected error when creating KeycloakRealm with duplicate RealmName in the same namespace")
			Expect(err.Error()).To(ContainSubstring(`realm name "test-realm" is already used by KeycloakRealm ns1/test-realm targeting Keycloak/ns1/test-keycloak`))
		})

		It("Should allow creation with the same RealmName for a different Keycloak in another namespace", func() {
			objInNs2 := &keycloakApi.KeycloakRealm{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-realm-ns2",
					Namespace: "ns2",
				},
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "test-realm", // Same RealmName as the existing one but in a different namespace
					KeycloakRef: common.KeycloakRef{
						Kind: keycloakApi.KeycloakKind,
						Name: "test-keycloak-2",
					},
				},
			}

			err := k8sClient.Create(ctx, objInNs2)
			Expect(err).ShouldNot(HaveOccurred(), "unexpected error when creating KeycloakRealm with same RealmName for a different Keycloak")
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, objInNs2))).Should(Succeed(), "failed to delete KeycloakRealm in ns2")
		})

		It("Should allow creation with the same RealmName and same Keycloak name in another namespace (namespaced kind)", func() {
			// The namespaced Keycloak kind resolves in the realm's own namespace, so
			// "test-keycloak" in ns2 is a different instance than "test-keycloak" in ns1.
			objInNs2 := &keycloakApi.KeycloakRealm{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-realm-ns2",
					Namespace: "ns2",
				},
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "test-realm",
					KeycloakRef: common.KeycloakRef{
						Kind: keycloakApi.KeycloakKind,
						Name: "test-keycloak", // Same KeycloakRef name, but resolved in ns2
					},
				},
			}

			err := k8sClient.Create(ctx, objInNs2)
			Expect(err).ShouldNot(HaveOccurred(), "unexpected error when creating KeycloakRealm referencing a namespaced Keycloak with the same name in a different namespace")
			Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, objInNs2))).Should(Succeed(), "failed to delete KeycloakRealm in ns2")
		})

		It("Should deny creation with the same RealmName for the same ClusterKeycloak across namespaces", func() {
			// ClusterKeycloak is cluster-scoped, so the same ref name across namespaces
			// targets the same instance and must conflict.
			clusterRealmNs1 := &keycloakApi.KeycloakRealm{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "cluster-realm-ns1",
					Namespace: "ns1",
				},
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "shared-realm",
					KeycloakRef: common.KeycloakRef{
						Kind: keycloakAlpha.ClusterKeycloakKind,
						Name: "shared-keycloak",
					},
				},
			}
			Expect(k8sClient.Create(ctx, clusterRealmNs1)).Should(Succeed(), "failed to create cluster-scoped KeycloakRealm in ns1")
			defer func() {
				Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, clusterRealmNs1))).Should(Succeed())
			}()

			clusterRealmNs2 := &keycloakApi.KeycloakRealm{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "cluster-realm-ns2",
					Namespace: "ns2",
				},
				Spec: keycloakApi.KeycloakRealmSpec{
					RealmName: "shared-realm",
					KeycloakRef: common.KeycloakRef{
						Kind: keycloakAlpha.ClusterKeycloakKind,
						Name: "shared-keycloak",
					},
				},
			}

			err := k8sClient.Create(ctx, clusterRealmNs2)
			Expect(err).Should(HaveOccurred(), "expected error when creating KeycloakRealm with same RealmName for the same ClusterKeycloak in a different namespace")
			Expect(err.Error()).To(ContainSubstring(`realm name "shared-realm" is already used by KeycloakRealm ns1/cluster-realm-ns1 targeting ClusterKeycloak/shared-keycloak`))
		})
	})

	Context("Internationalization duplicate fields (admission warning)", func() {
		It("returns a warning from ValidateCreate when both themes and localization toggles are set", func() {
			v := newFakeBackedRealmValidator()
			t := true
			realm := &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					Themes: &keycloakApi.RealmThemes{
						InternationalizationEnabled: &t, //nolint:staticcheck // covers the deprecated themes field
					},
					Localization: &keycloakApi.RealmLocalization{
						InternationalizationEnabled: &t,
					},
				},
			}
			warnings, err := v.ValidateCreate(context.Background(), realm)
			Expect(err).NotTo(HaveOccurred())
			Expect(warnings).To(HaveLen(1))
			Expect(warnings[0]).To(ContainSubstring("deprecated"))
			Expect(warnings[0]).To(ContainSubstring("spec.localization wins"))
		})

		It("returns no warning when only localization internationalizationEnabled is set", func() {
			v := newFakeBackedRealmValidator()
			t := true
			realm := &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					Themes: &keycloakApi.RealmThemes{},
					Localization: &keycloakApi.RealmLocalization{
						InternationalizationEnabled: &t,
					},
				},
			}
			warnings, err := v.ValidateCreate(context.Background(), realm)
			Expect(err).NotTo(HaveOccurred())
			Expect(warnings).To(BeEmpty())
		})

		It("returns a warning from ValidateUpdate when both toggles are set on the new object", func() {
			v := newFakeBackedRealmValidator()
			t := true
			oldRealm := &keycloakApi.KeycloakRealm{}
			newRealm := &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					Themes: &keycloakApi.RealmThemes{
						InternationalizationEnabled: &t, //nolint:staticcheck // covers the deprecated themes field
					},
					Localization: &keycloakApi.RealmLocalization{
						InternationalizationEnabled: &t,
					},
				},
			}
			warnings, err := v.ValidateUpdate(context.Background(), oldRealm, newRealm)
			Expect(err).NotTo(HaveOccurred())
			Expect(warnings).To(HaveLen(1))
		})
	})

	Context("Deprecated spec.users (admission warning)", func() {
		realmWithUsers := func() *keycloakApi.KeycloakRealm {
			return &keycloakApi.KeycloakRealm{
				Spec: keycloakApi.KeycloakRealmSpec{
					Users: []keycloakApi.User{ //nolint:staticcheck // covers the deprecated users field
						{Username: "alice@example.com", RealmRoles: []string{"developer"}},
					},
				},
			}
		}

		It("returns a warning from ValidateCreate when spec.users is set", func() {
			v := newFakeBackedRealmValidator()
			warnings, err := v.ValidateCreate(context.Background(), realmWithUsers())
			Expect(err).NotTo(HaveOccurred())
			Expect(warnings).To(HaveLen(1))
			Expect(warnings[0]).To(ContainSubstring("spec.users is deprecated"))
			Expect(warnings[0]).To(ContainSubstring("KeycloakRealmUser"))
		})

		It("returns a warning from ValidateUpdate when spec.users is set on the new object", func() {
			v := newFakeBackedRealmValidator()
			warnings, err := v.ValidateUpdate(context.Background(), &keycloakApi.KeycloakRealm{}, realmWithUsers())
			Expect(err).NotTo(HaveOccurred())
			Expect(warnings).To(HaveLen(1))
			Expect(warnings[0]).To(ContainSubstring("spec.users is deprecated"))
		})

		It("returns both warnings when spec.users and duplicate internationalization toggles are set", func() {
			v := newFakeBackedRealmValidator()
			t := true
			realm := realmWithUsers()
			realm.Spec.Themes = &keycloakApi.RealmThemes{
				InternationalizationEnabled: &t, //nolint:staticcheck // covers the deprecated themes field
			}
			realm.Spec.Localization = &keycloakApi.RealmLocalization{InternationalizationEnabled: &t}
			warnings, err := v.ValidateCreate(context.Background(), realm)
			Expect(err).NotTo(HaveOccurred())
			Expect(warnings).To(HaveLen(2))
		})
	})
})
