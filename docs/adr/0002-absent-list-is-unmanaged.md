# An absent list field leaves Keycloak alone

A list field has three states. Absent: an unmanaged facet, the operator leaves Keycloak as it is. `[]`: a managed facet with no entries, the operator removes every entry. `[a, b]`: a managed facet, Keycloak holds exactly `a` and `b`. Such a field is a pointer to a list, because a plain list cannot tell absent from empty. This is the contract for new list fields and for fields converted to it; existing fields do not all follow it yet.

## Considered Options

- A plain list, where an absent field clears the facet. Rejected: a resource cannot leave a facet to Keycloak or to another tool, and the operator's own full-object update erases an explicit `[]` from etcd, so "clear all" turns into "absent".

## Consequences

- A conforming handler checks for an absent field before it reads the facet from Keycloak.
- A sweep runs only for a managed facet, keyed on the field being present in the spec, not on the list having entries.
- `reconciliationStrategy: addOnly` (KeycloakClient, KeycloakRealmUser) skips the removal step of a sweep that explicitly checks it; the listed entries are still added, also for `[]`. Not every sweep of these kinds checks it yet. Each new sweep of these kinds must check it.
- Existing fields that differ from the contract, until converted:
  - Some older plain-list fields clear their facet when absent.
- Client default and optional scopes are one link with a type: a full-mode sweep of one type unlinks a scope the other list names, then links it there; a scope listed in one list and linked in the other type stays when the other field is absent or the strategy is `addOnly`. The handler reads the linked scopes of an absent field only to skip that link and name the scope; it never writes that facet.
