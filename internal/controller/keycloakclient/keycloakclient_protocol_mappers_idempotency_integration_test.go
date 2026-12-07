package keycloakclient

import (
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	k8sErrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/testutils"
)

// Idempotency suite for the KeycloakClient protocol mappers. Keycloak's admin event log is the write
// oracle: each mapper PUT emits one UPDATE on clients/<uuid>/protocol-mappers/models/<id>.
// pm-a carries access.tokenResponse.claim "false" (removed from the spec in one spec);
// pm-b carries access.tokenResponse.claim "" (Keycloak drops it, so the live mapper has no such key).
var _ = Describe("KeycloakClient protocol mappers idempotent reconcile", Ordered, func() {
	const (
		mapperType = "oidc-hardcoded-claim-mapper"
		tokenResp  = "access.tokenResponse.claim"
		settle     = testutils.Settle
		longWait   = testutils.LongWait
	)

	var (
		crName = testutils.UniqueName("idem-pm-client")
		crKey  = types.NamespacedName{Name: crName, Namespace: ns}

		recorder   *testutils.AdminEventRecorder
		clientUUID string
	)

	nudge := func() {
		Expect(testutils.Nudge(ctx, k8sClient, crKey, &keycloakApi.KeycloakClient{})).To(Succeed())
	}

	getCR := func(g Gomega) *keycloakApi.KeycloakClient {
		cr := &keycloakApi.KeycloakClient{}
		g.Expect(k8sClient.Get(ctx, crKey, cr)).To(Succeed())

		return cr
	}

	waitReady := func() {
		Eventually(func(g Gomega) {
			cr := getCR(g)
			g.Expect(cr.Status.Value).To(Equal(common.StatusOK))
			g.Expect(cr.Status.ObservedGeneration).To(Equal(cr.Generation))
		}, longWait, interval).Should(Succeed())
	}

	updateSpec := func(mutate func(*keycloakApi.KeycloakClient)) {
		Eventually(func(g Gomega) {
			cr := getCR(g)
			mutate(cr)
			g.Expect(k8sClient.Update(ctx, cr)).To(Succeed())
		}, longWait, interval).Should(Succeed())
	}

	liveMappers := func(g Gomega) map[string]keycloakapi.ProtocolMapperRepresentation {
		mappers, _, err := keycloakAdmin.Clients.GetClientProtocolMappers(ctx, KeycloakRealmCR, clientUUID)
		g.Expect(err).ShouldNot(HaveOccurred())

		out := make(map[string]keycloakapi.ProtocolMapperRepresentation, len(mappers))
		for _, m := range mappers {
			out[ptr.Deref(m.Name, "")] = m
		}

		return out
	}

	mapperIDs := func(g Gomega) map[string]string {
		ids := map[string]string{}
		for name, m := range liveMappers(g) {
			ids[name] = ptr.Deref(m.Id, "")
		}

		return ids
	}

	liveConfig := func(g Gomega, name string) map[string]string {
		m, ok := liveMappers(g)[name]
		g.Expect(ok).To(BeTrue(), "mapper %s must exist in Keycloak", name)

		return ptr.Deref(m.Config, nil)
	}

	updatesOn := func(events testutils.AdminEvents, mapperID string) int {
		n := 0

		for _, e := range events {
			if ptr.Deref(e.OperationType, "") == "UPDATE" &&
				strings.HasSuffix(ptr.Deref(e.ResourcePath, ""), "/protocol-mappers/models/"+mapperID) {
				n++
			}
		}

		return n
	}

	mapperSpec := func(name string, extra map[string]string) keycloakApi.ProtocolMapper {
		config := map[string]string{
			"claim.name":                name,
			"claim.value":               "v1",
			"jsonType.label":            "String",
			"access.token.claim":        "true",
			"id.token.claim":            "true",
			"userinfo.token.claim":      "true",
			"introspection.token.claim": "true",
		}

		for k, v := range extra {
			config[k] = v
		}

		return keycloakApi.ProtocolMapper{
			Name:           name,
			Protocol:       "openid-connect",
			ProtocolMapper: mapperType,
			Config:         config,
		}
	}

	BeforeAll(func() {
		recorder = testutils.NewAdminEventRecorder(keycloakAdmin, KeycloakRealmCR)
		Expect(recorder.Enable(ctx)).To(Succeed())
	})

	AfterAll(func() {
		cr := &keycloakApi.KeycloakClient{}
		if err := k8sClient.Get(ctx, crKey, cr); err == nil {
			Expect(k8sClient.Delete(ctx, cr)).To(Succeed())

			Eventually(func() bool {
				return k8sErrors.IsNotFound(k8sClient.Get(ctx, crKey, &keycloakApi.KeycloakClient{}))
			}, longWait, interval).Should(BeTrue())
		}
	})

	It("Should create the client with two protocol mappers", func() {
		cr := &keycloakApi.KeycloakClient{
			ObjectMeta: metav1.ObjectMeta{Name: crName, Namespace: ns},
			Spec: keycloakApi.KeycloakClientSpec{
				ClientId: crName,
				RealmRef: common.RealmRef{Name: KeycloakRealmCR, Kind: keycloakApi.KeycloakRealmKind},
				Public:   true,
				Enabled:  true,
				ProtocolMappers: &[]keycloakApi.ProtocolMapper{
					mapperSpec("pm-a", map[string]string{tokenResp: "false"}),
					mapperSpec("pm-b", map[string]string{tokenResp: ""}),
				},
			},
		}
		Expect(k8sClient.Create(ctx, cr)).To(Succeed())
		waitReady()

		uuid, err := keycloakAdmin.Clients.GetClientUUID(ctx, KeycloakRealmCR, crName)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(uuid).ShouldNot(BeEmpty())

		clientUUID = uuid
		recorder = recorder.Scoped("clients/" + clientUUID)

		Expect(mapperIDs(Default)).To(HaveLen(2))
		Expect(liveConfig(Default, "pm-a")).To(HaveKeyWithValue(tokenResp, "false"))
		Expect(liveConfig(Default, "pm-b")).ToNot(HaveKey(tokenResp))
	})

	It("Should not write to Keycloak on a nudge and keep mapper IDs stable", func() {
		before := mapperIDs(Default)

		Expect(recorder.WritesDuring(ctx, settle, nudge)).To(BeEmpty())
		Expect(mapperIDs(Default)).To(Equal(before), "mappers must not be recreated")
	})

	It("Should heal drift on one mapper and leave the other alone", func() {
		ids := mapperIDs(Default)

		events, err := recorder.WritesDuring(ctx, settle, func() {
			drifted := liveMappers(Default)["pm-a"]
			config := ptr.Deref(drifted.Config, nil)
			config["claim.value"] = "drifted"
			drifted.Config = &config

			_, putErr := keycloakAdmin.Clients.UpdateClientProtocolMapper(ctx, KeycloakRealmCR, clientUUID, ids["pm-a"], drifted)
			Expect(putErr).ShouldNot(HaveOccurred())

			nudge()

			Eventually(func(g Gomega) {
				g.Expect(liveConfig(g, "pm-a")).To(HaveKeyWithValue("claim.value", "v1"))
			}, longWait, interval).Should(Succeed())
		})
		Expect(err).ShouldNot(HaveOccurred())

		// >= 2: the manual PUT and the operator's repair.
		Expect(updatesOn(events, ids["pm-a"])).To(BeNumerically(">=", 2), "events:\n%s", events.GomegaString())
		Expect(updatesOn(events, ids["pm-b"])).To(BeZero(), "events:\n%s", events.GomegaString())
	})

	It("Should keep a key added by hand until the next spec edit", func() {
		const handKey = "added.by.hand"

		ids := mapperIDs(Default)

		added := liveMappers(Default)["pm-a"]
		config := ptr.Deref(added.Config, nil)
		config[handKey] = "x"
		added.Config = &config

		_, err := keycloakAdmin.Clients.UpdateClientProtocolMapper(ctx, KeycloakRealmCR, clientUUID, ids["pm-a"], added)
		Expect(err).ShouldNot(HaveOccurred())
		Expect(liveConfig(Default, "pm-a")).To(HaveKeyWithValue(handKey, "x"))

		Expect(recorder.WritesDuring(ctx, settle, nudge)).To(BeEmpty())
		Expect(liveConfig(Default, "pm-a")).To(HaveKeyWithValue(handKey, "x"))

		updateSpec(func(cr *keycloakApi.KeycloakClient) {
			(*cr.Spec.ProtocolMappers)[1].Config["claim.value"] = "v1-edited"
		})
		waitReady()

		Eventually(func(g Gomega) {
			g.Expect(liveConfig(g, "pm-a")).ToNot(HaveKey(handKey))
		}, longWait, interval).Should(Succeed())
	})

	It("Should update a mapper in place on a spec edit", func() {
		before := mapperIDs(Default)

		updateSpec(func(cr *keycloakApi.KeycloakClient) {
			(*cr.Spec.ProtocolMappers)[0].Config["claim.value"] = "v2"
		})
		waitReady()

		Eventually(func(g Gomega) {
			g.Expect(liveConfig(g, "pm-a")).To(HaveKeyWithValue("claim.value", "v2"))
		}, longWait, interval).Should(Succeed())

		Expect(mapperIDs(Default)).To(Equal(before), "mappers must be updated, not recreated")
	})

	It("Should drop a config key removed from the spec", func() {
		updateSpec(func(cr *keycloakApi.KeycloakClient) {
			delete((*cr.Spec.ProtocolMappers)[0].Config, tokenResp)
		})
		waitReady()

		Eventually(func(g Gomega) {
			g.Expect(liveConfig(g, "pm-a")).ToNot(HaveKey(tokenResp))
		}, longWait, interval).Should(Succeed())
	})

	It("Should not write to Keycloak after the edits settle", func() {
		Expect(recorder.WritesDuring(ctx, settle, nudge)).To(BeEmpty())
	})

	It("Should force a write of every listed mapper when observedGeneration is cleared", func() {
		ids := mapperIDs(Default)

		events, err := recorder.WritesDuring(ctx, 0, func() {
			Expect(testutils.ClearObservedGeneration(ctx, k8sClient, crKey, &keycloakApi.KeycloakClient{})).To(Succeed())
		})
		Expect(err).ShouldNot(HaveOccurred())

		Expect(updatesOn(events, ids["pm-a"])).To(BeNumerically(">=", 1), "events:\n%s", events.GomegaString())
		Expect(updatesOn(events, ids["pm-b"])).To(BeNumerically(">=", 1), "events:\n%s", events.GomegaString())
	})
})
