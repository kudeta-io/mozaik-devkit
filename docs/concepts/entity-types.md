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

## Abstract types and parents

Use an abstract type when one reference should accept several types: a client is a person or a company.

```json
{
  "key": "party",
  "label": "Party",
  "abstract": true,
  "attributes": [
    { "key": "name", "label": "Name", "valueType": "TEXT", "required": true, "displayRole": "PRIMARY_NAME" }
  ]
}
```

```json
{
  "key": "company",
  "label": "Company",
  "parentEntityTypeKey": "party",
  "attributes": [
    { "key": "vat_number", "label": "VAT number", "valueType": "IDENTIFIER", "identifierRole": "STRONG" }
  ]
}
```

- A type has the attributes of its parent and adds its own. It cannot define an attribute of its parent again. Its display attribute is the parent's unless it sets its own. With a parent, `attributes` may be empty.
- An abstract type has no records: nobody can create, import or seed one. It sets no `identityAttributes` and no `tableMapping`, and at least one type below it must not be abstract.
- Only an abstract type can be a parent. It may have a parent itself.
- Naming an abstract type means every type below it. This applies to document type `entityRoles`, relationship types, catalogs, forms, knowledge bases, document template bindings and the `entity_type` filter of a view. When a detected party could be of several types, the reviewer chooses the type of a new record.
- Giving an existing type a parent does not change its records or links.

## Fields

- `abstract`, `parentEntityTypeKey`: see [Abstract types and parents](#abstract-types-and-parents).

- `attributes` (at least one, unless the type has a parent): each has `key` (lower case, digits, `.`, `_` and `-`: `end-date`, not `endDate`, unlike case data and form fields), `label` and `valueType` (`TEXT`, `TEXTAREA`, `EMAIL`, `PHONE`, `IDENTIFIER`, `NUMBER`, `DECIMAL`, `DATE`, `BOOLEAN` or `SELECT`), and optionally:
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
