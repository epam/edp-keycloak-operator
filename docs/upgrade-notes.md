# Upgrade

## From 1.37.x to 1.38.x

1.38.0 requires Kubernetes 1.34 or later, or OpenShift 4.21 or later.

Do the steps in this order. Replace the `KeycloakClient` CRD before the operator upgrade: `helm upgrade` does not upgrade CRDs.

| `keycloakclients` CRD | Operator | Result |
|---|---|---|
| 1.38 | 1.37 | Works: the state after step 2, and after an operator rollback. A missing or empty identifier (step 1) is refused. |
| 1.37 | 1.38 | Broken. A create or update that omits one of the optional fields below is refused with `Required value`. A confidential client without a `$name:key` reference in `spec.secret` that omits one of these fields, or holds it empty, does not reconcile: the operator cannot store the reference. |

**Optional fields**

These fields are optional in the 1.38 CRD. They need no change in manifests or stored objects.

- `spec.realmRoles[].composite`
- `spec.authorization.resources[].displayName`
- `spec.authorization.policies[].timePolicy.notBefore`
- `spec.authorization.policies[].timePolicy.notOnOrAfter`

A stored empty value of these fields can stay: the operator reads it as a missing field.

**Step 1. Give every identifier a value**

The 1.38 CRD refuses a missing or empty value in:

- `spec.clientId`
- each entry of `spec.authorization.scopes[]`
- `name` in `spec.clientRolesV2[]`
- `name` in `spec.authorization.resources[]`, `policies[]` and `permissions[]`
- `name` in `rolePolicy.roles[]`, `groupPolicy.groups[]` and `clientScopePolicy.clientScopes[]` of a policy
- `name` in `spec.permission.scopePermissions[]`

With the webhooks on (the default), 1.37 accepted a missing or empty value in these fields, except a missing `spec.clientRolesV2[].name`. Check manifests in Git and `helm template` output, for example a `clientId` that comes from a Helm value.

A client with a resource or an authorization scope named `""` reconciles in 1.37, and Keycloak holds that object with an empty name. When you set a name, the operator creates the named object and deletes the unnamed one; with `reconciliationStrategy: addOnly` the unnamed one stays.

This command prints the stored `KeycloakClient` resources with a missing or empty identifier:

```sh
kubectl get keycloakclients -A -o json | jq -r '.items[] | select([.spec.clientId, (.spec | (.clientRolesV2[]?, .permission.scopePermissions[]?, (.authorization | .resources[]?, .permissions[]?, (.policies[]? | ., .rolePolicy.roles[]?, .groupPolicy.groups[]?, .clientScopePolicy.clientScopes[]?))) | .name), .spec.authorization.scopes[]?] | any(. == null or . == "")) | "\(.metadata.namespace)/\(.metadata.name)"'
```

Set the value, or remove the entry. A resource that keeps an empty value accepts an update that leaves that value unchanged, except:

- `spec.clientRolesV2` and `spec.authorization.scopes`: an update that changes the list is refused.
- `spec.permission`: every change to it is refused until each scope permission has a name.
- A confidential client with an unnamed client role and without a `$name:key` reference in `spec.secret`: the operator cannot store the reference (`spec.clientRolesV2[0].name: Required value`, as in 1.37).

**Step 2. Replace the CRDs**

CRDs are cluster-wide: run once per cluster. Only `keycloakclients` changes its schema; the other CRDs change descriptions or nothing.

```sh
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_clusterkeycloakrealms.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_clusterkeycloaks.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_keycloakauthflows.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_keycloakclients.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_keycloakclientscopes.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_keycloakorganizations.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmcomponents.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmgroups.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmidentityproviders.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmrolebatches.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmroles.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealms.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmusers.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.38.0/deploy-templates/crds/v1.edp.epam.com_keycloaks.yaml
```

A `replace` that reports `NotFound`: run `kubectl create -f` with the same URL.

**Step 3. Upgrade the chart**

`<release>`: the Helm release name. `--reset-then-reuse-values` (Helm 3.14+) keeps your values and takes the defaults of new chart keys. If `helm get values <release> -n <namespace>` shows `image.tag`, add `--set image.tag=` to the upgrade.

```sh
helm repo update epamedp
helm upgrade <release> epamedp/keycloak-operator --version 1.38.0 -n <namespace> --reset-then-reuse-values
```

**Metrics and Go API**

- The work queues have priorities. `workqueue_depth` can have one series for each `priority` of a controller. Use `sum by (name)` in dashboards and alerts.
- Go programs that import `api/v1` or `api/v1alpha1`: `SchemeBuilder` is a `runtime.SchemeBuilder`. `SchemeBuilder.Register(&Type{})` and `SchemeBuilder.GroupVersion` do not compile. Use `AddToScheme` and `GroupVersion`. The module requires `k8s.io/*` v0.36 and controller-runtime v0.24.

## From 1.36.x to 1.37.x

Do the steps in this order. The 1.36 CRDs of `ClusterKeycloak` and `ClusterKeycloakRealm` prune `spec.allowedNamespaces`: write it only after step 3.

**Step 1. Inventory and review**

1.37.0 allows a cluster object only for the namespaces in its `spec.allowedNamespaces`; unset: the operator namespace only.
A resource in another namespace fails the reconcile with `namespace not allowed: ...` in `status.value`, is retried at an interval that grows with each failure, and writes nothing to Keycloak. An edit to the denied resource's spec, or an operator restart, triggers a reconcile sooner; editing the cluster object does not.
1.36.0 and earlier allowed every namespace.
A namespaced install (`WATCH_NAMESPACE` set: Helm `clusterReconciliationEnabled: false`, the kustomize manifest, OLM OwnNamespace or SingleNamespace) denies every reference to a cluster object, whatever its list. See [security.md](security.md).

