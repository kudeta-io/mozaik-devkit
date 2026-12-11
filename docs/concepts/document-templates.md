---
title: "Document templates"
description: "A document template connects a reusable Typst layout to a data schema and bindings."
---

**Concept key:** `documentTemplates`. **Source:** a directory selected by `definitions.documentTemplates`.

A document template connects a reusable Typst layout to a data schema and bindings. Use it when a Markdown document written in the workspace should be rendered as a standardized letter, report or other PDF, with its metadata and linked entities filling the layout. Use a [document generation](document-generations.md) instead when the content is drafted by agents and reviewed before rendering.

The definition has an `id`, version, supported locales, the package path of its layout and a data schema. The Markdown body is rendered into `content.body` as semantic blocks, so the schema must declare `content.body` as an array; bindings fill the other values. The example maps a document title from a metadata term; the companion Typst file `resources/documents/letter.typ` consumes that data.

**Example file:** `src/document-templates/example.json`.

**Example schema:** [documentTemplates-templates.schema.json](../../contracts/schema/definitions/documentTemplates-templates.schema.json).

```json
{
  "id": "standard-letter",
  "version": "1.0.0",
  "name": "Standard letter",
  "status": "published",
  "template": "resources/documents/letter.typ",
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
- `template`: the path of the Typst layout in the package, relative to the owning module (for example `resources/documents/letter.typ`). The file must exist and must not be empty; a path that leaves the package is refused. The layout sees itself as `assets/template.typ`. The files are read from the activated package version; they are not documents in the tenant.
- `assets`: further package files (fonts, logos, images), each as `{ "resource": "<package path>", "path": "assets/<name>" }`: `resource` is the file in the package, `path` where the layout reads it (under `assets/`; `assets/template.typ` is reserved for the layout itself).
- `locales`, `defaultLocale`: supported locales; the default must be one of them.
- `documentTypes`: document type keys the template accepts; empty means any type.
- `schema`: an object JSON Schema without `$ref`, declaring `content.body` as an array and every binding target.
- `bindings`: one per target pointer. `source.kind` is `metadata` (`key`: a term), `document` (`field`: `id`, `name`, `documentType`, `versionId` or `createdAt`), `linkedEntity` (`roleKey` of a document-type entity role, `entityTypeKey`, `attribute` or `displayName`) or `constant` (`value`). `/content` and `/content/body` cannot be bound.
- `formatting.currencyPath`: pointer, in the template data, to the ISO currency code that the `money` formatting filter uses.

**Keep the boundary clear.** A template definition does not implement the interactive writer/review workflow of document generations. Template IDs use the restricted slug syntax of this schema and have a separate namespace; do not mechanically apply dotted-key syntax. The template and asset files must exist in the package, asset paths must match the layout and the selected locale must be supported. Rendering checks read access to the source document and refuses a document that changed since it was read.

Full contract: [documentTemplates schema](../../contracts/schema/modules/document-templates.schema.json).

## Connects to

- [Document types](document-types.md) — `documentTypes` restricts which documents may use the template; `linkedEntity` bindings use a document type's entity roles.
- [Terms](terms.md) — `metadata` bindings read a term's value by key.
- [Entity types](entity-types.md) — `linkedEntity` bindings name an entity type and one of its attributes.
- [Document generations](document-generations.md) — the agent-drafted, reviewed alternative for generated documents.
