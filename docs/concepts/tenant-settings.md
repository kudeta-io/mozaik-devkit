---
title: "Tenant settings"
description: "Tenant settings hold cross-capability defaults such as localization, branding, search categories, case assignment bindings, dossier browsing and personal-data retention."
---

Tenant settings hold cross-capability defaults such as localization, branding,
search categories, case assignment bindings, dossier browsing and personal-data
retention. The root configuration selects this file through `tenantSettings`; it is
not a business module, and modules cannot contain it. Use it only for the settings
below, never as a bucket for arbitrary application flags, credentials or live runtime state.

**Example schema:** [Tenant settings](../../contracts/schema/tenant-settings.schema.json).

```json
{
  "localization": {
    "defaultLocale": "en",
    "supportedLocales": [
      "en",
      "fr"
    ],
    "requiredLocales": [
      "en"
    ]
  }
}
```

## Settings

- `localization`: `defaultLocale`, `supportedLocales` and `requiredLocales`. Validation warns
  when a required locale lacks [translations](translations.md). A default language does not
  translate content. `defaultCurrency` (an ISO 4217 code such as `CHF`) is the currency of an
  amount entered without one in a `MONEY` [term](terms.md) that names no currency of its own.
- `branding`: `logoUrl` (https or an absolute path) and `logoAlt`. The logo is not a
  document-template asset.
- `instantSearch.categories`: per result category (`FILE`, `DOSSIER`, `TASK`, `CASE`, or
  `ENTITY:<entity type key>`) whether it is `enabled`, its `label`, `icon`, `order`, and up to
  3 `subtitleFields` and 30 `detailFields`.
- `caseAssignments`: per [case type](case-types.md) key, the people (`userId`, a tenant user
  UUID) and the `competencies` they hold. The case type must declare an assignment contract
  (`workspace.assignment`) with those competencies and leave its own `people` empty; an assignee
  without a required competency is refused. User IDs differ per tenant: never copy them from
  another tenant.
- `dossierBrowsing.byType`: dossier presentation per [dossier type](dossier-types.md) (see below).
- `documents.deletedRetentionDays` (1–3650): how long a deleted document keeps its content, so
  that it can still be recovered. After that its stored files, text, previews, metadata values
  and search entries are erased; its record, the date it was deleted and the audit log stay. A
  document on legal hold or retained by a rule keeps its content until the hold or the period
  ends. Default 30.
- `personalData.promptRetentionDays` (1–3650): how long the content of agent launches that may
  hold personal data (the screen context, proposed and final goals and the prompt sent) is kept.
  After that it is cleared; the audit entries, which hold no goal text, stay. Without it the
  platform default (90 days) applies.
- `personalData.privacyRequestAnswerDays` (1–365): how long there is to answer a privacy request,
  from the day it was received. Default 30. Whoever opens a request can set another date.
- `personalData.privacyRequestRetentionDays` (1–3650): how long a closed privacy request still
  names the person. After that its number, dates and outcome stay; the name, the search terms, the
  notes and the list of documents are removed. Default 365.

**Example schema:** [Tenant settings](../../contracts/schema/tenant-settings.schema.json).

```json
{
  "personalData": {
    "promptRetentionDays": 30
  }
}
```

## Dossier browsing

Dossier contents can be shown as a list or as a classification tree. Configure the default per
dossier type key (the composed key, for example `office.customer-records`), not per case name or
filename. The tree is virtual: browsing never moves or reclassifies a document, and counts and
pages apply the same search, filters, membership and read permissions as the list.

**Example schema:** [Tenant settings](../../contracts/schema/tenant-settings.schema.json).

```json
{
  "dossierBrowsing": {
    "byType": {
      "office.customer-records": {
        "defaultLayout": "classification",
        "taxonomyRootKey": "office.business-documents",
        "showEmptyCategories": false,
        "compactBranches": true,
        "showHierarchyGuides": true,
        "columns": ["name", "documentType", "receivedAt"],
        "sort": { "field": "receivedAt", "direction": "desc" },
        "documentTypePlacements": { "office.signed-contract": "office.legal" }
      }
    }
  }
}
```

- `defaultLayout`: `list` (default) or `classification`.
- `taxonomyRootKey` (required): the [taxonomy](taxonomy.md) node whose descendants form the tree;
  it must exist in the composed configuration. The tree inserts a document-type level before
  the documents.
- `showEmptyCategories` (default `false`), `compactBranches` and `showHierarchyGuides` (both
  default `true`): tree presentation defaults; each user can override them.
- `columns` (1–30, must include `name`) and `sort` (`field`, `direction` `asc` or `desc`).
- `documentTypePlacements`: document type key to a node inside the root. A
  [document type](document-types.md) with exactly one `defaultTaxonomyNodeKeys` entry uses that
  node; one with several needs an explicit placement. Missing, ambiguous or out-of-root
  placements show under **Unclassified**; a document always appears once.

Dossiers whose type has no setting keep their current presentation. Check a typed and an untyped
dossier, unclassified documents and a user with restricted file access before promoting the
configuration.

## Connects to

- [Configuration packages](configuration-packages.md) — `tenantSettings` selects this file.
- [Translations](translations.md) — `localization.requiredLocales` sets which dictionaries validation expects.
- [Case types](case-types.md) — `caseAssignments` keys are case type keys and bind their competencies.
- [Dossier types](dossier-types.md) — `dossierBrowsing.byType` keys are dossier type keys.
- [Taxonomy](taxonomy.md) — `taxonomyRootKey` and `documentTypePlacements` values are taxonomy node keys.
- [Document types](document-types.md) — `documentTypePlacements` keys and default nodes come from document types.
- [Entity types](entity-types.md) — `instantSearch.categories` accepts `ENTITY:<entity type key>`.