Each command prints the cluster object and a namespace that references it. The operator namespace is included.

```sh
kubectl get keycloakrealms -A -o json | jq -r '.items[] | select(.spec.keycloakRef.kind == "ClusterKeycloak") | "\(.spec.keycloakRef.name) \(.metadata.namespace)"' | sort -u
kubectl get keycloakclients,keycloakrealmgroups,keycloakrealmroles,keycloakrealmrolebatches,keycloakrealmusers,keycloakauthflows,keycloakrealmcomponents,keycloakrealmidentityproviders,keycloakclientscopes,keycloakorganizations -A -o json | jq -r '.items[] | select(.spec.realmRef.kind == "ClusterKeycloakRealm") | "\(.spec.realmRef.name) \(.metadata.namespace)"' | sort -u
```

The first command lists the namespaces of `KeycloakRealm` resources, which the `ClusterKeycloak` list governs. The second lists the namespaces of resources with a `realmRef` to a `ClusterKeycloakRealm`, which the `ClusterKeycloakRealm` list governs.
A resource with a `realmRef` to a `KeycloakRealm` is covered by the first command, through that `KeycloakRealm`.

For each line, review the namespace; you write it in step 4.

- Unset list: only the operator namespace keeps access.
- A set list replaces that default: list every namespace that must keep access, the operator namespace too.
- Granting a namespace gives every principal that can create the referencing resources there the access of the cluster object. See [security.md](security.md).

**`KeycloakClient` with `defaultClientScopes` or `optionalClientScopes`**

`reconciliationStrategy: full` (the default) keeps exactly the listed scopes of that type; 1.36.x only added scopes. On the first reconcile of 1.37.0:

- A list that does not name a scope of that type unlinks it. This includes the scopes Keycloak links to a new client, for example on 26.8: `acr`, `basic`, `email`, `profile`, `roles`, `web-origins` (default) and `address`, `microprofile-jwt`, `offline_access`, `organization`, `phone` (optional), and `service_account` (default) of a client with `serviceAccount.enabled`.
- `[]` unlinks every scope of that type. 1.36.x could remove a stored `[]` from the resource: also check manifests in Git and `helm template` output. An absent field leaves the scopes of that type unchanged.
- A scope listed in one list and linked in the other type moves to the listed type in full mode when both lists are set. With the other list absent, or with `addOnly`, it stays, and the `ClientScopesSynced` message names it.
- `reconciliationStrategy: addOnly` links the listed scopes and unlinks none, as before.
- A name in both lists, an empty name, or a scope that does not exist in the realm fails the reconcile before any client scope change: `ClientScopesSynced` is `False`, and the later client steps (protocol mappers, service account, scope mappings, authorization, fine-grained permissions) do not run until the spec is fixed. A missing scope needs a `KeycloakClientScope`.

The first command lists the clients with a list in full mode; the second lists the clients that name a scope in both lists, in either strategy.

```sh
kubectl get keycloakclients -A -o json | jq -r '.items[] | select(.spec.reconciliationStrategy != "addOnly") | select(.spec.defaultClientScopes != null or .spec.optionalClientScopes != null) | "\(.metadata.namespace)/\(.metadata.name)"'
kubectl get keycloakclients -A -o json | jq -r '.items[] | select((.spec.defaultClientScopes // []) - ((.spec.defaultClientScopes // []) - (.spec.optionalClientScopes // [])) | length > 0) | "\(.metadata.namespace)/\(.metadata.name)"'
```

For each client, read its scopes in Keycloak (admin console: client, Client scopes) and edit the spec before step 5: add every scope to keep to its list (`service_account` for a service-account client), remove a name from one list, or set `reconciliationStrategy: addOnly`.

**Step 2. Scale every operator release to 0**

Run the scale command for every operator release on the cluster. Default `<name>`: `keycloak-operator`.

```sh
kubectl scale deployment <name> -n <namespace> --replicas=0
```

**Step 3. Replace the CRDs**

CRDs are cluster-wide: run once per cluster.

```sh
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_clusterkeycloakrealms.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_clusterkeycloaks.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_keycloakauthflows.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_keycloakclients.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_keycloakclientscopes.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_keycloakorganizations.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmcomponents.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmgroups.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmidentityproviders.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmrolebatches.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmroles.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealms.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmusers.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.37.0/deploy-templates/crds/v1.edp.epam.com_keycloaks.yaml
```

A `replace` that reports `NotFound`: run `kubectl create -f` with the same URL.

**Step 4. Write `spec.allowedNamespaces` and read it back**

For each cluster object from step 1, add the reviewed namespaces:

```yaml
spec:
  allowedNamespaces:
    - <namespace>
```

To keep the 1.36 behaviour for an object, set `["*"]`: every namespace may use it, and every namespace gets its admin login.
Write it after step 3:

```yaml
spec:
  allowedNamespaces:
    - "*"
```

A list written before step 3 is pruned by the 1.36 CRD; write it after the replace. Read it back:

```sh
kubectl get clusterkeycloak <name> -o jsonpath='{.spec.allowedNamespaces}'
kubectl get clusterkeycloakrealm <name> -o jsonpath='{.spec.allowedNamespaces}'
```

**Step 5. Upgrade the chart**

`<release>`: the Helm release name. `--reset-then-reuse-values` (Helm 3.14+) keeps your values and takes the defaults of new chart keys. `helm upgrade` sets the replica count from the chart values.

If `helm get values <release> -n <namespace>` shows `image.tag`, add `--set image.tag=` to the upgrade: the chart then uses its own version.

```sh
helm repo update epamedp
helm upgrade <release> epamedp/keycloak-operator --version 1.37.0 -n <namespace> --reset-then-reuse-values
```

After the upgrade, confirm the running image; the lists apply only to a 1.37 manager:

