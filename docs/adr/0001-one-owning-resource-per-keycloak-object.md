# One owning resource per Keycloak object

Each Keycloak object that the operator manages has one owning resource: the resource of its kind. A resource embeds only what Keycloak deletes with its object, such as the protocol mappers of a client, and nests objects of its own kind as separate resources with a parent ref. Everything else it names is a link: the operator links or unlinks the linked object and never creates, updates or deletes it. A lookup added under this rule fails on a missing linked object with an error that names the kind of its owning resource.

## Considered Options

- Let a resource create what it names. Rejected: two resources then write one Keycloak object and undo each other's writes, and the object has no single resource whose deletion removes it.

## Consequences

- A field that writes a linked object is a leaking field and is deprecated, such as `KeycloakClient.spec.realmRoles` and `KeycloakRealm.spec.users`. A realm role that `realmRoles` created stays after the client is deleted; a KeycloakRealmRole of the same name adopts it.
- A linked object needs no owning resource: a link can name a built-in object, such as the `profile` client scope, or one made outside the operator.
- A link fails while the linked object is missing in Keycloak. It does not wait for an owning resource: an object that exists in Keycloak is linked before any resource adopts it.
- Older lookups can fail with a plain not-found error that names no kind, such as the client scope lookup of a KeycloakClient.
