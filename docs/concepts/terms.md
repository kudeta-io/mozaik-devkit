---
title: "Terms"
description: "Terms define named metadata fields and their value types."
---

**Concept key:** `terms`. **Source:** a directory selected by `definitions.terms`.

Terms define named metadata fields and their value types. Use a term when the same business fact, such as an invoice number or reporting date, appears on several document types and should remain consistently searchable.

Document-type `fields` reference term keys instead of redefining the field. This example defines the vocabulary; a document instance supplies its actual invoice number.

**Example file:** `src/terms/example.json`.

**Example schema:** [terms-terms.schema.json](../../contracts/schema/definitions/terms-terms.schema.json).

```json
{
  "key": "office.invoice-number",
  "label": "Invoice number",
  "valueType": "TEXT",
  "filterable": true,
  "sortable": true
}
```

**Complete example packages:** [gmail-intake-package](../../examples/gmail-intake-package/package-manifest.json), [invoice-routing-package](../../examples/invoice-routing-package/package-manifest.json).

## Fields

- `key`, `label`, `description`: identity and user-facing text.
- `valueType`: `TEXT`, `TEXTAREA`, `NUMBER`, `DATE` (`YYYY-MM-DD`), `DATETIME` (ISO-8601), `BOOLEAN`, `ENUM` or `PRINCIPAL` (a reference to a tenant user or group). Values are checked against the type when they are saved. A `PRINCIPAL` value is the key or id of an active user, group, team or department in the tenant directory; any other value (a free-text name, a role, an inactive principal) is refused with `METADATA_PRINCIPAL_UNKNOWN`, and an extracted value that is not one is reported instead of applied. A value stored before this check stays until it is changed.
- `enumValues`: the allowed values of an `ENUM` term; any other value is rejected.
- `listId`: the `id` of a [list](lists.md); the list must exist in the configuration. Today it does not supply the choices of document metadata (the document's field keeps `enumValues` only), so an `ENUM` term for documents needs its values in `enumValues`.
- `filterable`, `sortable`, `groupable`: whether views and search may filter, sort or group by the term.
- `referenceKind: "entity"` with `referenceEntityTypeKey`: the value refers to a record of that [entity type](entity-types.md); `defaultInputWidget` (`entity-picker` or `text`) chooses the editor: `entity-picker` offers the records of that type, and the value stores the chosen record's name (see [document types](document-types.md#choosing-a-record-without-requiring-one)).
- `requiresRefinement`: the value must be an entity record; it needs an entity reference. It takes effect on a document type's field that shows the name of an entity role (`derivedFromEntityRole`), see [document types](document-types.md#values-that-must-be-a-record). A document type's field can override it.
- `personalData`: `PERSONAL` when the value identifies or describes a person, `SENSITIVE` when it needs special care (health, beliefs, a social insurance number). The document panel shows it, and every document type that uses the term inherits it. It informs people; to restrict who sees the value, use an [authorization policy](authorization.md).

**Keep the boundary clear.** A term is neither a stored value nor a form field assignment. Defining it does not extract it automatically; extraction and evidence mapping belong to the intake pipeline and document-type configuration. Use `enumValues` for a short fixed vocabulary and a list when labels, translations or an external lookup are needed.

Full contract: [terms schema](../../contracts/schema/modules/terms.schema.json).

## Connects to

- [Document types](document-types.md) — `fields[].termKey` attaches a term to a type.
- [Lists](lists.md) — `listId` takes the term's choices from a list.
- [Entity types](entity-types.md) — `referenceEntityTypeKey` makes the term an entity reference.
- [Sources](sources.md) — email `metadataAssignments[].termKey` fills a term on import.
- [Document templates](document-templates.md) — `metadata` bindings read a term by key.
- [Views](views.md) — filterable, sortable and groupable terms become view fields.