```sh
kubectl rollout status deployment/<name> -n <namespace>
kubectl get deployment <name> -n <namespace> -o jsonpath='{.spec.template.spec.containers[0].image}'
```

Deleting a denied resource does not call Keycloak. A resource denied since creation has no finalizer and is removed at once. A resource denied after it was allowed keeps its finalizer. Cluster-wide operator: add its namespace to the list first; this authorizes every reference from that namespace. Namespaced operator: the resource keeps its finalizer until the operator runs cluster-wide or the finalizer is removed by hand. Removing the finalizer by hand leaves the Keycloak object in place.

`spec.allowedNamespaces` stops new writes. It does not remove Keycloak objects that resources from other namespaces created under 1.36. After the upgrade, review each realm served by a cluster object:

- users with `realm-management` roles;
- confidential clients with a service account;
- users whose username, email or password changed without your action.

Remove what you did not create.

Behaviour by version pair:

| Operator | CRDs | Result |
|---|---|---|
| 1.37 | 1.37 | A cluster object serves the namespaces in its `spec.allowedNamespaces`; unset: the operator namespace only. |
| 1.37 | 1.36 | The API server prunes `spec.allowedNamespaces`, so every cluster object reads as unset: only the operator namespace is allowed, every other namespace is denied. A list or `[]` that you wrote is lost until the CRD is replaced. |
| 1.36 | 1.37 | The operator ignores the field: every namespace is still allowed until the operator is upgraded. |

Before you upgrade:

**`KeycloakClient` and `KeycloakRealmUser` with `reconciliationStrategy: addOnly`**

1.37.0 keeps the redirect URIs and web origins of such a `KeycloakClient`, and the identity provider links and required actions of such a `KeycloakRealmUser`, that the spec does not list.
`[]` in `redirectUris`, `webOrigins`, `identityProviders` or `requiredUserActions` changes nothing. A `webUrl` change leaves the old derived entries in place.
Before 1.37.0:

- `identityProviders` unlinked every provider the list did not name, also under `addOnly` (since 1.27.0);
- `requiredUserActions` removed every action the list did not name, also under `addOnly`;
- `redirectUris` and `webOrigins` were written as the whole list in every release, and `[]` cleared both lists (since 1.36.0).

Entries removed before the upgrade are not restored. To remove an entry, remove it from the spec and in Keycloak. A `webUrl`-derived entry comes back until `webUrl` is changed or the list is set.
`reconciliationStrategy: full` applies to the whole resource, not only these lists; removing the field sets it too, as `full` is the default. In 1.37.0 it removes every unlisted entry of every facet the spec sets and leaves a facet the spec omits alone; 1.36.x and earlier also remove the protocol mappers of a `KeycloakClient` without `spec.protocolMappers` (see "`KeycloakClient` without `spec.protocolMappers`" below). Review the facets before you switch:

- `clientRolesV2: []`, `associatedClientRoles: []` and a `KeycloakRealmUser` `attributesV2: {}` count as omitted.
- The deprecated `KeycloakClient` `clientRoles` is copied into an empty `clientRolesV2`.
- `clientRoles` of `serviceAccount`, `scopeMappings` and `KeycloakRealmUser` manage only the clients they name; `[]` there, or an entry without `roles`, changes nothing.
- A set `KeycloakClient` `authorization` removes every resource, scope, policy and permission it does not list, except `Default Resource`, `Default Policy` and `Default Permission`.
- An omitted `redirectUris` or `webOrigins` with `webUrl` set is written as the `webUrl`-derived entry; other entries are removed.
- `requiredUserActions` keeps an `UPDATE_PASSWORD` held in Keycloak.
- A client role that a non-empty `clientRolesV2` does not list is deleted. Keycloak deletes every assignment of the role with it: user and group mappings, scope mappings, its place in composite roles, `default-roles-<realm>` included, and its fine-grained admin permissions. Re-creating the role restores none of them.

```sh
kubectl get keycloakclients,keycloakrealmusers -A -o json | jq -r '.items[] | select(.spec.reconciliationStrategy == "addOnly") | "\(.kind) \(.metadata.namespace)/\(.metadata.name)"'
```

After you upgrade:

**`KeycloakClient` role composites that 1.36.x and earlier removed under `addOnly`**

With `reconciliationStrategy: addOnly`, earlier releases removed composites of `spec.clientRolesV2` roles that `associatedClientRoles` did not list:

- 1.33.0 to 1.36.x: for each role with a non-empty `associatedClientRoles`.
- 1.29.0 to 1.32.x: for each role; a role with an empty or omitted `associatedClientRoles` lost all its composites.

1.37.0 keeps them. The removed composites stay removed. Under `addOnly`, a name removed from `associatedClientRoles` stays a composite in Keycloak. Remove it in Keycloak: `GET /admin/realms/<realm>/clients?clientId=<clientId>` returns a list; its first element holds the client `id`. `GET /admin/realms/<realm>/clients/<id>/roles/<role>/composites`, `<role>` URL-encoded, lists the composites of every realm and client; match on `name` and `containerId` for its `id`. `DELETE` on the same path with the body `[{"id":"<composite-id>"}]` removes one.
Do not set `reconciliationStrategy: full` or remove the field (`full` is the default) to remove a composite. `full` deletes every client role that a non-empty `clientRolesV2` does not list, with every assignment of it (see the `addOnly` note under "Before you upgrade"). It removes composites only of a role whose `associatedClientRoles` is not empty, and then every composite the list does not name, realm roles and roles of other clients too.

```sh
kubectl get keycloakclients -A -o json | jq -r '.items[] | select(.spec.reconciliationStrategy == "addOnly") | .metadata as $m | .spec.clientRolesV2[]? | "\($m.namespace)/\($m.name) \(.name) \((.associatedClientRoles // []) | length)"'
```

Each line is `namespace/name role listed-composites`. A size of 0 matters only for an upgrade from 1.32.x or earlier.

