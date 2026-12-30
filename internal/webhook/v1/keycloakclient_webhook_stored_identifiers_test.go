package v1

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
)

// The API server ratchets an update: a value that a stored object holds already and that does not
// change is not checked again. An atomic list, or a value under a CEL rule, counts as a whole.
var _ = Describe("KeycloakClient stored with an empty identifier", func() {
	It("accepts an update that keeps the empty value", func() {
		restoreCRD := relaxKeycloakClientCRD()

		withoutClientID := unstructuredKeycloakClient(`{clientId: "", realmRef: {name: test-realm}}`)
		withResource := unstructuredKeycloakClient(
			`{clientId: c, realmRef: {name: test-realm}, authorization: {resources: [{name: ""}]}}`)
		withScopePermission := unstructuredKeycloakClient(
			`{clientId: c, realmRef: {name: test-realm}, permission: {scopePermissions: [{name: "", policies: []}]}}`)
		withClientRole := unstructuredKeycloakClient(
			`{clientId: c, realmRef: {name: test-realm}, clientRolesV2: [{name: ""}]}`)
		operatorWritable := []*unstructured.Unstructured{withoutClientID, withResource, withScopePermission}

		for _, obj := range append(operatorWritable, withClientRole) {
			Expect(createClient(obj)).To(Succeed())
		}

		restoreCRD()

		By("changing another field next to an unchanged client role list")
		Expect(updateSpec(withClientRole, "description", "description")).To(Succeed())

		// The Go type omits the empty name, so the required rule refuses the write.
		By("writing the whole object with an unnamed client role")
		_, err := writeSecretRef(withClientRole)
		Expect(err).To(MatchError(ContainSubstring("spec.clientRolesV2[0].name: Required value")))

		By("writing the whole object, as the operator does for the secret reference")
		for _, obj := range operatorWritable {
			stored, err := writeSecretRef(obj)
			Expect(err).NotTo(HaveOccurred())

			stored.Status.Value = "OK"
			Expect(k8sClient.Status().Update(ctx, stored)).To(Succeed())
		}

		By("adding an entry next to the unnamed one in a list keyed by name")
		Expect(updateSpec(withResource, []any{map[string]any{"name": ""}, map[string]any{"name": "r"}},
			"authorization", "resources")).To(Succeed())

		By("changing an atomic value that holds the empty name")
		err = updateSpec(withScopePermission, []any{map[string]any{"name": ""}, map[string]any{"name": "view"}},
			"permission", "scopePermissions")
		Expect(apierrors.IsInvalid(err)).To(BeTrue(), "got %v", err)
	})
})

func writeSecretRef(obj *unstructured.Unstructured) (*keycloakApi.KeycloakClient, error) {
	stored := &keycloakApi.KeycloakClient{}
	ExpectWithOffset(1, k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), stored)).To(Succeed())
	stored.Spec.Secret = "$secret:key"

	return stored, k8sClient.Update(ctx, stored)
}

func updateSpec(obj *unstructured.Unstructured, value any, fields ...string) error {
	stored := obj.DeepCopy()
	ExpectWithOffset(1, k8sClient.Get(ctx, client.ObjectKeyFromObject(obj), stored)).To(Succeed())
	ExpectWithOffset(1, unstructured.SetNestedField(stored.Object, value, append([]string{"spec"}, fields...)...)).
		To(Succeed())

	return k8sClient.Update(ctx, stored)
}

func relaxKeycloakClientCRD() (restore func()) {
	crd := keycloakClientCRD()
	original := runtime.DeepCopyJSONValue(crd.Object["spec"])

	restore = func() {
		current := keycloakClientCRD()
		current.Object["spec"] = original
		Expect(k8sClient.Update(ctx, current)).To(Succeed())
		expectEmptyClientID(MatchError(apierrors.IsInvalid, "IsInvalid"))
	}

	DeferCleanup(restore)

	dropValueRules(crd.Object["spec"])
	Expect(k8sClient.Update(ctx, crd)).To(Succeed())
	expectEmptyClientID(Succeed())

	return restore
}

func keycloakClientCRD() *unstructured.Unstructured {
	crd := &unstructured.Unstructured{}
	crd.SetAPIVersion("apiextensions.k8s.io/v1")
	crd.SetKind("CustomResourceDefinition")
	ExpectWithOffset(2, k8sClient.Get(ctx, client.ObjectKey{Name: "keycloakclients.v1.edp.epam.com"}, crd)).
		To(Succeed())

	return crd
}

func dropValueRules(node any) {
	switch typed := node.(type) {
	case map[string]any:
		delete(typed, "minLength")
		delete(typed, "x-kubernetes-validations")

		for _, child := range typed {
			dropValueRules(child)
		}
	case []any:
		for _, child := range typed {
			dropValueRules(child)
		}
	}
}

// expectEmptyClientID waits until the API server serves a changed CRD.
func expectEmptyClientID(matcher types.GomegaMatcher) {
	EventuallyWithOffset(2, func() error {
		obj := unstructuredKeycloakClient(`{clientId: "", realmRef: {name: test-realm}}`)

		return k8sClient.Create(ctx, obj, client.DryRunAll)
	}).WithTimeout(30 * time.Second).Should(matcher)
}
