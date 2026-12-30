package v1

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// A typed client sends every field without omitempty; only an unstructured object can leave one out.
var _ = Describe("KeycloakClient manifest without optional values", func() {
	DescribeTable("is admitted on create",
		func(manifest string) {
			obj := unstructuredKeycloakClient("clientId: client\nrealmRef: {name: test-realm}\n" + manifest)

			Expect(createClient(obj)).To(Succeed())
		},
		Entry("realm role without composite", `realmRoles: [{name: app-admin}]`),
		Entry("resource without displayName", `authorization: {resources: [{name: r}]}`),
		Entry("time policy without dates",
			`authorization: {policies: [{name: p, type: time, timePolicy: {hour: "9", hourEnd: "18"}}]}`),
	)
})
