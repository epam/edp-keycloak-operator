package keycloakrealmuser

import (
	"fmt"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/epam/edp-keycloak-operator/api/common"
	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/client/keycloakapi"
	"github.com/epam/edp-keycloak-operator/pkg/testutils"
)

var _ = Describe("KeycloakRealmUser unset email, names and required actions", func() {
	var crdClient client.Client

	getCR := func(name string) *unstructured.Unstructured {
		got := &unstructured.Unstructured{}
		got.SetGroupVersionKind(keycloakApi.GroupVersion.WithKind("KeycloakRealmUser"))
		Expect(crdClient.Get(ctx, types.NamespacedName{Name: name, Namespace: ns}, got)).Should(Succeed())

		return got
	}

	keycloakUser := func(g Gomega, username string) *keycloakapi.UserRepresentation {
		u, _, err := keycloakApiClient.Users.FindUserByUsername(ctx, KeycloakRealmCR, username)
		g.Expect(err).ShouldNot(HaveOccurred())
		g.Expect(u).ShouldNot(BeNil())

		return u
	}

	setKeycloakStrings := func(username, firstName, lastName, email string) {
		u := keycloakUser(Default, username)
		u.FirstName = ptr.To(firstName)
		u.LastName = ptr.To(lastName)
		u.Email = ptr.To(email)

		_, err := keycloakApiClient.Users.UpdateUser(ctx, KeycloakRealmCR, *u.Id, *u)
		Expect(err).ShouldNot(HaveOccurred())
	}

	expectStrings := func(g Gomega, username, firstName, lastName, email string) {
		u := keycloakUser(g, username)
		g.Expect(ptr.Deref(u.FirstName, "")).Should(Equal(firstName))
		g.Expect(ptr.Deref(u.LastName, "")).Should(Equal(lastName))
		g.Expect(ptr.Deref(u.Email, "")).Should(Equal(email))
	}

	awaitReconciled := func(name string) {
		Eventually(func(g Gomega) {
			cr := &keycloakApi.KeycloakRealmUser{}
			g.Expect(k8sClient.Get(ctx, types.NamespacedName{Name: name, Namespace: ns}, cr)).Should(Succeed())
			g.Expect(cr.Status.Value).Should(Equal(common.StatusOK))
		}, timeout, interval).Should(Succeed())
	}

	awaitNudge := func(username, value string) {
		Eventually(func(g Gomega) {
			attrs := ptr.Deref(keycloakUser(g, username).Attributes, nil)
			g.Expect(attrs["nudge"]).Should(Equal([]string{value}))
		}, timeout, interval).Should(Succeed())
	}

	// nudge: merge-patch spec.attributesV2.nudge, wait until Keycloak holds it.
	nudge := func(name, username, value string) {
		patch := fmt.Sprintf(`{"spec":{"attributesV2":{"nudge":[%q]}}}`, value)
		Expect(crdClient.Patch(ctx, newUserCR(name, username, nil), client.RawPatch(types.MergePatchType, []byte(patch)))).
			Should(Succeed())

		awaitNudge(username, value)
	}

	BeforeEach(func() {
		scheme := runtime.NewScheme()
		Expect(keycloakApi.AddToScheme(scheme)).ShouldNot(HaveOccurred())

		var err error
		crdClient, err = client.New(cfg, client.Options{Scheme: scheme})
		Expect(err).ShouldNot(HaveOccurred())
	})

	It("Should keep email, firstName and lastName set in Keycloak when the spec omits them", func() {
		crName := testutils.UniqueName("unset-strings")
		email := crName + "@example.com"

		Expect(crdClient.Create(ctx, newUserCR(crName, crName, nil))).Should(Succeed())
		awaitReconciled(crName)
		nudge(crName, crName, "n1")

		setKeycloakStrings(crName, "Ext", "Person", email)

		nudge(crName, crName, "n2")
		expectStrings(Default, crName, "Ext", "Person", email)

		nudge(crName, crName, "n3")
		expectStrings(Default, crName, "Ext", "Person", email)
	})

	It("Should stop managing firstName once it is removed from the spec", func() {
		crName := testutils.UniqueName("unset-removed")
		email := crName + "@example.com"

		Expect(crdClient.Create(ctx, newUserCR(crName, crName, map[string]any{
			"firstName": "Set",
			"email":     email,
		}))).Should(Succeed())
		awaitReconciled(crName)

		Eventually(func(g Gomega) {
			g.Expect(ptr.Deref(keycloakUser(g, crName).FirstName, "")).Should(Equal("Set"))
		}, timeout, interval).Should(Succeed())

		nudge(crName, crName, "n1")

		patch := `[{"op":"remove","path":"/spec/firstName"},{"op":"add","path":"/spec/attributesV2/nudge","value":["n2"]}]`
		Expect(crdClient.Patch(ctx, newUserCR(crName, crName, nil), client.RawPatch(types.JSONPatchType, []byte(patch)))).
			Should(Succeed())
		awaitNudge(crName, "n2")

		setKeycloakStrings(crName, "Ext", "Person", email)

		nudge(crName, crName, "n3")
		expectStrings(Default, crName, "Ext", "Person", email)
	})

	It("Should clear firstName set in Keycloak when spec.firstName is an empty string", func() {
		crName := testutils.UniqueName("unset-empty")
		email := crName + "@example.com"

		Expect(crdClient.Create(ctx, newUserCR(crName, crName, map[string]any{
			"firstName": "",
		}))).Should(Succeed())
		awaitReconciled(crName)
		nudge(crName, crName, "n1")

		setKeycloakStrings(crName, "Ext", "Person", email)

		nudge(crName, crName, "n2")
		expectStrings(Default, crName, "", "Person", email)
	})

	It("Should keep empty strings through the operator's own full-object update", func() {
		crName := testutils.UniqueName("unset-migr")

		// The deprecated attributes field drives migrateAttributes, which writes the whole
		// object back with client.Update.
		Expect(crdClient.Create(ctx, newUserCR(crName, crName, map[string]any{
			"email":      "",
			"firstName":  "",
			"lastName":   "",
			"attributes": map[string]any{"department": "IT"},
		}))).Should(Succeed())
		awaitReconciled(crName)

		Eventually(func(g Gomega) {
			_, found, err := unstructured.NestedMap(getCR(crName).Object, "spec", "attributesV2")
			g.Expect(err).ShouldNot(HaveOccurred())
			g.Expect(found).Should(BeTrue(), "the attribute migration must have written the object back")
		}, timeout, interval).Should(Succeed())

		for _, field := range []string{"email", "firstName", "lastName"} {
			value, found, err := unstructured.NestedString(getCR(crName).Object, "spec", field)
			Expect(err).ShouldNot(HaveOccurred())
			Expect(found).Should(BeTrue(), "the migration write must not drop a stored empty %s", field)
			Expect(value).Should(BeEmpty())
		}
	})
})
