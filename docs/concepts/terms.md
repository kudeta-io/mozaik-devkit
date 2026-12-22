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
- `valueType`: `TEXT`, `TEXTAREA`, `NUMBER`, `DATE` (`YYYY-MM-DD`), `DATETIME` (ISO-8601), `YEAR`, `MONEY`, `BOOLEAN`, `ENUM` or `PRINCIPAL` (a reference to a tenant user or group). Values are checked against the type when they are saved. A `YEAR` is a four-digit year such as a tax, fiscal or reporting year: the form offers a year picker, views sort and range-filter it as a number ("from 2020 to 2024") and group by it, and extraction, import and workflows accept `2025` or a full date, of which they keep the year; "FY2025" or `25` is refused. Use `YEAR` rather than `TEXT` for such a field. A `MONEY` value is an amount with its ISO 4217 currency, stored together as `"CHF 1250.50"` (the amount as a number, with the decimals of its currency): the form shows it in the user's regional format (`CHF 1'250.50`, `1.250,50 CHF`) and offers an amount beside a currency; views sort and range-filter it by its amount, within one currency when the bound names one (`"CHF 100"`). An amount entered without a currency takes the term's `currency`, else the tenant's `localization.defaultCurrency` ([tenant settings](tenant-settings.md)); without either it is refused. Use one `MONEY` term instead of a `NUMBER` next to a currency `ENUM`, which can disagree. A `PRINCIPAL` value is the key or id of an active user, group, team or department in the tenant directory; any other value (a free-text name, a role, an inactive principal) is refused with `METADATA_PRINCIPAL_UNKNOWN`, and an extracted value that is not one is reported instead of applied. A value stored before this check stays until it is changed.
- `currency`: `MONEY` only, the ISO 4217 code an amount entered without one takes, such as `CHF`.
- `validation`: rules a value must keep, beyond its type. `min` and `max` bound a `NUMBER`, a `MONEY` amount or a `YEAR` (numbers) and a `DATE` (`YYYY-MM-DD`); `pattern` is a regular expression a whole `TEXT` or `TEXTAREA` value matches; `format` is `email`, `phone`, `iban` (check digits), `ch-vat` (`CHE-123.456.788`, check digit) for text, or `percent` (0 to 100) for a `NUMBER`; `message` is what a person reads instead of the rule's own message, such as `"Enter the order number, such as R-1001."`. The form names a broken rule beside the field and does not save; the server refuses a person's value the same way, while an imported, extracted or workflow value that breaks a rule is kept as a suggestion for review (the extraction step reports it and asks for review) instead of becoming the value. Validation refuses a rule on a type it cannot check, a pattern that is no regular expression and a `min` above `max`. Example: `"validation": {"format": "iban"}`.
- `enumValues`: the allowed values of an `ENUM` term; any other value is rejected.
- `multi`: `ENUM` only. `true` makes the term hold several of its values, such as the topics of a letter. The value is a list (`["tax", "pension"]`; one value alone is a list of one), each one of `enumValues` and kept once; the form offers a choice of several; a facet counts each value and a view's "any of" filter finds each; extraction returns a list. A value stored before `multi` was set reads as a list of one. A person (`PRINCIPAL`) or a term that names a record holds one value; validation refuses `multi` there.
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