Check the composites of each listed role in Keycloak. Add the missing ones back in Keycloak. A role of the same client can also go into `associatedClientRoles`.

**`KeycloakClient` without `spec.protocolMappers`**

1.36.0 and earlier removed every protocol mapper of such a client unless `reconciliationStrategy` was `addOnly`, also mappers added in Keycloak. 1.37.0 does not manage an omitted list: the mappers stay removed. Removing the field from a spec keeps the mappers it created. Write `protocolMappers: []` to remove all; Helm drops `[]`: pass `--set-json`.

```sh
kubectl get keycloakclients -A -o json | jq -r '.items[] | select(.spec.protocolMappers == null and .spec.reconciliationStrategy != "addOnly") | "\(.metadata.namespace)/\(.metadata.name)"'
```

The query also lists clients that had no protocol mappers to lose. Check the protocol mappers of each listed client in Keycloak. Add the missing mappers in Keycloak, or list in `spec.protocolMappers` every mapper the client keeps: a set list removes the mappers it does not name unless `reconciliationStrategy` is `addOnly`.

**`KeycloakClient` protocol mapper writes**

1.36.x and earlier removed config keys added in Keycloak to a listed mapper; 1.33.0 to 1.36.x also wrote every listed mapper on every reconcile. 1.37.0 writes a listed mapper only when a listed field differs or the spec changes. A key added in Keycloak to a listed mapper stays until the next spec edit.

A cleared or stale `status.observedGeneration` writes every listed mapper once. A `protocol` change of an existing mapper is not applied: Keycloak keeps the old `protocol`; delete and re-create the mapper. Values of `userinfo.token.claim` and `introspection.token.claim` other than lowercase `true` or `false` are written on every reconcile; use lowercase.

