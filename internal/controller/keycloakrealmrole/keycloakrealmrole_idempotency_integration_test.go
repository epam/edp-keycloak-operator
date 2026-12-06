package keycloakrealmrole

import (
	"maps"
	"slices"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/testutils"
)

func idemRoleKey(name string) types.NamespacedName {
	return types.NamespacedName{Name: name, Namespace: ns}
}

func idemGetRoleCR(g Gomega, name string) *keycloakApi.KeycloakRealmRole {
	cr := &keycloakApi.KeycloakRealmRole{}
	g.Expect(k8sClient.Get(ctx, idemRoleKey(name), cr)).To(Succeed())

	return cr
}

// Merge patch: a typed Update erases an explicit empty spec.attributes.
func idemPatchRoleSpec(g Gomega, name string, mutate func(*keycloakApi.KeycloakRealmRoleSpec)) {
	cr := idemGetRoleCR(g, name)
	original := cr.DeepCopy()

	mutate(&cr.Spec)
	g.Expect(k8sClient.Patch(ctx, cr, client.MergeFrom(original))).To(Succeed())
}

func idemWaitRoleReady(name string) {
	Eventually(func(g Gomega) {
		cr := idemGetRoleCR(g, name)
		g.Expect(cr.Status.Value).To(Equal(common.StatusOK))
		g.Expect(cr.Status.ID).ShouldNot(BeEmpty())
	}, testutils.LongWait, interval).Should(Succeed())
}

func idemRemoveRoleCR(name string) {
	err := k8sClient.Delete(ctx, &keycloakApi.KeycloakRealmRole{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns},
	})
	if k8sErrors.IsNotFound(err) {
		return
	}

	Expect(err).ShouldNot(HaveOccurred())

	Eventually(func() bool {
		return k8sErrors.IsNotFound(k8sClient.Get(ctx, idemRoleKey(name), &keycloakApi.KeycloakRealmRole{}))
	}, testutils.LongWait, interval).Should(BeTrue())
}

func idemKeycloakRole(g Gomega, name string) *keycloakapi.RoleRepresentation {
	rep, _, err := keycloakApiClient.Roles.GetRealmRole(ctx, KeycloakRealmCR, name)
	g.Expect(err).ShouldNot(HaveOccurred())
	g.Expect(rep).ShouldNot(BeNil())

	return rep
}

