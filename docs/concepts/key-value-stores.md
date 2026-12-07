---
title: "Key-value stores"
description: "A key-value store definition describes a controlled storage space for small auxiliary values."
---

**Concept key:** `keyValueStores`. **Source:** a directory selected by `definitions.keyValueStores`.

A key-value store definition describes a controlled storage space for small auxiliary values. Use it when a capability needs a cache or compact coordination state, such as the result of a lookup reused for an hour, with explicit limits. Do not use it for business records people open, edit or approve: those are entities, dossiers or documents.

The definition bounds the store; values are written and read at runtime by authorized callers. The example keeps lookup results for an hour, at most 4 KB each and 1,000 keys.

**Example file:** `src/key-value-stores/lookup-cache.json`.

**Example schema:** [keyValueStores-keyValueStores.schema.json](../../contracts/schema/definitions/keyValueStores-keyValueStores.schema.json).

```json
{
  "id": "office.lookup-cache",
  "label": "Lookup cache",
  "defaultTtlSeconds": 3600,
  "maxValueBytes": 4096,
  "maxKeys": 1000,
  "queryLimit": 100,
  "allowedRoles": [
    "TENANT_ADMIN",
    "USER"
  ]
}
```

## Fields

- `id`: the store's identity (note: `id`, not `key`).
- `defaultTtlSeconds`: how long a value lives when the writer gives no TTL; a TTL of `0` keeps it
  until deleted.
- `maxValueBytes`, `maxKeys`, `queryLimit`: size of one value, number of keys, and rows returned
  by one query.
- `allowedRoles`: the tenant membership roles that may use the store. Left empty, only owners and
  tenant administrators may.
- `valueSchemaRef`: the `key` of an [integration schema](integrations.md); every written value is
  validated against it and refused when it does not match.
- `policy.piiClassification` (`NONE`, `LOW`, `MODERATE`, `HIGH`) and `policy.allowStaleReads`
  describe the data held.
- `allowedAgents` and `agentAccess` are accepted and stored, but do not by themselves give an
  agent a tool to reach the store.

**Keep the boundary clear.** Do not use a store as an untyped replacement for entities, a dossier, a durable workflow history or a secret store. Defining access in configuration does not bypass tenant isolation or guarantee that a particular tool is enabled. Values expire; never keep the only copy of something there.

Full contract: [keyValueStores schema](../../contracts/schema/modules/key-value-stores.schema.json).

## Connects to

- [Integrations](integrations.md) — `valueSchemaRef` names an integration schema by key.
- [Authorization](authorization.md) — stores are the `kvStore` resource type in policy grants.
- [Entity types](entity-types.md) — the place for business records instead of a store.