**`KeycloakRealm` user profile writes** ([#500](https://github.com/epam/edp-keycloak-operator/issues/500))

1.36.x and earlier wrote the realm user profile on every reconcile when an attribute omitted `permissions.edit`, `permissions.view`, `required.roles`, `required.scopes` or `selector.scopes`, listed a `permissions`, `required` or `selector` list in another order than Keycloak keeps it, or listed an entry twice. An omitted `permissions.edit` or `permissions.view` also logged an admin UPDATE event in Keycloak on each reconcile. 1.37.0 writes the user profile only when it differs from the spec. No action required.

**`KeycloakClientScope` without `spec.protocolMappers`**

1.36.0 and earlier removed every protocol mapper of such a client scope, also mappers added in Keycloak. 1.37.0 does not manage an omitted list. It does not restore the mappers that earlier versions removed. Removing the field from a spec keeps the mappers it created. Write `protocolMappers: []` to remove all; Helm drops `[]`: pass `--set-json`.

```sh
kubectl get keycloakclientscopes -A -o json | jq -r '.items[] | select(.spec.protocolMappers == null) | "\(.metadata.namespace)/\(.metadata.name)"'
```

The query also lists client scopes that had no protocol mappers to lose. Check the protocol mappers of each listed client scope in Keycloak. Add the missing mappers in Keycloak, or list in `spec.protocolMappers` every mapper the client scope keeps: a set list removes the mappers it does not name.

**`KeycloakRealmUser` without `spec.email`, `spec.firstName` or `spec.lastName`** ([#515](https://github.com/epam/edp-keycloak-operator/issues/515))

1.36.x and earlier cleared an omitted value on each reconcile, also when it was set in Keycloak. 1.37.0 does not change an omitted value of an existing user. Values cleared by earlier versions stay cleared. Removing the field from a spec keeps the last value in Keycloak. An empty string clears the value; it fails when the realm user profile requires the attribute.

```sh
kubectl get keycloakrealmusers -A -o json | jq -r '.items[] | select(.spec.email == null or .spec.firstName == null or .spec.lastName == null) | "\(.metadata.namespace)/\(.metadata.name)"'
```

Check each listed user in Keycloak. Set the values in the spec or in Keycloak.

A resource that stores `""` keeps clearing the value on each reconcile. Remove the key from the manifest to stop managing the value.

```sh
kubectl get keycloakrealmusers -A -o json | jq -r '.items[] | select(.spec.email == "" or .spec.firstName == "" or .spec.lastName == "") | "\(.metadata.namespace)/\(.metadata.name)"'
```

**`KeycloakRealmUser` without `spec.requiredUserActions`** ([#515](https://github.com/epam/edp-keycloak-operator/issues/515))

1.36.x and earlier removed every other required action of a user that held `UPDATE_PASSWORD`, for example after a temporary password. 1.37.0 does not manage an omitted list: removed actions stay removed. Removing the field from a spec keeps the actions. Write `requiredUserActions: []` to remove all except `UPDATE_PASSWORD` held in Keycloak; Helm drops `[]`: pass `--set-json`.

```sh
kubectl get keycloakrealmusers -A -o json | jq -r '.items[] | select(.spec.requiredUserActions == null) | "\(.metadata.namespace)/\(.metadata.name)"'
```

The query also lists users that had no actions to lose. Check the required actions of each listed user in Keycloak, mainly users that had a temporary password.

**`KeycloakRealm` and `ClusterKeycloakRealm` with a flow binding** ([#503](https://github.com/epam/edp-keycloak-operator/issues/503))

1.37.0 binds a changed flow only when a top-level flow of that alias exists in the realm. An alias of a sub-flow or of `saml ecp` fails the reconcile with a `top-level authentication flows ... not found` message, and no flow binding of that realm changes until the spec is fixed. An unchanged binding is not checked: a binding that names a sub-flow stays while Keycloak keeps it; once it is changed in Keycloak, the operator cannot restore it and fails every reconcile until the spec names a top-level flow.

`KeycloakRealm.spec.browserFlow: ""` no longer fails the reconcile: it leaves the binding unchanged.

Deleting a top-level `KeycloakAuthFlow` that a realm binds as other than the browser flow now fails with a message naming the binding, before any change in Keycloak. Bind another flow in the realm first; the next retry deletes the flow. A flow used by a client override or an identity provider still gets Keycloak's HTTP 500 without a reason.

On `KeycloakRealm`, the flow bindings run after the user profile and email, as on `ClusterKeycloakRealm`. A missing flow no longer holds up the user profile and email; a failing user profile or email configuration holds up the flow bindings. While a bound flow is missing after a spec edit, each failed retry writes the SMTP settings again: one realm `UPDATE` admin event per retry.

```sh
kubectl get keycloakrealms -A -o json | jq -r '.items[] | select(.spec.browserFlow != null) | "\(.metadata.namespace)/\(.metadata.name) \(.spec.browserFlow)"'
kubectl get clusterkeycloakrealms -o json | jq -r '.items[] | select((.spec.authenticationFlows.browserFlow // "") != "") | "\(.metadata.name) \(.spec.authenticationFlows.browserFlow)"'
```

Check that each listed alias names a top-level flow: admin console, Authentication.

## From 1.35.x to 1.36.x

Keycloak 26.4 to 26.8 (1.35: 26.4 to 26.7). Requires Kubernetes 1.32+ or OpenShift 4.19+; `helm upgrade` fails on older clusters.

Do the checks under "Before you upgrade" first.

Scale the operator to 0, then run these commands to update the CRDs before applying the upgrade.
CRDs are cluster-wide: run once per cluster.
Run the scale command for every operator release on the cluster. Default `<name>`: `keycloak-operator`.

```sh
kubectl scale deployment <name> -n <namespace> --replicas=0
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_clusterkeycloakrealms.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_clusterkeycloaks.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_keycloakauthflows.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_keycloakclients.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_keycloakclientscopes.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_keycloakorganizations.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmcomponents.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmgroups.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmidentityproviders.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmrolebatches.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmroles.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealms.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_keycloakrealmusers.yaml
kubectl replace -f https://raw.githubusercontent.com/epam/edp-keycloak-operator/v1.36.0/deploy-templates/crds/v1.edp.epam.com_keycloaks.yaml
```

A `replace` that reports `NotFound`: run `kubectl create -f` with the same URL.

Upgrade the chart. `<release>`: the Helm release name. `--reset-then-reuse-values` (Helm 3.14+) keeps your values and takes the defaults of new chart keys. `helm upgrade` sets the replica count from the chart values.

```sh
helm repo update epamedp
helm upgrade <release> epamedp/keycloak-operator --version 1.36.0 -n <namespace> --reset-then-reuse-values
```

Old CRDs prune new fields, for example `KeycloakOrganization` `spec.domainsV2`, `Keycloak` and `ClusterKeycloak` `spec.tlsServerName` and `status.value`, and `status.observedGeneration`.

Before you upgrade:

**`KeycloakClient` with `redirectUris: []` or `webOrigins: []`** ([#413](https://github.com/epam/edp-keycloak-operator/issues/413))

1.36.0 sends `[]` to Keycloak and clears the list. Login and CORS fail for the client. 1.35.0 read `[]` as a missing field. 1.35.0 can remove `[]` from the stored resource. Also check manifests in Git and `helm template` output.

```sh
kubectl get keycloakclients -A -o json | jq -r '.items[] | select(.spec.redirectUris == [] or .spec.webOrigins == []) | "\(.metadata.namespace)/\(.metadata.name)"'
```

Remove the key to derive the list from `webUrl`, write the list to keep a fixed list, keep `[]` to clear it (from 1.37.0, `[]` clears the lists only with `reconciliationStrategy: full`).

**`KeycloakRealmComponent` with `parentRef`** ([#423](https://github.com/epam/edp-keycloak-operator/issues/423))

Kind `KeycloakRealmComponent`: `parentRef.name` is the `metadata.name` of the parent CR in the same namespace. 1.33.0 to 1.35.0 used the Keycloak name of the parent component.
Kind `KeycloakRealm` (default): `parentRef.name` must equal `spec.realmRef.name`.
A child that does not resolve shows the error in `status.value` and is retried every 30 seconds.

```sh
kubectl get keycloakrealmcomponents -A -o json | jq -r '(.items | map("\(.metadata.namespace)/\(.metadata.name)")) as $crs | .items[] | select(.spec.parentRef != null) | select(if (.spec.parentRef.kind // "KeycloakRealm") == "KeycloakRealm" then .spec.parentRef.name != .spec.realmRef.name else ("\(.metadata.namespace)/\(.spec.parentRef.name)" | IN($crs[]) | not) end) | "\(.metadata.namespace)/\(.metadata.name)"'
```

Set `parentRef.name` of each listed component to the parent CR name, or to `spec.realmRef.name`.

**`KeycloakAuthFlow` config values that start with `$`** ([#407](https://github.com/epam/edp-keycloak-operator/issues/407))

`authenticatorConfig.config` values that start with `$` are Secret references (`$secretName:secretKey`). A value such as `$abc` fails the reconcile and Keycloak keeps the old value. There is no escape syntax. 1.35.0 sent it as text.

```sh
kubectl get keycloakauthflows -A -o json | jq -r '.items[] | select([.spec.authenticationExecutions[]?.authenticatorConfig.config // {} | .[] | select(startswith("$") and (startswith("${") | not) and (test("^\\$[^:]+:[^:]+$") | not))] | length > 0) | "\(.metadata.namespace)/\(.metadata.name)"'
```

Change the value of each listed flow to a Secret reference.
With `allowedDestinationHosts` set, the operator also checks destination values in `authenticatorConfig.config`: add the hosts of your auth flows to the list. See [security.md](security.md).

**`KeycloakRealm` and `ClusterKeycloakRealm` with duplicate list entries**

`localization.supportedLocales`, `realmEventConfig.enabledEventTypes` and `realmEventConfig.eventsListeners` are sets. The API server rejects a duplicate entry. Stored duplicates stay accepted.

```sh
for k in keycloakrealms clusterkeycloakrealms; do kubectl get $k -A -o json | jq -r '.items[] | select([.spec.localization.supportedLocales, .spec.realmEventConfig.enabledEventTypes, .spec.realmEventConfig.eventsListeners | select(. != null) | length != (unique | length)] | any) | "\(.kind) \(.metadata.namespace // "-")/\(.metadata.name)"'; done
```

Remove the duplicates from the listed resources and from their manifests in Git.

**`KeycloakOrganization` with `spec.domains`**

The operator copies `domains` to `domainsV2` once and reads only `domainsV2` afterwards. An entry with an empty name fails the migration.
Remove the empty entry. Move the list to `domainsV2` in the manifests in Git.

**Empty or blank `clientId` in `clientRoles`, empty or blank `compositesClientRoles` keys**

The API server rejects an empty `clientId` in `KeycloakRealmUser` and `KeycloakRealmGroup` `clientRoles` and in `KeycloakClient` `serviceAccount.clientRoles` and `scopeMappings.clientRoles`. It accepts a blank `clientId` (spaces only) and an empty or blank `compositesClientRoles` key. 1.36.0 fails the reconcile of such an entry or key.
1.33.0 to 1.35.0 used the first client of the realm (lowest `clientId`) for them.

```sh
for k in keycloakrealmusers keycloakrealmgroups; do kubectl get $k -A -o json | jq -r '.items[] | select([.spec.clientRoles[]? | select((.clientId // "") | test("^\\s*$"))] | length > 0) | "\(.kind) \(.metadata.namespace)/\(.metadata.name)"'; done
kubectl get keycloakclients -A -o json | jq -r '.items[] | select([.spec.serviceAccount.clientRoles[]?, .spec.scopeMappings.clientRoles[]? | select((.clientId // "") | test("^\\s*$"))] | length > 0) | "\(.kind) \(.metadata.namespace)/\(.metadata.name)"'
kubectl get keycloakrealmroles -A -o json | jq -r '.items[] | select(.spec.compositesClientRoles // {} | any(keys[]; test("^\\s*$"))) | "\(.kind) \(.metadata.namespace)/\(.metadata.name)"'
```

Set `clientId` in the listed resources, and set or remove the blank key in the listed roles, in the cluster and in Git. A later change to the list is rejected while the entry is empty.
For each listed user and service account, find the first client with `GET /admin/realms/<realm>/clients?first=0&max=1`. In Keycloak, remove the roles of that client that you did not assign, and assign again the roles that a `roles: []` entry removed. The operator does neither.
For a listed role, the operator removes the composites from that client after you fix the key. With `composite: false` instead, remove them by hand.

**`KeycloakRealmIdentityProvider` with `mappers[].identityProviderAlias`**

1.36.0 fails the reconcile before any Keycloak write when a mapper sets `identityProviderAlias` other than `spec.alias`. The field is deprecated. The identity provider is not created or updated while the field is set.
On Keycloak 26.4 to 26.7, 1.35.0 and earlier created such a mapper under the other alias `<X>`. It stays in Keycloak.

```sh
kubectl get keycloakrealmidentityproviders -A -o json | jq -r '.items[] | select(.spec.alias as $a | [.spec.mappers[]? | select((.identityProviderAlias // "") != "" and .identityProviderAlias != $a)] | length > 0) | "\(.metadata.namespace)/\(.metadata.name)"'
```

```sh
kubectl get keycloakrealmidentityproviders -A -o json | jq -r '.items[] | select([.spec.mappers[]? | select((.identityProviderAlias // "") != "")] | length > 0) | "\(.metadata.namespace)/\(.metadata.name)"'
```

First query: affected resources. Second query: every resource that sets the field.
Step 1, both lists: remove `identityProviderAlias` from each mapper in the resource and in Git, before step 2.
Step 2, first list, Keycloak 26.4 to 26.7: delete the orphan mapper under `<X>`.
If an identity provider with alias `<X>` exists, list its mappers with `GET /admin/realms/<realm>/identity-provider/instances/<X>/mappers`, then delete the one with the name from the resource with `DELETE /admin/realms/<realm>/identity-provider/instances/<X>/mappers/<id>`.
If none has alias `<X>`, create a disabled identity provider with alias `<X>`, list its mappers, delete the mapper, delete the temporary identity provider. Create it with `POST /admin/realms/<realm>/identity-provider/instances`:

```json
{"alias":"<X>","providerId":"keycloak-oidc","enabled":false,"config":{"clientId":"x","clientSecret":"y","authorizationUrl":"https://example.invalid/auth","tokenUrl":"https://example.invalid/token"}}
```

If you know the mapper ID, use `DELETE /admin/realms/<realm>/identity-provider/instances/<any-existing-alias>/mappers/<id>`.

**`KeycloakRealmIdentityProvider` mapper without `name` or `identityProviderMapper`**

The API server rejects a mapper with an empty or missing `name` or `identityProviderMapper` (mapper type). It accepts blank values (spaces only).

```sh
kubectl get keycloakrealmidentityproviders -A -o json | jq -r '.items[] | select([.spec.mappers[]? | select(((.name // "") | test("^\\s*$")) or ((.identityProviderMapper // "") | test("^\\s*$")))] | length > 0) | "\(.metadata.namespace)/\(.metadata.name)"'
```

Set the name and the mapper type in the listed resources and in Git. A later change to `mappers` is rejected while a stored entry is empty or missing.

**`KeycloakClient` with duplicate authorization entries**

In `spec.authorization`, `policies`, `permissions`, `resources`, `rolePolicy.roles` and `groupPolicy.groups` are keyed by `name`. `scopes`, `clientPolicy.clients`, `userPolicy.users`, `aggregatedPolicy.policies` and the `policies`, `resources`, `scopes` of each permission are sets. The API server rejects a repeated name or entry.

```sh
kubectl get keycloakclients -A -o json | jq -r '.items[] | select([.spec.authorization // {} | (.scopes, ((.policies, .permissions, .resources) | select(. != null) | map(.name)), (.policies[]? | ((.rolePolicy.roles, .groupPolicy.groups) | select(. != null) | map(.name)), .clientPolicy.clients, .userPolicy.users, .aggregatedPolicy.policies), (.permissions[]? | .policies, .resources, .scopes)) | select(. != null) | length != (unique | length)] | any) | "\(.metadata.namespace)/\(.metadata.name)"'
```

Remove the duplicates from the listed resources and from Git. Keep one entry per shared name.
With server-side apply (Flux, Argo CD `ServerSideApply=true`), fix Git before the CRDs: the API server rejects an apply of a manifest with duplicates with HTTP 500 `duplicate entries for key`, also when the manifest has not changed. A resource with stored duplicates accepts updates.

**`KeycloakRealmRole` and `KeycloakRealmRoleBatch`: realm default roles**

1.36.0 makes `default-roles-<realm>` match `isDefault` of each `KeycloakRealmRole`. Omitted `isDefault` is `false`: the role is removed from the default roles, for all users of the realm, on the first reconcile. A `KeycloakRealmRole` for `offline_access` without `isDefault: true` removes `offline_access` from all users.
`isDefault: true` works in realms with upper-case letters in the name and adds the role to the default roles.

1. List the roles without `isDefault: true`. Columns: Keycloak realm, role name, resource. The list includes the roles of a `KeycloakRealmRoleBatch`.

   ```sh
   { kubectl get keycloakrealms,clusterkeycloakrealms -A -o json; kubectl get keycloakrealmroles -A -o json; } | jq -rs '(.[0].items | map({key: "\(.kind)/\(.metadata.namespace // "")/\(.metadata.name)", value: .spec.realmName}) | from_entries) as $realms | .[1].items[] | select(.spec.isDefault != true) | (.spec.realmRef.kind // "KeycloakRealm") as $k | ($realms["\($k)/\(if $k == "KeycloakRealm" then .metadata.namespace else "" end)/\(.spec.realmRef.name)"] // "<realm not found>") as $realm | "\($realm) \(.spec.name) \(.metadata.namespace)/\(.metadata.name)"'
   ```

2. For each realm, `GET /admin/realms/<realm>` returns the default role name in `defaultRole.name`; `GET /admin/realms/<realm>/roles/<defaultRole.name>/composites/realm` returns the default roles.
3. A role in both lists is affected.

To keep an affected role a default role, set `isDefault: true` in the resource and in Git.
For a `KeycloakRealmRoleBatch` role, set it in the batch entry and in the child `KeycloakRealmRole`: an edit of a batch entry does not reach an existing child.
To remove the role from the default roles, do nothing.
To prevent a role with `isDefault: true` in a realm with upper-case letters from becoming a default role for all users, remove `isDefault`.

**`Keycloak` and `ClusterKeycloak` with a `spec.url` that answers with a redirect**

1.36.0 follows no HTTP redirect. A `spec.url` that answers with 3xx sets `status.connected` to `false` and `status.value` to `redirect refused: <method> <url> answered <code>; ...`; resources that use this Keycloak stop reconciling.

```sh
curl -sS -o /dev/null -w '%{http_code}\n' -X POST <spec.url>/realms/master/protocol/openid-connect/token
```

The command must print a status other than 3xx (`400` and `401` are fine). Otherwise set `spec.url` to the address that serves Keycloak without a redirect: remove a trailing slash, add `/auth` for a legacy base path.

After you upgrade:

**Realm roles that 1.35.0 removed** ([#371](https://github.com/epam/edp-keycloak-operator/issues/371), [#374](https://github.com/epam/edp-keycloak-operator/issues/374))

1.35.0 removed all realm roles, including `default-roles-<realm>`, from each `KeycloakRealmUser` with no `spec.roles` unless `reconciliationStrategy` was `addOnly`. 1.36.0 does not manage an omitted list: the roles stay removed.

```sh
kubectl get keycloakrealmusers -A -o json | jq -r '.items[] | select(.spec.roles == null and .spec.reconciliationStrategy != "addOnly") | "\(.metadata.namespace)/\(.metadata.name)"'
```

The query also lists users that 1.35.0 did not reconcile. Check the realm roles of each listed user in Keycloak. Give the roles back in Keycloak or add them to `spec.roles`. Same for `spec.groups` and `KeycloakRealmGroup` `spec.realmRoles`.
1.35.0 and earlier also removed all client roles from each `KeycloakRealmGroup` with no `spec.clientRoles`. The roles stay removed.

```sh
kubectl get keycloakrealmgroups -A -o json | jq -r '.items[] | select(.spec.clientRoles == null) | "\(.metadata.namespace)/\(.metadata.name)"'
```

Check the client roles of each listed group in Keycloak. Give the roles back in Keycloak or add them to `spec.clientRoles`.

**`KeycloakRealmUser` with `attributesV2`** ([#418](https://github.com/epam/edp-keycloak-operator/issues/418))

Keycloak drops attributes that the realm user profile does not allow. 1.36.0 reads the user back and shows "keycloak did not store user attributes" in `status.value`. 1.35.0 showed `OK`.

```sh
kubectl get keycloakrealmusers -A -o json | jq -r '.items[] | select(.status.value // "" | contains("did not store user attributes")) | "\(.metadata.namespace)/\(.metadata.name)"'
```

Set `spec.userProfileConfig.unmanagedAttributePolicy` of the realm to `ADMIN_EDIT` or `ENABLED`, or declare the attributes in `spec.userProfileConfig.attributes`.

**`KeycloakRealmUser` with an empty `passwordSecret`** ([#424](https://github.com/epam/edp-keycloak-operator/issues/424))

Before 1.31 the operator stored `passwordSecret: {name: "", key: ""}` in each user. 1.36.0 removes the entry once. Remove it from Git, or GitOps adds it again on each sync.

**`KeycloakRealmUser` without `spec.enabled`** ([#375](https://github.com/epam/edp-keycloak-operator/issues/375))

1.35.0 created and kept such a user disabled. 1.36.0 does not change `enabled` of an existing user: it stays disabled.

```sh
kubectl get keycloakrealmusers -A -o json | jq -r '.items[] | select(.spec.enabled == null) | "\(.metadata.namespace)/\(.metadata.name)"'
```

Check each listed user in Keycloak. Set `enabled: true` in the spec where the user must be enabled.

**`KeycloakRealmUser` without `spec.emailVerified`**

1.35.0 wrote `emailVerified: false` on each update. 1.36.0 does not change `emailVerified` of an existing user: it stays unverified.

```sh
kubectl get keycloakrealmusers -A -o json | jq -r '.items[] | select(.spec.emailVerified == null) | "\(.metadata.namespace)/\(.metadata.name)"'
```

Check each listed user in Keycloak. Set `emailVerified: true` in the spec where the email must be verified.

**`KeycloakRealmUser` with `passwordSecret`**

1.36.0 stores `status.passwordSecretHash` after each password write. A user that 1.35.0 synced keeps its Keycloak password: the operator stores the hash without a write. Other users get one write. The write replaces the password that a temporary user chose.
A change of `passwordSecret.key`, `spec.username` or `realmRef` made before the upgrade stays unapplied.

```sh
kubectl get keycloakrealmusers -A -o json | jq -r '.items[] | select((.spec.passwordSecret.name // "") != "") | "\(.metadata.namespace)/\(.metadata.name)"'
```

For each listed user with such a change, set `status.passwordSecretHash` to another value. The next reconcile writes the password once.

```sh
kubectl patch keycloakrealmuser <name> -n <namespace> --subresource=status --type=merge -p '{"status":{"passwordSecretHash":"reset"}}'
```

Other changes:

- `KeycloakRealmUser`: `spec.enabled` and `spec.emailVerified` have no default and are not managed when omitted. Create: enabled, unverified. An existing user keeps the flag. Brute-force login failures and a temporary lockout stay. A change of `email` keeps the flag when `emailVerified` is omitted. Set `emailVerified: false` to make the user unverified.
- `KeycloakRealmUser`, `KeycloakRealmGroup`, `KeycloakClient`, `KeycloakOrganization`: an omitted list is not managed (user `roles`, `groups`; group `realmRoles`, `clientRoles` and their `roles`; client `serviceAccount.realmRoles`; organization `identityProviders`). `[]` removes all entries.
- Helm charts that create these resources: Helm drops an empty list. Use `--set-json` to send `[]`; keep the value out of an `{{ if }}` block.
- `KeycloakRealmUser`: a `passwordSecret` with an empty `name` or `key` fails with a Secret error. 1.35.0 used `spec.password`.
- `KeycloakClient`: `spec.realmRoles` is deprecated, use `KeycloakRealmRole`. The admission webhook warns.
- `KeycloakClient`: an aggregate policy that names a permission fails with `policy <name> does not exist`. Remove the permission from `aggregatedPolicy.policies`.
- `KeycloakRealm`, `ClusterKeycloakRealm`: `smtpServer.port` has no default. Keycloak uses 465 with SSL and 25 without. A resource that the old CRD defaulted to 25 keeps the stored 25.
- `KeycloakRealm`, `ClusterKeycloakRealm`: `displayName`, `displayNameHtml`, `organizationsEnabled` and `realmEventConfig.adminEventsExpiration` are not managed when omitted. An explicit empty string, `false` or `0` is written. `organizationsEnabled: false` stored under the old CRD stays managed until you remove the field.
- `KeycloakRealmIdentityProvider`: with `mappers: []`, 1.36.0 removes every mapper the list does not name; 1.35.0 skipped the removal.
- `KeycloakOrganization`: an update sends the `enabled` value that Keycloak returned. An organization disabled in Keycloak stays disabled. 1.35.0 enabled it again.
- `KeycloakRealmUser`: the operator writes the `passwordSecret` password once per source: Secret name, key, `temporary` flag and target user. A change of the source writes the password; 1.35.0 skipped it. A change of `temporary` adds or removes the `UPDATE_PASSWORD` required action. A changed temporary source replaces the password the user chose. New field `status.passwordSecretHash`.
- `KeycloakRealmUser` in a realm with a password history policy: Keycloak rejects a write of the same password with 400. Roles, groups, identity providers and attributes of the user are not synced until the `passwordSecret` source changes.

## From Keycloak 26.7 to 26.8

Upgrade the operator to 1.36 first.

- `KeycloakRealmIdentityProvider` with a mapper that grants an admin role or group: Keycloak returns 403 unless `spec.config.allowAdminRoleMapping` is `"true"`. Set the key and keep it while the mapper exists. The operator account needs `manage-realm`. See [security.md](security.md).
- `KeycloakRealmIdentityProvider` with changed `providerId`: Keycloak rejects it. Create a new identity provider.
- `Keycloak`, `ClusterKeycloak` with `spec.tlsServerName`: Keycloak returns 421 when the TLS server name is not the request `Host`, the server has no proxy headers and `Host` is not `hostname` or `hostname-admin`. Set the Keycloak `hostname` option to the host of `spec.url`, or configure proxy headers.
