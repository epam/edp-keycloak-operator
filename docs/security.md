# Security considerations

## Trust boundary: Secret references

The operator reads Kubernetes Secrets with its own ServiceAccount: a namespaced Role by default, a
ClusterRole when `clusterReconciliationEnabled` is true. A custom resource that names a Secret makes the
operator read it on the author's behalf.

- A `$secretName:secretKey` reference resolves only from the namespace of the custom resource.
- Whoever may create or update a resource that resolves references can send any Secret of that
  namespace to an address the resource names.

Grant create and update on the kinds below only to principals that may already read Secrets in the
namespace. When a GitOps tool applies these resources, every committer to its source repository is an
author.

## Cluster-scoped Keycloak and realms

A ClusterKeycloak keeps admin credentials in the operator namespace. A resource that references a ClusterKeycloak or
a ClusterKeycloakRealm makes the operator act in that Keycloak with those credentials. `spec.allowedNamespaces` on
both kinds lists the namespaces whose resources may reference them.

- Unset: the operator namespace (`OPERATOR_NAMESPACE`) only.
- `[]`: no namespace.
- `[a, b]`: exactly `a` and `b`. The list replaces the default; list the operator namespace too when it must keep
  access.
- `["*"]`: every namespace, as in 1.36. It gives every namespace the admin login of the object: any principal that
  can create the referencing resources in any namespace acts in that Keycloak. `"*"` is valid only as the sole entry.
  The API server rejects `["*", "a"]`, `"a*"` and `"*a"`.
- Other entries are exact namespace names. The API server rejects an entry that is neither `"*"` nor a valid
  namespace name.

Which list governs a reference:

| Reference | List checked | Namespace checked |
|---|---|---|
| KeycloakRealm `spec.keycloakRef` to a ClusterKeycloak | ClusterKeycloak | the KeycloakRealm namespace |
| `spec.realmRef` to a ClusterKeycloakRealm (KeycloakClient, KeycloakRealmGroup, KeycloakRealmRole, KeycloakRealmRoleBatch, KeycloakRealmUser, KeycloakOrganization, KeycloakAuthFlow, KeycloakClientScope, KeycloakRealmComponent, KeycloakRealmIdentityProvider) | ClusterKeycloakRealm only | the resource namespace |
| `spec.realmRef` to a KeycloakRealm that uses a ClusterKeycloak | ClusterKeycloak | the KeycloakRealm namespace, which is the resource namespace |
| ClusterKeycloakRealm to its ClusterKeycloak | none | cluster-scoped, not checked |

A namespaced install is an operator whose `WATCH_NAMESPACE` lists namespace names only, with cluster resource
reconciliation off: Helm `clusterReconciliationEnabled: false`, the kustomize manifest, an OLM OwnNamespace,
SingleNamespace or MultiNamespace install. It denies every reference to a ClusterKeycloak or
ClusterKeycloakRealm, whatever its `spec.allowedNamespaces`; its webhooks do not check such references, and the
controller reports the denial in `status.value`. With a cluster-wide and a namespaced operator on one cluster, a
namespaced operator denies every cluster reference and reports `cluster reconciliation is disabled` in `status.value`,
also for resources a cluster-wide operator serves.

An operator whose `WATCH_NAMESPACE` holds patterns or exclusions, such as Helm `watchNamespaces: ["team-*"]`, reads
the cluster with a cluster role and serves cluster references from the namespaces it watches; `spec.allowedNamespaces`
still applies. It reconciles ClusterKeycloak and ClusterKeycloakRealm only with Helm `reconcileClusterResources: true`.
Keep the `WATCH_NAMESPACE` lists of operators on one cluster disjoint, and let only one of them reconcile cluster
resources.

Enforcement:

- The operator checks on every reconcile, before it reads credentials, sets an owner reference to a cluster object or
  calls Keycloak. A denied resource gets `namespace not allowed: ...` in `status.value` and is retried; the retry
  interval grows with each failure. An edit to the denied resource's spec, or an operator restart, triggers a reconcile
  sooner; editing the cluster object does not. No Keycloak write happens for it.
- With webhooks enabled, KeycloakRealm, KeycloakRealmGroup and KeycloakClient are also rejected at admission on
  create, and on an update that changes the reference. A reference to a cluster object that does not exist yet is
  admitted. The check in the operator does not depend on webhooks.
- KeycloakRealmRoleBatch has no check of its own. It can report OK and create or update its KeycloakRealmRole
  resources; each of them is checked and denied at its own reconcile.

A list change:

- The operator reads the cluster object from the API server at each check. The next check sees the new list.
- A reconcile that already passed the check finishes its writes.
- Resources are not re-queued on a list change. The check runs at the next reconcile of the resource: a spec change
  or a retry. An operator restart is one way to trigger reconciliation and refresh `status.value`; it is not needed
  for the new list to apply.

