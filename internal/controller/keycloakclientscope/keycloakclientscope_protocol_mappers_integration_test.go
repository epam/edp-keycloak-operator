package keycloakclientscope

import (
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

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

// Admin event log is the write oracle: a CLIENT_SCOPE UPDATE event proves a reconcile ran; protocol-mapper events prove writes.
var _ = Describe("KeycloakClientScope protocol mappers", Ordered, func() {
	const (
		crName       = "protocol-mappers-scope"
		absentCRName = "protocol-mappers-scope-absent"
		managed      = "pm-managed"
		byHand1      = "pm-by-hand-1"
		byHand2      = "pm-by-hand-2"
		byHand3      = "pm-by-hand-3"
		mapperType   = "oidc-hardcoded-claim-mapper"
		longWait     = testutils.LongWait
		mapperProto  = "openid-connect"
	)

	key := types.NamespacedName{Name: crName, Namespace: ns}
	absentKey := types.NamespacedName{Name: absentCRName, Namespace: ns}

	var (
		recorder *testutils.AdminEventRecorder
		scopeID  string
	)

	mapperEvents := func(events testutils.AdminEvents, ops ...string) testutils.AdminEvents {
		out := make(testutils.AdminEvents, 0, len(events))

		for _, e := range events {
			if strings.Contains(ptr.Deref(e.ResourcePath, ""), "protocol-mappers") &&
				slices.Contains(ops, ptr.Deref(e.OperationType, "")) {
				out = append(out, e)
			}
		}

		return out
	}

	scopeUpdates := func(events testutils.AdminEvents, id string) int {
		n := 0

		for _, e := range events {
			if ptr.Deref(e.OperationType, "") == "UPDATE" &&
				strings.HasSuffix(ptr.Deref(e.ResourcePath, ""), "client-scopes/"+id) {
				n++
			}
		}

		return n
	}

	// A converged scope emits no scope UPDATE on a plain nudge. Clearing observedGeneration
	// forces the scope PUT and returns after the reconcile has finished.
	forceReconcile := func(k types.NamespacedName) {
		Expect(testutils.ClearObservedGeneration(ctx, k8sClient, k, &keycloakApi.KeycloakClientScope{})).To(Succeed())
	}

	mapperNames := func(g Gomega, id string) []string {
		mappers, _, err := keycloakApiClient.ClientScopes.GetClientScopeProtocolMappers(ctx, KeycloakRealmCR, id)
		g.Expect(err).ShouldNot(HaveOccurred())

		out := make([]string, 0, len(mappers))
		for _, m := range mappers {
			out = append(out, ptr.Deref(m.Name, ""))
		}

		slices.Sort(out)

		return out
	}

	addByHand := func(id, name string) {
		_, err := keycloakApiClient.ClientScopes.CreateClientScopeProtocolMapper(ctx, KeycloakRealmCR, id,
			keycloakapi.ProtocolMapperRepresentation{
				Name:           ptr.To(name),
				Protocol:       ptr.To(mapperProto),
				ProtocolMapper: ptr.To(mapperType),
				Config: &map[string]string{
					"claim.name":         name,
					"claim.value":        "by-hand",
					"jsonType.label":     "String",
					"access.token.claim": "true",
				},
			})
		Expect(err).ShouldNot(HaveOccurred())
	}

	patchSpec := func(mutate func(spec *keycloakApi.KeycloakClientScopeSpec)) {
		cr := &keycloakApi.KeycloakClientScope{}
		Expect(k8sClient.Get(ctx, key, cr)).To(Succeed())

		original := cr.DeepCopy()
		mutate(&cr.Spec)
		Expect(k8sClient.Patch(ctx, cr, client.MergeFrom(original))).To(Succeed())
	}

	ready := func(g Gomega, k types.NamespacedName) {
		cr := &keycloakApi.KeycloakClientScope{}
		g.Expect(k8sClient.Get(ctx, k, cr)).To(Succeed())
		g.Expect(cr.Status.Value).To(Equal(common.StatusOK))
		g.Expect(cr.Status.ObservedGeneration).To(Equal(cr.Generation))
	}

	managedMapper := func() keycloakApi.ProtocolMapper {
		return keycloakApi.ProtocolMapper{
			Name:           managed,
			Protocol:       mapperProto,
			ProtocolMapper: mapperType,
			Config: map[string]string{
				"claim.name":         managed,
				"claim.value":        "managed",
				"jsonType.label":     "String",
				"access.token.claim": "true",
			},
		}
	}

	deleteScope := func(k types.NamespacedName) {
		cr := &keycloakApi.KeycloakClientScope{}
		if err := k8sClient.Get(ctx, k, cr); err == nil {
			Expect(k8sClient.Delete(ctx, cr)).To(Succeed())

			Eventually(func() bool {
				return k8sErrors.IsNotFound(k8sClient.Get(ctx, k, &keycloakApi.KeycloakClientScope{}))
			}, longWait, interval).Should(BeTrue())
		}
	}

	BeforeAll(func() {
		recorder = testutils.NewAdminEventRecorder(keycloakApiClient, KeycloakRealmCR)
		Expect(recorder.Enable(ctx)).To(Succeed())
	})

	AfterAll(func() {
		deleteScope(key)
		deleteScope(absentKey)
	})

	It("Should create the listed mapper", func() {
		cr := &keycloakApi.KeycloakClientScope{
			ObjectMeta: metav1.ObjectMeta{Name: crName, Namespace: ns},
			Spec: keycloakApi.KeycloakClientScopeSpec{
				Name:            crName,
				RealmRef:        common.RealmRef{Name: KeycloakRealmCR, Kind: keycloakApi.KeycloakRealmKind},
				Protocol:        mapperProto,
				Type:            keycloakApi.KeycloakClientScopeTypeNone,
				ProtocolMappers: &[]keycloakApi.ProtocolMapper{managedMapper()},
			},
		}
		Expect(k8sClient.Create(ctx, cr)).To(Succeed())

		Eventually(func(g Gomega) {
			ready(g, key)

			stored := &keycloakApi.KeycloakClientScope{}
			g.Expect(k8sClient.Get(ctx, key, stored)).To(Succeed())
			scopeID = stored.Status.ID
			g.Expect(scopeID).ShouldNot(BeEmpty())
			g.Expect(mapperNames(g, scopeID)).To(Equal([]string{managed}))
		}, longWait, interval).Should(Succeed())

		recorder = recorder.Scoped("client-scopes/" + scopeID)
	})

	It("Should remove a mapper added by hand while the list is set", func() {
		addByHand(scopeID, byHand1)
		forceReconcile(key)

		Eventually(func(g Gomega) {
			g.Expect(mapperNames(g, scopeID)).To(Equal([]string{managed}))
		}, longWait, interval).Should(Succeed())
	})

	It("Should clear every mapper with an empty list", func() {
		patchSpec(func(spec *keycloakApi.KeycloakClientScopeSpec) {
			spec.ProtocolMappers = ptr.To([]keycloakApi.ProtocolMapper{})
		})

		Eventually(func(g Gomega) {
			g.Expect(mapperNames(g, scopeID)).To(BeEmpty())
		}, longWait, interval).Should(Succeed())

		cr := &keycloakApi.KeycloakClientScope{}
		Expect(k8sClient.Get(ctx, key, cr)).To(Succeed())
		Expect(cr.Spec.ProtocolMappers).To(Equal(ptr.To([]keycloakApi.ProtocolMapper{})))
	})

	It("Should leave mappers alone when the field is removed", func() {
		patchSpec(func(spec *keycloakApi.KeycloakClientScopeSpec) {
			spec.ProtocolMappers = &[]keycloakApi.ProtocolMapper{managedMapper()}
		})

		Eventually(func(g Gomega) {
			ready(g, key)
			g.Expect(mapperNames(g, scopeID)).To(Equal([]string{managed}))
		}, longWait, interval).Should(Succeed())

		patchSpec(func(spec *keycloakApi.KeycloakClientScopeSpec) { spec.ProtocolMappers = nil })

		// The reconcile triggered by the patch must finish before the manual mapper exists.
		_, err := recorder.WritesDuring(ctx, 0, func() { forceReconcile(key) })
		Expect(err).ShouldNot(HaveOccurred())

		addByHand(scopeID, byHand2)

		events, err := recorder.WritesDuring(ctx, 0, func() { forceReconcile(key) })
		Expect(err).ShouldNot(HaveOccurred())

		Expect(scopeUpdates(events, scopeID)).To(BeNumerically(">", 0),
			"no CLIENT_SCOPE UPDATE recorded: the forced reconcile did not update the scope")
		Expect(mapperEvents(events, "CREATE", "UPDATE", "DELETE")).To(BeEmpty())

		Eventually(func(g Gomega) {
			ready(g, key)
			g.Expect(mapperNames(g, scopeID)).To(Equal([]string{byHand2, managed}))
		}, longWait, interval).Should(Succeed())
	})

	It("Should leave a mapper added by hand on a scope created without the field", func() {
		cr := &keycloakApi.KeycloakClientScope{
			ObjectMeta: metav1.ObjectMeta{Name: absentCRName, Namespace: ns},
			Spec: keycloakApi.KeycloakClientScopeSpec{
				Name:     absentCRName,
				RealmRef: common.RealmRef{Name: KeycloakRealmCR, Kind: keycloakApi.KeycloakRealmKind},
				Protocol: mapperProto,
				Type:     keycloakApi.KeycloakClientScopeTypeNone,
			},
		}
		Expect(k8sClient.Create(ctx, cr)).To(Succeed())

		var absentID string

		Eventually(func(g Gomega) {
			ready(g, absentKey)

			stored := &keycloakApi.KeycloakClientScope{}
			g.Expect(k8sClient.Get(ctx, absentKey, stored)).To(Succeed())
			absentID = stored.Status.ID
			g.Expect(absentID).ShouldNot(BeEmpty())
		}, longWait, interval).Should(Succeed())

		addByHand(absentID, byHand3)

		absentRecorder := recorder.Scoped("client-scopes/" + absentID)

		events, err := absentRecorder.WritesDuring(ctx, 0, func() { forceReconcile(absentKey) })
		Expect(err).ShouldNot(HaveOccurred())

		Expect(scopeUpdates(events, absentID)).To(BeNumerically(">", 0),
			"no CLIENT_SCOPE UPDATE recorded: the forced reconcile did not update the scope")
		Expect(mapperEvents(events, "CREATE", "UPDATE", "DELETE")).To(BeEmpty())

		Eventually(func(g Gomega) {
			ready(g, absentKey)
			g.Expect(mapperNames(g, absentID)).To(Equal([]string{byHand3}))
		}, longWait, interval).Should(Succeed())
	})
})
