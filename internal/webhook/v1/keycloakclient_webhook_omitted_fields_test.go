package v1

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/testutils"
)

// A typed client sends every field without omitempty; only an unstructured object can leave one out.
var _ = Describe("KeycloakClient manifest without optional values", func() {
	DescribeTable("is admitted on create",
		func(manifest string) {
			obj := &unstructured.Unstructured{}
			obj.SetAPIVersion(keycloakApi.GroupVersion.String())
			obj.SetKind("KeycloakClient")

			spec := map[string]any{}
			Expect(yaml.Unmarshal([]byte(manifest), &spec)).To(Succeed())
			spec["clientId"] = "client"
			spec["realmRef"] = map[string]any{"name": "test-realm"}
			obj.Object["spec"] = spec
			obj.SetName(testutils.UniqueName("omitted"))
			obj.SetNamespace("ns1")

			Expect(k8sClient.Create(ctx, obj)).To(Succeed())
			DeferCleanup(func() { Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, obj))).To(Succeed()) })
		},
		Entry("realm role without composite", `realmRoles: [{name: app-admin}]`),
		Entry("resource without displayName", `authorization: {resources: [{name: r}]}`),
		Entry("time policy without dates",
			`authorization: {policies: [{name: p, type: time, timePolicy: {hour: "9", hourEnd: "18"}}]}`),
	)
})
