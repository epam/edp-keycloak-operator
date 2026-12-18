# Keycloak operator

The operator configures an existing Keycloak from Kubernetes resources: a connection resource gives access to a Keycloak, a batch resource creates other resources, and each resource that manages a Keycloak object states that one object, which the operator makes Keycloak match.

## Kubernetes side

**Resource**:
A Kubernetes custom resource of one of the operator's kinds, such as a KeycloakClient or a KeycloakRealm.
_Avoid_: CR, custom resource, Keycloak resource

**Connection resource**:
A Keycloak or ClusterKeycloak resource: the address and admin credentials of an existing Keycloak. It manages no Keycloak object and deploys no Keycloak server.
_Avoid_: Keycloak instance, Keycloak server, Keycloak CR (the upstream Keycloak Operator's kind that deploys a server)

**Batch resource**:
A KeycloakRealmRoleBatch: it creates KeycloakRealmRole resources, and those manage the roles.
_Avoid_: role list, bulk role

**Cluster object**:
A ClusterKeycloak or ClusterKeycloakRealm resource. It holds admin access that resources in other namespaces can use.
_Avoid_: cluster kind (for the object), global realm, cluster resource

**Keycloak ref**:
The `keycloakRef` of a realm: the Keycloak or ClusterKeycloak whose credentials the operator uses for it.
_Avoid_: reference (alone), connection

**Realm ref**:
The `realmRef` of a resource: the KeycloakRealm or ClusterKeycloakRealm that holds its Keycloak object.
_Avoid_: reference (alone), parent

**Allowed namespace**:
A namespace whose resources may use a cluster object, as listed in its `spec.allowedNamespaces`. Unset means the operator namespace only; `"*"` means every namespace.
_Avoid_: trusted namespace, watched namespace

**Denied resource**:
A resource that uses a cluster object from a namespace that is not allowed, or under a namespaced install. The operator writes nothing to Keycloak for it.
_Avoid_: rejected resource, failed resource

**Namespaced install**:
An operator that watches one namespace. It denies every use of a cluster object, whatever its allowed namespaces.
_Avoid_: single-namespace mode, restricted operator

**Secret reference**:
A spec value `$<secret name>:<key>` that the operator replaces with the value of that key of a Secret in the namespace of the resource.
_Avoid_: secret ref (for other Secret fields), secretRef

**Ref-backed key**:
A config key of a resource whose spec value is a secret reference.
_Avoid_: secret key, sensitive key

## Keycloak side

**Keycloak object**:
A realm, client, user, group, role, client scope, identity provider, component, authentication flow or organization inside Keycloak.
_Avoid_: resource, entity, Keycloak resource

**Owning resource**:
The one resource whose kind manages a Keycloak object. Only the owning resource creates, updates or deletes it.
_Avoid_: owner (the Kubernetes owner reference), parent

**Embedded object**:
A part of a Keycloak object that Keycloak deletes with it, set inside the owning resource, such as the protocol mappers of a client.
_Avoid_: sub-resource, child

**Nested resource**:
A resource of the same kind as the resource above it, linked to it by a parent ref, such as a group with `parentGroup`.
_Avoid_: embedded object (for a resource), subgroup field

**Link**:
A name in a spec that points to a Keycloak object the resource does not own, such as a client scope named by a client. The linked object can have another owning resource, be built in, or be made outside the operator. The operator links and unlinks it; it never creates, updates or deletes it.
_Avoid_: reference, dependency

**Linked object**:
The Keycloak object that a link names.
_Avoid_: referent, dependency

**Leaking field**:
A field that writes a linked object instead of only linking it. A leaking field is deprecated.
_Avoid_: legacy field, side-effect field

**Adoption**:
A resource becoming the owning resource of an existing Keycloak object that its name lookup finds, whoever created the object. Some kinds refuse an object that another resource already manages; ADR 0005 lists them.
_Avoid_: import, take over, claim

**Masked value**:
The placeholder Keycloak returns instead of a secret config value. A key with a masked value cannot be compared.
_Avoid_: sentinel, redacted value, `**********`

**Preserved resource**:
A resource with `edp.epam.com/preserve-resources-on-deletion: "true"`. Deleting it leaves its Keycloak object in Keycloak.
_Avoid_: orphaned resource, detached resource

**Create-only resource**:
A KeycloakClient, KeycloakRealmRole, KeycloakRealmGroup or KeycloakRealmUser with `edp.epam.com/management-mode: create-only`. The operator creates its missing Keycloak object but never changes an existing one; a user's roles, groups and identity provider links are only added.
_Avoid_: seed resource, one-shot resource

**Paused resource**:
A KeycloakClient, KeycloakRealmRole, KeycloakRealmGroup or KeycloakRealmUser with `edp.epam.com/management-mode: paused`. The operator makes no Keycloak call for it; deleting it leaves its Keycloak object in Keycloak.
_Avoid_: suspended resource, frozen resource

## Reconcile

**Facet**:
One aspect of a Keycloak object that one list field of a resource states, such as the realm roles of a group.
_Avoid_: attribute, property

**Managed facet**:
A facet whose field is present in the spec and follows the list contract of ADR 0002. Keycloak must hold exactly the listed entries, unless the resource is add-only and the sweep of that facet honours it; an empty list means none. ADR 0002 lists the fields that do not follow the contract yet.
_Avoid_: synced facet, owned facet

**Add-only**:
The `reconciliationStrategy: addOnly` of a KeycloakClient or KeycloakRealmUser: for a facet whose sweep honours it, the listed entries are added and none are removed. Not every sweep honours it.
_Avoid_: partial sync, merge mode

**Unmanaged facet**:
A facet whose field is absent from the spec and follows the list contract of ADR 0002. The operator leaves it as it is in Keycloak. ADR 0002 lists the fields that do not follow the contract yet.
_Avoid_: empty facet, ignored field

**Orphan**:
An entry of a managed facet in Keycloak that the spec does not list. The sweep removes it.
_Avoid_: leftover, stale entry, drift

**Sweep**:
The removal of the orphans of a managed facet.
_Avoid_: cleanup, prune, garbage collection

**Drift**:
A difference between a Keycloak object and the spec of its owning resource, made outside the operator. A reconcile repairs drift it can compare; drift in a masked value or a skipped ref-backed key waits for a forced write.
_Avoid_: diff, mismatch, out of sync
