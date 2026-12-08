---
title: "Document seeds"
description: "Document seeds bring package-owned resources into the tenant as managed documents."
---

**Concept key:** `documentSeeds`. **Source:** a directory selected by `definitions.documentSeeds`; collections: `dossiers`, `documents`.

Document seeds bring package-owned resources into the tenant as managed documents. Typical uses include a letter template, a logo, a reference handbook or a font required by PDF generation. Use them for files the configuration itself needs; do not use them to import customer files or business archives.

The resource path is relative to its owning module and must exist. `src/document-seeds/settings.json` supplies the seed namespace; document and dossier declarations may override it explicitly. Documents can link to seeded dossiers and carry declared metadata, taxonomy and access settings. Activation compares local documents and managed baselines before applying changes.

**Example file:** `src/document-seeds/settings.json`.

**Example schema:** [documentSeeds-settings.schema.json](../../contracts/schema/definitions/documentSeeds-settings.schema.json).

```json
{
  "namespace": "office"
}
```

**Example file:** `src/document-seeds/dossiers/example.json`.

**Example schema:** [documentSeeds-dossiers.schema.json](../../contracts/schema/definitions/documentSeeds-dossiers.schema.json).

```json
{
  "key": "office.reference",
  "title": "Reference library"
}
```

**Example file:** `src/document-seeds/documents/example.json`.

**Example schema:** [documentSeeds-documents.schema.json](../../contracts/schema/definitions/documentSeeds-documents.schema.json).

```json
{
  "seedId": "office.letter-template",
  "name": "letter.typ",
  "resource": "resources/office/letter.typ",
  "mimeType": "text/plain",
  "documentTypeKey": "office.rendering-asset",
  "dossierKeys": [
    "office.reference"
  ],
  "access": [
    {
      "groupKey": "office.reviewers",
      "permission": "READ"
    }
  ]
}
```

**Changing a seeded file.** Change its declaration with it: give the new content a new file name
and point `resource` at it (`letter-v2.typ`, then `letter-v3.typ`). The seed keeps its `seedId`
and activation updates the same document (`DOCUMENT_SEED_UPDATE`). A change of the file's
content alone, with an unchanged declaration, currently blocks activation at runtime
preparation (`runtime.reuse.changedOrOversized ... dedicated preparation is required`,
`RUNTIME_PARTICIPANTS_UNAVAILABLE`), although the review allows it.

## Fields

- `seedId`: the stable identity other definitions use (for example a document template's `templateSeedId` or a document generation's rendering seed).
- `resource`, `name`, `mimeType`: the module-local file, its document name and type.
- `documentTypeKey`: the document type the seeded document receives.
- `taxonomyKeys`: explicit classification; it takes precedence over the document type's default taxonomy, so classify rendering assets here (for example under a separate technical-resources branch).
- `dossierKeys`: seeded dossiers (`dossiers` collection, `key` + `title`) the document belongs to.
- `access`: groups (`groupKey`) and `READ`, `WRITE` or `ADMIN` permission. The groups belong to the tenant's organization; list them in organization seeds and run `mozaik seed` before activating, because sharing happens once, at activation. Dossiers accept the same `access` list.
- `metadata`: metadata values by term key.
- `preparationProfile` and `reference`: declare the seed as reviewed reference material. `GUIDELINES` requires `preparationProfile: "native-text"`; `CATALOGUE` extracts rows into the named `entityTypeKey` and must match that entity type's table mapping. `reviewerRoles` lists who may review and publish it: membership roles (`OWNER`, `TENANT_ADMIN`, `ORG_MANAGER`, `USER`, ...) and [business role](business-roles.md) keys (`office.reviewer`); a member qualifies with a listed membership role or a listed business role they hold.
- `namespace`: overrides the settings namespace for one document or dossier.

**Keep the boundary clear.** Seeds are not a place for credentials or arbitrary customer files. Installing a new configuration does not silently overwrite independently edited tenant content: inspect the seed changes in `mozaik review` and resolve them. A template seed is an asset, not a document-generation workflow. Classification nodes do not grant or deny access; use `access` for that.

Full contract: [documentSeeds schema](../../contracts/schema/modules/document-seeds.schema.json).

## Connects to

- [Document types](document-types.md) — `documentTypeKey` types each seeded document.
- [Taxonomy](taxonomy.md) — `taxonomyKeys` classifies each seeded document.
- [Organization seeds](organization-seeds.md) — `access[].groupKey` names tenant groups that receive access at activation.
- [Document templates](document-templates.md) — `templateSeedId` and `assets[].seedId` reference seeded layouts, fonts and images.
- [Document generations](document-generations.md) — the Typst rendering of a generation references its template seed and assets.
- [Entity types](entity-types.md) — a `CATALOGUE` reference extracts rows into `reference.entityTypeKey`.
- [Terms](terms.md) — `metadata` values are keyed by term.
