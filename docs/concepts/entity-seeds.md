---
title: "Entity seeds"
description: "Entity seeds supply a small, package-owned set of initial business records."
---

**Concept key:** `entitySeeds`. **Source:** a directory selected by `definitions.entitySeeds`; collections: `entities`, `groups`.

Entity seeds supply a small, package-owned set of initial business records. Use them for demonstration companies, reference organizations or stable starter data that the tenant is expected to review. Do not use them to import production customer data, and do not use them for the tenant's people and groups: those are [organization seeds](organization-seeds.md).

Each entity references an [entity type](entity-types.md) and supplies a display name and typed attribute values. Groups gather seed identities for presentation; they are not organization groups and grant nothing. The example creates a fictional organization and a starter-data group. Activation previews bindings to existing records and preserves declared local differences. Removing a seed, or every seed, leaves its record with the tenant; groups no longer declared are removed.

**Example file:** `src/entity-seeds/entities/example-organization.json`.

**Example schema:** [entitySeeds-entities.schema.json](../../contracts/schema/definitions/entitySeeds-entities.schema.json).

```json
{
  "seedId": "office.example-organization",
  "entityTypeKey": "office.organization",
  "displayName": "Example Organization",
  "attributes": {
    "name": "Example Organization"
  }
}
```

**Example file:** `src/entity-seeds/groups/starter-organizations.json`.

**Example schema:** [entitySeeds-groups.schema.json](../../contracts/schema/definitions/entitySeeds-groups.schema.json).

```json
{
  "key": "office.starter-organizations",
  "label": "Starter organizations",
  "seedIds": [
    "office.example-organization"
  ]
}
```

**Keep the boundary clear.** Do not confuse seed IDs with live record IDs, or assume a seeded record is enrolled in a catalog: catalog membership is a separate operation. Attribute keys and value types must match the entity type.

**Write each value as its type expects.** Seeds are created during activation, after the tenant
is paused; a value the type refuses stops the activation halfway and leaves the tenant in
maintenance, and the tenant's validation does not compare seed values with their type.
`mozaik validate` does (locally), so run it before every push. The formats:

| `valueType` | Seed value |
|---|---|
| `DECIMAL` | a **string** of digits with an optional point, at most `decimalScale` decimals: `"82.5"`, never the JSON number `82.5` |
| `NUMBER` | a number (`3`) or a numeric string |
| `DATE` | `"YYYY-MM-DD"` |
| `BOOLEAN` | `true` or `false` |
| `EMAIL` | an e-mail address |
| `SELECT` | one of the attribute's `enumValues`, exactly |
| `TEXT`, `TEXTAREA`, `PHONE`, `IDENTIFIER` | a string |

Every `required` attribute needs a value, and an attribute the type does not declare is refused.

Full contract: [entitySeeds schema](../../contracts/schema/modules/entity-seeds.schema.json).

## Connects to

- [Entity types](entity-types.md) — `entityTypeKey` selects the type whose attributes the seed fills.
- [Catalogs](catalogs.md) — a seeded record is not a catalog member until it is added to one.
- [Organization seeds](organization-seeds.md) — the concept for people and groups, not business records.
