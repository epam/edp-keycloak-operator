package keycloakclient

import (
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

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

// Admin event log is the write oracle: a CLIENT UPDATE event proves a reconcile ran; protocol-mapper events prove writes.
var _ = Describe("KeycloakClient protocol mappers", Ordered, func() {
	const (
		crName      = "protocol-mappers-client"
		managed     = "pm-managed"
		byHand1     = "pm-by-hand-1"
		byHand2     = "pm-by-hand-2"
		mapperType  = "oidc-hardcoded-claim-mapper"
		settle      = testutils.Settle
		longWait    = testutils.LongWait
		mapperProto = "openid-connect"
	)

	key := types.NamespacedName{Name: crName, Namespace: ns}

	var (
		recorder   *testutils.AdminEventRecorder
		clientUUID string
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

	clientUpdates := func(events testutils.AdminEvents) int {
		n := 0

		for _, e := range events {
			if ptr.Deref(e.OperationType, "") == "UPDATE" &&
				strings.HasSuffix(ptr.Deref(e.ResourcePath, ""), "clients/"+clientUUID) {
				n++
			}
		}

		return n
	}

	// A converged client emits no client UPDATE on a plain nudge. Clearing observedGeneration
	// forces the client PUT and returns after the reconcile has finished.
	forceReconcile := func() {
		Expect(testutils.ClearObservedGeneration(ctx, k8sClient, key, &keycloakApi.KeycloakClient{})).To(Succeed())
	}

	mapperNames := func(g Gomega) []string {
		mappers, _, err := keycloakAdmin.Clients.GetClientProtocolMappers(ctx, KeycloakRealmCR, clientUUID)
		g.Expect(err).ShouldNot(HaveOccurred())

		out := make([]string, 0, len(mappers))
		for _, m := range mappers {
			out = append(out, ptr.Deref(m.Name, ""))
		}

		slices.Sort(out)

		return out
	}

	addByHand := func(name string) {
		_, err := keycloakAdmin.Clients.CreateClientProtocolMapper(ctx, KeycloakRealmCR, clientUUID,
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

	patchSpec := func(mutate func(spec *keycloakApi.KeycloakClientSpec)) {
		cr := &keycloakApi.KeycloakClient{}
		Expect(k8sClient.Get(ctx, key, cr)).To(Succeed())

		original := cr.DeepCopy()
		mutate(&cr.Spec)
		Expect(k8sClient.Patch(ctx, cr, client.MergeFrom(original))).To(Succeed())
	}

	conditionTrue := func(g Gomega) {
		cr := &keycloakApi.KeycloakClient{}
		g.Expect(k8sClient.Get(ctx, key, cr)).To(Succeed())
		g.Expect(cr.Status.Value).To(Equal(common.StatusOK))

		cond := meta.FindStatusCondition(cr.Status.Conditions, chain.ConditionProtocolMappersSynced)
		g.Expect(cond).NotTo(BeNil())
		g.Expect(cond.Status).To(Equal(metav1.ConditionTrue))
		g.Expect(cond.Reason).To(Equal(chain.ReasonProtocolMappersSynced))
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

	BeforeAll(func() {
		recorder = testutils.NewAdminEventRecorder(keycloakAdmin, KeycloakRealmCR)
		Expect(recorder.Enable(ctx)).To(Succeed())
	})

	AfterAll(func() {
		cr := &keycloakApi.KeycloakClient{}
		if err := k8sClient.Get(ctx, key, cr); err == nil {
			Expect(k8sClient.Delete(ctx, cr)).To(Succeed())

			Eventually(func() bool {
				return k8sErrors.IsNotFound(k8sClient.Get(ctx, key, &keycloakApi.KeycloakClient{}))
			}, longWait, interval).Should(BeTrue())
		}
	})

	It("Should create the listed mapper", func() {
		cr := &keycloakApi.KeycloakClient{
			ObjectMeta: metav1.ObjectMeta{Name: crName, Namespace: ns},
			Spec: keycloakApi.KeycloakClientSpec{
				ClientId:        crName,
				RealmRef:        common.RealmRef{Name: KeycloakRealmCR, Kind: keycloakApi.KeycloakRealmKind},
				Public:          true,
				Enabled:         true,
				ProtocolMappers: &[]keycloakApi.ProtocolMapper{managedMapper()},
			},
		}
		Expect(k8sClient.Create(ctx, cr)).To(Succeed())

		Eventually(func(g Gomega) {
			conditionTrue(g)

			var err error

			clientUUID, err = keycloakAdmin.Clients.GetClientUUID(ctx, KeycloakRealmCR, crName)
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(mapperNames(g)).To(Equal([]string{managed}))
		}, longWait, interval).Should(Succeed())

		recorder = recorder.Scoped(clientUUID)
	})

	It("Should remove a mapper added by hand", func() {
		addByHand(byHand1)
		forceReconcile()

		Eventually(func(g Gomega) {
			g.Expect(mapperNames(g)).To(Equal([]string{managed}))
		}, longWait, interval).Should(Succeed())
	})

	It("Should clear every mapper with an empty list", func() {
		patchSpec(func(spec *keycloakApi.KeycloakClientSpec) {
			spec.ProtocolMappers = ptr.To([]keycloakApi.ProtocolMapper{})
		})

		Eventually(func(g Gomega) {
			g.Expect(mapperNames(g)).To(BeEmpty())
		}, longWait, interval).Should(Succeed())

		cr := &keycloakApi.KeycloakClient{}
		Expect(k8sClient.Get(ctx, key, cr)).To(Succeed())
		Expect(cr.Spec.ProtocolMappers).To(Equal(ptr.To([]keycloakApi.ProtocolMapper{})))
	})

	It("Should leave mappers alone when the field is removed", func() {
		patchSpec(func(spec *keycloakApi.KeycloakClientSpec) {
			spec.ProtocolMappers = &[]keycloakApi.ProtocolMapper{managedMapper()}
		})

		Eventually(func(g Gomega) {
			g.Expect(mapperNames(g)).To(Equal([]string{managed}))
		}, longWait, interval).Should(Succeed())

		patchSpec(func(spec *keycloakApi.KeycloakClientSpec) { spec.ProtocolMappers = nil })

		// The reconcile triggered by the patch must finish before the manual mapper exists.
		_, err := recorder.WritesDuring(ctx, 0, forceReconcile)
		Expect(err).ShouldNot(HaveOccurred())

		addByHand(byHand2)

		events, err := recorder.WritesDuring(ctx, 0, forceReconcile)
		Expect(err).ShouldNot(HaveOccurred())

		Expect(clientUpdates(events)).To(BeNumerically(">", 0),
			"no CLIENT UPDATE recorded: the reconcile did not reach Keycloak within %s", settle)
		Expect(mapperEvents(events, "CREATE", "UPDATE", "DELETE")).To(BeEmpty())

		Eventually(func(g Gomega) {
			g.Expect(mapperNames(g)).To(Equal([]string{byHand2, managed}))
			conditionTrue(g)
		}, longWait, interval).Should(Succeed())
	})
})
