---
title: "Relationship types"
description: "Relationship types define meaningful connections between business records."
---

**Concept key:** `relationshipTypes`. **Source:** a directory selected by `definitions.relationshipTypes`.

Relationship types define meaningful connections between business records. Use one for an organization’s contact person, a parent/subsidiary relationship or a building’s manager. Together with entity types they form the entity graph that the Deep intake pipeline extracts relationships into; extracted relationships are claims that people review before they count.

The source and target entity-type keys establish the direction of the relationship.

**Example file:** `src/relationship-types/example.json`.

**Example schema:** [relationshipTypes-relationshipTypes.schema.json](../../contracts/schema/definitions/relationshipTypes-relationshipTypes.schema.json).

```json
{
  "key": "office.managed-by",
  "label": "Managed by",
  "sourceEntityTypeKey": "office.building",
  "targetEntityTypeKey": "office.organization",
  "status": "ACTIVE"
}
```

## Fields

- `sourceEntityTypeKey`, `targetEntityTypeKey` (required): the direction, from source to target.
- `inverseKey`: the key of the relationship read in the other direction, such as `office.manages`.
- `propertiesSchema`: a JSON Schema for facts carried by the relationship itself, such as a start date or a share percentage.
- `extractionPolicy`, `promotionPolicy`: free-form objects stored with the type and passed to the entity graph with it, describing when a relationship may be suggested and when a suggestion may be accepted. The platform enforces no fixed keys in them; keep their content simple and documented in the package.
- `queryTemplates`: stored query patterns for the relationship, kept with the graph configuration.
- `status`: `ACTIVE` or `INACTIVE`.

**Keep the boundary clear.** A relationship definition does not create links between individual entities. Direction matters, and an extracted mention is not automatically a verified business relationship.

Full contract: [relationshipTypes schema](../../contracts/schema/modules/relationship-types.schema.json).

## Connects to

- [Entity types](entity-types.md) — `sourceEntityTypeKey` and `targetEntityTypeKey` reference entity types.
- [Intake profiles](intake-profiles.md) — the Deep pipeline extracts relationships of these types from documents.
