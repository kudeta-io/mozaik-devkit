---
title: "Secrets"
description: "The secrets concept declares the identities of confidential values required by an installation."
---

**Concept key:** `secrets`. **Source:** a directory selected by `definitions.secrets`.

The secrets concept declares the identities of confidential values required by an installation. Use it whenever a provider or connector needs a credential: the tenant's AI provider key, an integration's API key or database password, an ePost key. The package declares the key; the value never enters the package.

The concept uses `settings.json` for its API version/kind and one keyed declaration per file. Other definitions refer to the secret's key. A tenant owner or administrator supplies the value on the tenant with `mozaik secret set <key>` (from a file, standard input, or typed without being shown; never on the command line). `mozaik secret list` shows which declared secrets have a value, and `mozaik secret unset <key>` removes one; values are never read back. A step that needs a missing value fails with the secret's key, so set values before activating or testing. `mozaik secret` acts on the active configuration. A version that adds a **required** secret cannot be activated until its value is set (`secret.missing`): push it, then `mozaik secret set <key> --version <configurationId>` with the id `push` printed, then activate.

**Example file:** `src/secrets/settings.json`.

**Example schema:** [secrets-settings.schema.json](../../contracts/schema/definitions/secrets-settings.schema.json).

```json
{
  "apiVersion": "mozaik.kudeta.io/secrets/v1",
  "kind": "SecretsModule"
}
```

**Example file:** `src/secrets/erp-api-key.json`.

**Example schema:** [secrets-secrets.schema.json](../../contracts/schema/definitions/secrets-secrets.schema.json).

```json
{
  "apiVersion": "mozaik.kudeta.io/secret-definition/v1",
  "kind": "SecretDefinition",
  "key": "office.erp-api-key",
  "name": "ERP API key",
  "description": "Key the ERP feed signs in with.",
  "type": "API_KEY",
  "required": true,
  "scope": "TENANT",
  "valueProvisioning": { "strategy": "PLACEHOLDER" }
}
```

`name` and `type` are required by the tenant even though the schema asks only for `key`: a
declaration without them is dropped when the package is stored, and activation then stops with
`SECRET_DEFINITION_NOT_IMPORTED` ("A required live resource could not be verified for reuse").
`mozaik validate` reports a declaration that lacks them. `valueProvisioning.strategy` is
`PLACEHOLDER` (the default) or `MANUAL`; both only declare the secret, and its value is always set
on the tenant. Validation refuses any other strategy (`secrets.valueProvisioning.strategy.unsupported`).

**Keep the boundary clear.** Never put real tokens, passwords or client secrets in examples, resources, source control or prompts. A keyed declaration is not an installed value or a connectivity test. Mailbox OAuth for [sources](sources.md) is authorized on the tenant and is not a declared secret.

Full contract: [secrets schema](../../contracts/schema/modules/secrets.schema.json).

## Connects to

- [AI configuration](ai-configuration.md) — `providerConnections.*.credentialRef` names the tenant's AI provider key.
- [Integrations](integrations.md) — `apiKeySecretRef` and `passwordSecretRef` on connections and APIs.
- [ePost](epost.md) — `auth.apiKeySecretRef` and `auth.bearerTokenSecretRef`.
- [Sources](sources.md) — a non-Gmail connection's `secretRef`.
- [Authorization](authorization.md) — declared secrets are the `secretDefinition` resource type.
