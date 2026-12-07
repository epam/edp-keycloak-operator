# Cluster objects serve the operator namespace by default

A namespaced resource may name a cluster object only from an allowed namespace of that cluster object, listed in its `spec.allowedNamespaces`. Unset means the operator namespace only; `[]` means none; `["*"]` means every namespace. A cluster object holds admin credentials, so a resource that uses it acts in that Keycloak as an administrator. The controller checks the namespace on every reconcile, before it reads credentials or calls Keycloak; a namespaced install denies every use of a cluster object.

Only the list of the cluster object that the resource names directly is checked:

- A `realmRef` to a ClusterKeycloakRealm: the ClusterKeycloakRealm list, for the namespace of the resource.
- A KeycloakRealm `keycloakRef` to a ClusterKeycloak: the ClusterKeycloak list, for the namespace of the KeycloakRealm. A resource with a `realmRef` to that KeycloakRealm is covered by the same check.
- A ClusterKeycloakRealm to its ClusterKeycloak: no list; both are cluster-scoped.

## Considered Options

- Every namespace by default (1.36 and earlier). Rejected: any principal that can create a resource in any namespace gets the admin access of every cluster object.
- Check at admission only. Rejected: webhooks are optional, and an admission check does not see a list change after the resource was admitted. The webhooks of KeycloakRealm, KeycloakRealmGroup and KeycloakClient add an early rejection only.

## Consequences

- The list of a ClusterKeycloak does not restrict access through a ClusterKeycloakRealm of it. To restrict a namespace from that Keycloak, restrict the lists of its ClusterKeycloakRealms too.
- The upgrade to 1.37 is breaking: a resource outside the operator namespace becomes a denied resource until its namespace is listed.
- Keycloak objects that resources from other namespaces created before 1.37 stay in Keycloak; removing a namespace from the list stops new writes only.
- A list change reaches a resource at its next reconcile; resources are not requeued on a change of the cluster object.
- `allowedNamespaces` does not replace RBAC: listing a namespace trusts every principal that can create resources there.