Deleting a denied resource does not call Keycloak.

- Denied since creation: the resource has no finalizer and is removed at once.
- Denied after it was allowed: the resource keeps its finalizer. A cluster-wide operator: add the namespace to the list
  first; the next reconcile deletes the Keycloak object and releases the finalizer. A namespaced operator: the resource
  keeps its finalizer until the operator runs cluster-wide or the finalizer is removed by hand. Removing the finalizer by
  hand leaves the Keycloak object in place.

Adding a namespace authorizes every resource in it: its other resources resume Keycloak writes at their next reconcile.

Listing a namespace trusts every principal that can create the referencing resources there as an administrator of the
realm, within the permissions of the cluster object's credential. Resources address Keycloak users and clients by name:
a resource takes over an existing object of that name, and deleting the resource deletes it, whoever created it.

Removing a namespace from the list stops new writes. Keycloak objects created before stay in place.

`allowedNamespaces` does not replace RBAC. It decides which namespaces may use the cluster object, not who may create
the referencing resources in them. Grant create and update on the namespaced kinds only to principals that may use
every cluster object their namespace is listed on. With OLM, the roles generated for the owned CRDs aggregate write
access on every namespaced kind into the `edit` and `admin` roles of the OperatorGroup target namespaces: list such a
namespace only when all of its editors may act in that Keycloak.

## Kinds by Secret use

| Use | Kinds | Where the value goes |
|---|---|---|
| No Secret read | KeycloakRealmRole, KeycloakRealmRoleBatch, KeycloakRealmGroup, KeycloakClientScope, KeycloakOrganization; any config without a reference | nowhere |
| Secret stored in Keycloak only | KeycloakClient (`spec.secret`), KeycloakRealmUser (password Secret) | Keycloak admin API; Keycloak does not send it on |
| Secret sent to an address in the spec | Keycloak, ClusterKeycloak (admin credentials → `spec.url`, routed by `spec.tlsServerName`); KeycloakRealm, ClusterKeycloakRealm (SMTP password → `spec.smtp.connection.host`); KeycloakRealmIdentityProvider, KeycloakRealmComponent, KeycloakAuthFlow (references in `config` → addresses in the same config) | the address the author writes |

The chart ships only viewer helper roles for KeycloakRealmIdentityProvider, KeycloakRealmComponent and
KeycloakAuthFlow; write access to them is an explicit grant.

## Destination allowlist

`allowedDestinationHosts` and `enforceDestinationAllowlist` (Helm values) restrict the addresses a
resolved Secret may reach. The list is empty by default: no policy, nothing logged.

- Checked: Keycloak `spec.url` and `spec.tlsServerName`, realm `spec.smtp.connection.host`, and the known address keys
  (`tokenUrl`, `connectionUrl`, ...) in identity provider, realm component and authenticator config.
- Not checked: other config keys, including every key of a custom provider. A reference in a credential key next
  to an address in such a key passes.
- With a non-empty list and `enforceDestinationAllowlist: false`, violations are logged and counted in
  `keycloak_operator_destination_violations_total`; set the list first, read the log, then enforce.

The operator follows no HTTP redirect from Keycloak, whatever the allowlist says. `spec.url` must be
the address that serves Keycloak directly.

The allowlist narrows the trust boundary above; it does not replace RBAC.

## Keycloak egress

Keycloak itself dials the addresses in identity provider, component and authenticator config. Restrict
Keycloak pod egress with a NetworkPolicy; the operator does not control it.

## Identity provider admin role mappers

Keycloak 26.8 returns 403 on a mapper create or update that grants an admin role or an admin group, unless the
identity provider config has `allowAdminRoleMapping` set to `true`.

- Set `spec.config.allowAdminRoleMapping: "true"` on the `KeycloakRealmIdentityProvider` that carries such a mapper.
- Setting or changing `allowAdminRoleMapping` requires the `manage-realm` role on the realm. Other identity provider
  and mapper writes require `manage-identity-providers`.
- The operator sends `spec.config` as the whole identity provider config. Omitting the key while Keycloak stores
  `true` counts as a change: without `manage-realm` every identity provider update returns 403; with it, the flag is
  disabled and the next mapper write returns 403. Keep the key in the spec while the mapper exists.
- A mapper's `identityProviderAlias` is deprecated. A value other than `spec.alias` fails the reconcile before any
  Keycloak write, so a mapper can no longer be pointed at another identity provider alias through
  `identityProviderAlias`. Omit the field.
- Keycloak 26.8 rejects a change of `providerId` on an existing identity provider.
