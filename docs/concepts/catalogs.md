---
title: "Catalogs"
description: "A catalog is a named set of entity records offered for business selection and lookup."
---

**Concept key:** `catalogs`. **Source:** a directory selected by `definitions.catalogs`.

A catalog is a named set of entity records offered for business selection and lookup. Typical examples are a service price list, approved suppliers or replacement parts. Use it when users or agents must choose authoritative records rather than extract mentions from documents. Use a [list](lists.md) instead when a plain labeled value is enough and no record identity is needed.

The definition declares a stable `key`, a human-readable `name`, an optional `description` and the allowed `entityTypeKeys`. Fields, labels and validation belong on those [entity types](entity-types.md); a catalog does not define a second storage model.

**Example file:** `src/catalogs/example.json`.

**Example schema:** [catalogs-catalogs.schema.json](../../contracts/schema/definitions/catalogs-catalogs.schema.json).

```json
{
  "key": "office.approved-suppliers",
  "name": "Approved suppliers",
  "entityTypeKeys": [
    "office.organization"
  ]
}
```

## Membership

Membership is added at runtime, by people in the Catalogs workspace or by agents with the catalog tools (`create_catalog_record`, `attach_catalog_record`, `update_catalog_record`, `archive_catalog_record`); a plain [entity seed](entity-seeds.md) does not become a catalog entry because its type is allowed by a catalog. One record can belong to several catalogs, and a type may have both ordinary records and catalog entries.

- Catalog members are excluded from the ordinary Entities directory and from ordinary ENTITY views, including totals and facets. Membership does not change the record's identity, revision, links or access rights.
- A member stays excluded even if its catalog definition is later removed; restore the definition to make it browsable again. Do not remove definitions as a way to convert records.
- Archiving keeps memberships and historical links. People can still inspect archived entries, but agent search and read tools (`search_catalog`, `read_catalog_record`) only return active ones, and archived records are not valid new selections.
- Add the `catalogs` navigation destination to a space menu to give people access. The extraction-review workspace for tables mapped by an entity type's `tableMapping` is separate from the catalog directory.

**Keep the boundary clear.** Defining an entity type does not populate a catalog, and catalog membership never grants authorization. Search results are permission-checked and can be briefly behind recent changes.

Full contract: [catalogs schema](../../contracts/schema/modules/catalogs.schema.json).

## Connects to

- [Entity types](entity-types.md) — `entityTypeKeys` lists the record types a catalog holds.
- [Forms](forms.md) — `catalogFields[].catalogKey` lets a field select an authorized catalog record.
- [Knowledge bases](knowledge-bases.md) — a catalog source (`source.catalogKey`) exposes authorized records to agents.
- [Document generations](document-generations.md) — `workspace.proposals.targets[].catalogKey` proposes catalog records in a draft.
- [Spaces](spaces.md) — the `catalogs` navigation destination opens the catalog directory.
- [Entity seeds](entity-seeds.md) — seeds create records, but not catalog membership.
