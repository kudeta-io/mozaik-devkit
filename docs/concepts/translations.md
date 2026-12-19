---
title: "Translations"
description: "Translations provide locale-specific text for tenant-authored labels and supported messages."
---

**Concept key:** `translations`. **Source:** a directory of Java-properties dictionaries selected by `definitions.translations`.

Translations provide locale-specific text for tenant-authored labels and supported
messages. Use them when an office works in several languages and the labels of its
document types, terms, spaces, views and other definitions should render in the user’s
selected locale. They complement the localization in [tenant settings](tenant-settings.md);
they do not translate document bodies or agent outputs.

**Example files:** `src/translations/messages.properties` and `src/translations/messages_fr.properties`.

```properties
catalog.spaces.office.correspondence.label=Correspondence
catalog.documentTypes.office.supplier-invoice.label=Supplier invoice
```

```properties
catalog.spaces.office.correspondence.label=Correspondance
catalog.documentTypes.office.supplier-invoice.label=Facture fournisseur
```

## Rules

- Messages are ICU MessageFormat (`{name}` placeholders). In French text the typographic
  apostrophe `’` avoids any question about how a plain `'` next to a placeholder is read.
- One dictionary per locale: `messages.properties` is the fallback, `messages_<locale>.properties`
  (or `messages.<locale>.properties`) holds one locale, for example `messages_fr.properties`.
- A definition's label and description are translated under
  `catalog.<concept>.<key>.label` and `catalog.<concept>.<key>.description`, for the document
  types, terms, views, task definitions, agents, agent graphs, spaces, lists, taxonomy nodes
  (`catalog.taxonomy.<key>`), schedules and decisions of the configuration, as well as sources,
  integrations and business calendars.
- The choices of an `ENUM` term are named under `catalog.terms.<key>.values.<VALUE>.label`, for
  example `catalog.terms.office.review.values.HUMAN_REVIEW.label=Needs a check`. Lists, filters and
  the metadata form show that name; records, filters in views and the API keep the value. A choice
  without a name is shown as written in `enumValues`.
- For every locale in `localization.requiredLocales`, validation warns when the locale has no
  dictionary of its own (the fallback `messages.properties` does not count: with `en` required,
  add `messages_en.properties`) or a dictionary lacks one of those catalog keys. The review tasks a
  standard ingestion pipeline generates (`catalog.taskDefinitions.system.ingestion.<hash>...`)
  are not asked for: their hash changes with the profile and its settings, and they keep their
  built-in labels.
- Every key starts with `catalog.` or `system.`; the tenant refuses any other key
  (`translations.key.prefix`). Other keys than the catalog ones are used only by fields that
  explicitly support translation lookup, such as a space navigation group's `labelKey`
  (for example `catalog.spaces.office.correspondence.navigation.work`). A literal label is never interpreted as a message key.

**Keep the boundary clear.** Translations are text, not configuration: they cannot change which definitions exist, and a missing translation falls back to the authored label. Keep dictionaries in the correct locale files and retain the fallback file.

The storage contract is in [definition sources](../../contracts/schema/definition-sources.json)
and locale selection is in [tenant settings](../../contracts/schema/tenant-settings.schema.json).

## Connects to

- [Tenant settings](tenant-settings.md) — `localization` sets the default, supported and required locales.
- [Document types](document-types.md), [Terms](terms.md), [Views](views.md), [Spaces](spaces.md), [Taxonomy](taxonomy.md), [Task definitions](task-definitions.md) and [Agents](agents.md) — their labels are translated under `catalog.<concept>.<key>.label`.
