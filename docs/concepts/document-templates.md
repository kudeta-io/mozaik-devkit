---
title: "Document templates"
description: "A document template connects a reusable layout seed to a data schema and bindings."
---

**Concept key:** `documentTemplates`. **Source:** a directory selected by `definitions.documentTemplates`.

A document template connects a reusable layout seed to a data schema and bindings. Use it when a Markdown document written in the workspace should be rendered as a standardized letter, report or other PDF, with its metadata and linked entities filling the layout. Use a [document generation](document-generations.md) instead when the content is drafted by agents and reviewed before rendering.

The definition has an `id`, version, namespace, supported locales, template seed and data schema. The Markdown body is rendered into `content.body` as semantic blocks, so the schema must declare `content.body` as an array; bindings fill the other values. The example maps a document title from a metadata term; the companion Typst resource consumes that data.

**Example file:** `src/document-templates/example.json`.

**Example schema:** [documentTemplates-templates.schema.json](../../contracts/schema/definitions/documentTemplates-templates.schema.json).

```json
{
  "id": "standard-letter",
  "version": "1.0.0",
  "name": "Standard letter",
  "status": "published",
  "namespace": "office",
  "templateSeedId": "office.letter-template",
  "locales": [
    "en",
    "fr"
  ],
  "defaultLocale": "en",
  "schema": {
    "type": "object",
    "required": [
      "title"
    ],
    "properties": {
      "title": {
        "type": "string"
      },
      "content": {
        "type": "object",
        "properties": {
          "body": {
            "type": "array"
          }
        }
      }
    }
  },
  "bindings": [
    {
      "target": "/title",
      "source": {
        "kind": "metadata",
        "key": "office.subject"
      }
    }
  ]
}
```

## Fields

- `id`, `version`: the template identity; each `id` + `version` pair is unique. `status` is `draft`, `published` or `archived`.
- `namespace`, `templateSeedId`: the document seed namespace and the seed holding the Typst layout; the seed must exist in that namespace.
- `assets`: further seeds (fonts, logos) made available to the layout at a path under `assets/` (`assets/template.typ` is reserved for the layout itself).
- `locales`, `defaultLocale`: supported locales; the default must be one of them.
- `documentTypes`: document type keys the template accepts; empty means any type.
- `schema`: an object JSON Schema without `$ref`, declaring `content.body` as an array and every binding target.
- `bindings`: one per target pointer. `source.kind` is `metadata` (`key`: a term), `document` (`field`: `id`, `name`, `documentType`, `versionId` or `createdAt`), `linkedEntity` (`roleKey` of a document-type entity role, `entityTypeKey`, `attribute` or `displayName`) or `constant` (`value`). `/content` and `/content/body` cannot be bound.
- `formatting.currencyPath`: pointer, in the template data, to the ISO currency code that the `money` formatting filter uses.

**Keep the boundary clear.** A template definition does not implement the interactive writer/review workflow of document generations. Template IDs use the restricted slug syntax of this schema and have a separate namespace; do not mechanically apply dotted-key syntax. The seed must exist, asset paths must match the layout and the selected locale must be supported. Rendering checks read access to the source document and refuses a document that changed since it was read.

Full contract: [documentTemplates schema](../../contracts/schema/modules/document-templates.schema.json).

## Connects to

- [Document seeds](document-seeds.md) — `templateSeedId` and `assets[].seedId` reference seeded documents in `namespace`.
- [Document types](document-types.md) — `documentTypes` restricts which documents may use the template; `linkedEntity` bindings use a document type's entity roles.
- [Terms](terms.md) — `metadata` bindings read a term's value by key.
- [Entity types](entity-types.md) — `linkedEntity` bindings name an entity type and one of its attributes.
- [Document generations](document-generations.md) — the agent-drafted, reviewed alternative for generated documents.
