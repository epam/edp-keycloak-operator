# Resources adopt Keycloak objects by name

A resource that has no Keycloak object yet finds one by name, within the scope of its kind: the parent group for a group, the parent and provider type for a component. When the lookup finds an object, the resource adopts it and becomes its owning resource, whoever created it. The operator writes no ownership marker into Keycloak, so an existing realm comes under the operator by creating resources for its objects, with no migration step. Groups and components record the Keycloak ID in status and look up by that ID first, and refuse to adopt an object that another resource of their kind already manages.

## Considered Options

- An ownership marker on each Keycloak object, with no adoption of unmarked objects. Rejected: existing Keycloak setups could not come under the operator without a migration.

## Consequences

- By default, deleting a resource deletes its Keycloak object, also one that existed before the resource. This is not a guarantee; examples where the object stays:
  - A preserved resource leaves its object.
  - A paused resource leaves its object.
  - The `master` realm is never deleted, by KeycloakRealm or ClusterKeycloakRealm.
  - A KeycloakClient, a KeycloakRealmGroup or a top-level KeycloakAuthFlow whose status holds no Keycloak ID deletes nothing.
- Adoption overwrites the object with the spec. For KeycloakClient and KeycloakRealmIdentityProvider an omitted plain boolean flag, such as `public`, `bearerOnly` or `trustEmail`, is written as `false`; an optional flag such as `hideOnLogin` is not sent when omitted. Copy the Keycloak values into the resource before adoption. A create-only resource adopts the object without overwriting it.
- An author who can create a resource can adopt a Keycloak object that its lookup finds in a realm the resource may use.
- Guards against two resources that adopt one object:
  - At reconcile: KeycloakRealmGroup and KeycloakRealmComponent refuse an object that another resource of their kind manages.
  - At admission, with webhooks enabled:
    - KeycloakRealm rejects a create whose `realmName` another KeycloakRealm with the same `keycloakRef` already uses: the same ClusterKeycloak, or the same Keycloak resource in the same namespace. Two connection resources for one Keycloak URL are not compared.
    - KeycloakRealmGroup rejects a create, or an update that changes its name, parent group or `realmRef`, whose name and parent group another KeycloakRealmGroup with the same `realmRef` already uses.
  - Other kinds have no guard.
- [Upgrade notes, from 1.36.x to 1.37.x](../upgrade-notes.md#from-136x-to-137x) list the realm review after the upgrade.
