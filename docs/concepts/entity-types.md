---
title: "Entity types"
description: "An entity type defines the structure of records such as organizations, people, products or buildings."
---

**Concept key:** `entityTypes`. **Source:** a directory selected by `definitions.entityTypes`.

An entity type defines the structure of records such as organizations, people, products or buildings. Use it for reusable business identities that many documents and cases refer to. Use a [list](lists.md) instead for a simple vocabulary of labeled values, and a [dataset](datasets.md) for large flat reporting tables.

Attributes define field meaning and type; display and identifier roles help the platform present records and match extracted mentions to existing ones. The example describes an organization name.

**Example file:** `src/entity-types/example.json`.

**Example schema:** [entityTypes-entityTypes.schema.json](../../contracts/schema/definitions/entityTypes-entityTypes.schema.json).

```json
{
  "key": "office.organization",
  "label": "Organization",
  "attributes": [
    {
      "key": "name",
      "label": "Name",
      "valueType": "TEXT",
      "required": true,
      "displayRole": "PRIMARY_NAME"
    }
  ]
}
```

## Fields

- `attributes` (at least one): each has `key` (lower case, digits, `.`, `_` and `-`: `end-date`, not `endDate`, unlike case data and form fields), `label` and `valueType` (`TEXT`, `TEXTAREA`, `EMAIL`, `PHONE`, `IDENTIFIER`, `NUMBER`, `DECIMAL`, `DATE`, `BOOLEAN` or `SELECT`), and optionally:
  - `displayRole`: `PRIMARY_NAME`, `SECONDARY_NAME`, `ALIAS_NAME` or `NONE`.
  - `identifierRole`: `STRONG` (such as a VAT number or IBAN: enough to match a record), `WEAK` (such as an email: supports a match) or `NONE`.
  - `normalizer`: how values are compared: `FREE_TEXT` (default), `PERSON_OR_ORG_NAME`, `EMAIL`, `PHONE`, `IBAN`, `VAT_NUMBER`, `REGISTRATION_NUMBER`, `POSTAL_ADDRESS` or `GENERIC_IDENTIFIER`.
  - `searchable`, `required`, `enumValues` (for `SELECT`).
  - `decimalScale`, `minimum`, `exclusiveMinimum`: exact constraints, only for `DECIMAL`. Like a `DECIMAL` value, `minimum` is a string (`"0"`).
- `displayAttributeKey`: the attribute shown as the record's name; defaults to the `PRIMARY_NAME` attribute.
- `identityAttributes`: up to 8 `TEXT` or `IDENTIFIER` attributes forming an exact, case-sensitive composite identity; every component is then required.
- `aliasesSupported`, `documentLinksSupported`: whether records of this type keep alternative names and links to documents.
- `tableMapping`: turns rows of tables extracted from a document into records of this type: `tableRefs` (`#/tables/0`), `columns` (attribute to column index), `headerRows`, `constants`, `decimalSeparator`, and an optional `publication` with review and publisher roles for the extraction-review workspace. `reviewerRoles` and `publisherRoles` list membership roles and [business role](business-roles.md) keys; a member qualifies with either.
- `status`: `ACTIVE` or `INACTIVE`.

**Keep the boundary clear.** An entity type is a schema, not an entity record. A company mentioned in a PDF is not automatically an authoritative record or catalog member. Changing an identifier role changes how future mentions are matched, not existing links.

Full contract: [entityTypes schema](../../contracts/schema/modules/entity-types.schema.json).

## Connects to

- [Document types](document-types.md) — `entityRoles[].entityTypeKey` and `fields[].referenceEntityTypeKey` reference entity types.
- [Terms](terms.md) — `referenceEntityTypeKey` makes a term an entity reference.
- [Relationship types](relationship-types.md) — `sourceEntityTypeKey` and `targetEntityTypeKey` connect two entity types.
- [Catalogs](catalogs.md) — `entityTypeKeys` lists the types a catalog may hold.
- [Entity seeds](entity-seeds.md) — seeded records name their `entityTypeKey`.
- [Forms](forms.md) — `entityTypeKeys` and catalog fields select records of these types.
- [Knowledge bases](knowledge-bases.md) — `source.entityTypeKeys` limits catalog evidence to types.
- [Document templates](document-templates.md) — bindings read linked entities by `entityTypeKey`.
- [Views](views.md) — ENTITY views expose attributes as `attribute:<valueType>:<key>` fields.