var _ = Describe("KeycloakRealmRole idempotent reconcile", Ordered, func() {
	const (
		settle   = testutils.Settle
		longWait = testutils.LongWait
	)

	var (
		crName   = testutils.UniqueName("role-idem")
		k2Values = []string{"z", "a", "m", "b", "q"}
		recorder *testutils.AdminEventRecorder
	)

	// The role predicate drops annotation-only updates. Toggling spec.composite on a role without
	// composites triggers a reconcile and changes nothing Keycloak stores: composite is ignored on update.
	toggle := func() {
		idemPatchRoleSpec(Default, crName, func(s *keycloakApi.KeycloakRealmRoleSpec) {
			s.Composite = !s.Composite
		})
	}

	BeforeAll(func() {
		base := testutils.NewAdminEventRecorder(keycloakApiClient, KeycloakRealmCR)
		Expect(base.Enable(ctx)).To(Succeed())

		Expect(k8sClient.Create(ctx, &keycloakApi.KeycloakRealmRole{
			ObjectMeta: metav1.ObjectMeta{Name: crName, Namespace: ns},
			Spec: keycloakApi.KeycloakRealmRoleSpec{
				Name:        crName,
				Description: "d1",
				RealmRef:    common.RealmRef{Kind: keycloakApi.KeycloakRealmKind, Name: KeycloakRealmCR},
				Attributes: map[string][]string{
					"k1":    {"v1"},
					"k2":    slices.Clone(k2Values),
					"empty": {},
					"blank": {""},
				},
			},
		})).To(Succeed())
		DeferCleanup(func() { idemRemoveRoleCR(crName) })

		idemWaitRoleReady(crName)

		// Role admin events carry the role name in the resource path (roles/<name>), not the id.
		// The scope also matches roles/<name>/composites.
		recorder = base.Scoped("roles/" + crName)

		Eventually(func(g Gomega) {
			rep := idemKeycloakRole(g, crName)
			attrs := ptr.Deref(rep.Attributes, nil)

			g.Expect(ptr.Deref(rep.Description, "")).To(Equal("d1"))
			g.Expect(attrs).To(HaveKeyWithValue("k1", ConsistOf("v1")))
			g.Expect(attrs).To(HaveKeyWithValue("k2", ConsistOf(k2Values)))
			g.Expect(attrs).To(HaveKeyWithValue("blank", ConsistOf("")))
			g.Expect(attrs).ShouldNot(HaveKey("empty"))
		}, longWait, interval).Should(Succeed())
	})

	It("Should not write to Keycloak when only spec.composite changes", func() {
		Expect(recorder.WritesDuring(ctx, settle, toggle)).To(BeEmpty())
	})

	It("Should not write when only the order of attribute values changes in the spec", func() {
		Expect(recorder.WritesDuring(ctx, settle, func() {
			idemPatchRoleSpec(Default, crName, func(s *keycloakApi.KeycloakRealmRoleSpec) {
				slices.Reverse(s.Attributes["k2"])
			})
		})).To(BeEmpty())
	})

	It("Should repair out-of-band changes and then stay quiet", func() {
		// The drift write below lands in this window: the assertion proves the event log records writes.
		// The operator's repair write is not counted apart from it.
		Expect(recorder.WritesDuring(ctx, 0, func() {
			rep := idemKeycloakRole(Default, crName)
			attrs := maps.Clone(ptr.Deref(rep.Attributes, nil))
			attrs["extra"] = []string{"1"}
			rep.Description = ptr.To("drift")
			rep.Attributes = &attrs

			_, err := keycloakApiClient.Roles.UpdateRealmRole(ctx, KeycloakRealmCR, crName, *rep)
			Expect(err).ShouldNot(HaveOccurred())

			toggle()

			Eventually(func(g Gomega) {
				healed := idemKeycloakRole(g, crName)
				g.Expect(ptr.Deref(healed.Description, "")).To(Equal("d1"))
				g.Expect(ptr.Deref(healed.Attributes, nil)).ShouldNot(HaveKey("extra"))
			}, longWait, interval).Should(Succeed())
		})).ShouldNot(BeEmpty(), "admin event log recorded nothing for a known write")

		Expect(recorder.WritesDuring(ctx, settle, toggle)).To(BeEmpty())
	})

	It("Should apply a spec edit that removes an attribute and then stay quiet", func() {
		Expect(recorder.WritesDuring(ctx, 0, func() {
			idemPatchRoleSpec(Default, crName, func(s *keycloakApi.KeycloakRealmRoleSpec) {
				s.Description = "d2"
				delete(s.Attributes, "k1")
			})

			Eventually(func(g Gomega) {
				rep := idemKeycloakRole(g, crName)
				attrs := ptr.Deref(rep.Attributes, nil)

				g.Expect(ptr.Deref(rep.Description, "")).To(Equal("d2"))
				g.Expect(attrs).ShouldNot(HaveKey("k1"))
				g.Expect(attrs).To(HaveKey("k2"))
			}, longWait, interval).Should(Succeed())
		})).ShouldNot(BeEmpty(), "a spec edit must reach Keycloak")

		Expect(recorder.WritesDuring(ctx, settle, toggle)).To(BeEmpty())
	})

	It("Should not write when the attributes block is removed from the spec", func() {
		Expect(recorder.WritesDuring(ctx, settle, func() {
			idemPatchRoleSpec(Default, crName, func(s *keycloakApi.KeycloakRealmRoleSpec) {
				s.Attributes = nil
			})
		})).To(BeEmpty())

		Expect(ptr.Deref(idemKeycloakRole(Default, crName).Attributes, nil)).To(HaveKey("k2"))
	})

	It("Should clear attributes once for an explicit empty map and then stay quiet", func() {
		// A merge patch with {} is a no-op against a non-empty map: null removes a present block first.
		Expect(recorder.WritesDuring(ctx, 0, func() {
			for _, patch := range []string{`{"spec":{"attributes":null}}`, `{"spec":{"attributes":{}}}`} {
				cr := idemGetRoleCR(Default, crName)
				Expect(k8sClient.Patch(ctx, cr, client.RawPatch(types.MergePatchType, []byte(patch)))).To(Succeed())
			}

			Eventually(func(g Gomega) {
				g.Expect(ptr.Deref(idemKeycloakRole(g, crName).Attributes, nil)).To(BeEmpty())
			}, longWait, interval).Should(Succeed())
		})).ShouldNot(BeEmpty(), "an explicit empty attributes map must clear the live attributes")

		stored := &unstructured.Unstructured{}
		stored.SetGroupVersionKind(keycloakApi.GroupVersion.WithKind("KeycloakRealmRole"))
		Expect(k8sClient.Get(ctx, idemRoleKey(crName), stored)).To(Succeed())

		attrs, found, err := unstructured.NestedMap(stored.Object, "spec", "attributes")
		Expect(err).ShouldNot(HaveOccurred())
		Expect(found).To(BeTrue())
		Expect(attrs).To(BeEmpty())

		Expect(recorder.WritesDuring(ctx, settle, toggle)).To(BeEmpty())
	})
})
