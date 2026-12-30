package v1

import (
	"slices"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"go.yaml.in/yaml/v3"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"

	keycloakApi "github.com/epam/edp-keycloak-operator/api/v1"
	"github.com/epam/edp-keycloak-operator/pkg/testutils"
)

// The API server checks the schema after the defaulting webhook, which may write a missing field
// back as an empty string. spec.webUrl without spec.webOrigins makes the webhook change the object.
var _ = Describe("KeycloakClient identifiers", func() {
	// ID in a manifest stands for the identifier under test and is the last entry of its mapping.
	DescribeTable("must have a value",
		func(path, manifest string, refusedAt ...string) {
			field := path[strings.LastIndex(path, ".")+1:]
			errorPaths := append([]string{path}, refusedAt...)
			got := map[string]string{}
			want := map[string]string{}

			for value, identifier := range map[string]string{"missing": "", "empty": field + `: ""`} {
				for defaulter, webURL := range map[string]string{"unchanged": "", "changed": "https://example.com"} {
					key := value + " value, object " + defaulter + " by the defaulter"
					want[key] = "refused"

					obj := unstructuredKeycloakClient(strings.Replace(manifest, "ID", identifier, 1))
					Expect(unstructured.SetNestedField(obj.Object, webURL, "spec", "webUrl")).To(Succeed())

					err := k8sClient.Create(ctx, obj)

					switch {
					case err == nil:
						got[key] = "accepted"

						Expect(k8sClient.Delete(ctx, obj)).To(Succeed())
					case apierrors.IsInvalid(err) && slices.ContainsFunc(errorPaths, func(p string) bool {
						return strings.Contains(err.Error(), p+": ")
					}):
						got[key] = "refused"
					default:
						got[key] = err.Error()
					}
				}
			}

			Expect(got).To(Equal(want))
		},
		Entry("clientId", "spec.clientId",
			`{realmRef: {name: test-realm}, ID}`),
		Entry("resource name", "spec.authorization.resources[0].name",
			`{clientId: c, realmRef: {name: test-realm}, authorization: {resources: [{ID}]}}`),
		Entry("policy name", "spec.authorization.policies[0].name",
			`{clientId: c, realmRef: {name: test-realm}, authorization: {policies: [{type: time, timePolicy: {hour: "9"}, ID}]}}`),
		Entry("permission name", "spec.authorization.permissions[0].name",
			`{clientId: c, realmRef: {name: test-realm}, authorization: {permissions: [{type: resource, ID}]}}`),
		Entry("scope permission name", "spec.permission.scopePermissions[0].name",
			`{clientId: c, realmRef: {name: test-realm}, permission: {scopePermissions: [{ID}]}}`,
			// The CEL rule of spec.permission reports an empty value at the list.
			"spec.permission.scopePermissions"),
		Entry("role name", "spec.authorization.policies[0].rolePolicy.roles[0].name",
			`{clientId: c, realmRef: {name: test-realm}, authorization: {policies: [{name: p, type: role, rolePolicy: {roles: [{ID}]}}]}}`),
		Entry("group name", "spec.authorization.policies[0].groupPolicy.groups[0].name",
			`{clientId: c, realmRef: {name: test-realm}, authorization: {policies: [{name: p, type: group, groupPolicy: {groups: [{ID}]}}]}}`),
		Entry("client scope name", "spec.authorization.policies[0].clientScopePolicy.clientScopes[0].name",
			`{clientId: c, realmRef: {name: test-realm},
			  authorization: {policies: [{name: p, type: client-scope, clientScopePolicy: {clientScopes: [{ID}]}}]}}`),
		Entry("client role name", "spec.clientRolesV2[0].name",
			`{clientId: c, realmRef: {name: test-realm}, clientRolesV2: [{ID}]}`),
	)

	DescribeTable("refuse an empty authorization scope",
		func(webURL string) {
			obj := unstructuredKeycloakClient(`{clientId: c, realmRef: {name: test-realm}, authorization: {scopes: [""]}}`)
			Expect(unstructured.SetNestedField(obj.Object, webURL, "spec", "webUrl")).To(Succeed())

			err := k8sClient.Create(ctx, obj)

			Expect(apierrors.IsInvalid(err)).To(BeTrue(), "got %v", err)
			Expect(err).To(MatchError(ContainSubstring("spec.authorization.scopes[0]: ")))
		},
		Entry("when the defaulter changes nothing", ""),
		Entry("when the defaulter changes the object", "https://example.com"),
	)

	It("refuse an update that empties a scope permission name", func() {
		obj := unstructuredKeycloakClient(
			`{clientId: c, realmRef: {name: test-realm}, permission: {scopePermissions: [{name: view}]}}`)
		Expect(createClient(obj)).To(Succeed())

		err := updateSpec(obj, []any{map[string]any{"name": ""}}, "permission", "scopePermissions")

		Expect(apierrors.IsInvalid(err)).To(BeTrue(), "got %v", err)
	})

	DescribeTable("with a value are accepted",
		func(webURL string) {
			obj := unstructuredKeycloakClient(`
clientId: c
realmRef: {name: test-realm}
clientRolesV2: [{name: r}]
permission: {scopePermissions: [{name: view}]}
authorization:
  scopes: [view]
  resources: [{name: r}]
  permissions: [{name: p, type: resource}]
  policies:
    - {name: role, type: role, rolePolicy: {roles: [{name: r}]}}
    - {name: group, type: group, groupPolicy: {groups: [{name: g}]}}
    - {name: scope, type: client-scope, clientScopePolicy: {clientScopes: [{name: s}]}}
`)
			Expect(unstructured.SetNestedField(obj.Object, webURL, "spec", "webUrl")).To(Succeed())

			Expect(k8sClient.Create(ctx, obj)).To(Succeed())
			Expect(k8sClient.Delete(ctx, obj)).To(Succeed())
		},
		Entry("and the defaulter changes nothing", ""),
		Entry("and the defaulter changes the object", "https://example.com"),
	)
})

func unstructuredKeycloakClient(manifest string) *unstructured.Unstructured {
	spec := map[string]any{}
	ExpectWithOffset(1, yaml.Unmarshal([]byte(manifest), &spec)).To(Succeed())

	obj := &unstructured.Unstructured{Object: map[string]any{"spec": spec}}
	obj.SetAPIVersion(keycloakApi.GroupVersion.String())
	obj.SetKind("KeycloakClient")
	obj.SetName(testutils.UniqueName("manifest"))
	obj.SetNamespace("ns1")

	return obj
}
