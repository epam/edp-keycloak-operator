# The masked value marks the secret config keys

The operator finds the secret keys of a config by the masked value that Keycloak returns for them on read. A config matches when every comparable spec key is in the fetched config with the same value; fetched keys that the spec does not hold are ignored. A key is not comparable when its fetched value is the masked value. When the caller passes the raw spec, a ref-backed key is not comparable either, also when Keycloak returns it in clear: the KeycloakRealmIdentityProvider and KeycloakRealmComponent handlers do this, the KeycloakAuthFlow and KeycloakClient handlers do not. The operator keeps no list of secret keys per provider.

## Considered Options

- A hand-kept list of secret keys per provider. Rejected: it goes stale on the next provider or Keycloak release. From Keycloak 26.7, every key that a provider does not declare as non-secret is masked.

## Consequences

- Drift in a key that is not comparable is not visible. The operator writes the whole config, built from the resolved spec, on a generation change and on a change of `status.configSecretsHash`. The hash is over the version tokens of the referenced Secret keys (Secret name, key, UID and resourceVersion), never over Secret values, so a Secret rotation changes it. The hash is stamped also when the write is skipped.
- A resource that resolves secret references without the hash misses a Secret rotation.
- Kinds with the hash: KeycloakRealm, ClusterKeycloakRealm, KeycloakClient, KeycloakRealmIdentityProvider, KeycloakRealmComponent, KeycloakAuthFlow.
