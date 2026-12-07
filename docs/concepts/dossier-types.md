---
title: "Dossier types"
description: "A dossier type gives a business identity to a collection of documents, such as a service request dossier or a property file."
---

**Concept key:** `dossierTypes`. **Source:** a directory selected by `definitions.dossierTypes`.

A dossier type gives a business identity to a collection of documents, such as a service request dossier or a property file. Use it when browsing and presentation should distinguish kinds of evidence collections, for example to show customer records as a classification tree and correspondence as a plain list.

The definition supplies a stable `key`, a `label` and an optional `description`. Activation creates the type and keeps its identity across updates; new dossiers can then be created with it. Individual dossiers hold documents and relationships; the type is only their vocabulary and configuration anchor.

**Example file:** `src/dossier-types/example.json`.

**Example schema:** [dossierTypes-dossierTypes.schema.json](../../contracts/schema/definitions/dossierTypes-dossierTypes.schema.json).

```json
{
  "key": "office.service-dossier",
  "label": "Service request dossier",
  "description": "Documents supporting one service request."
}
```

## Dossier browsing

How a dossier of a given type is browsed (list or classification tree, the taxonomy root, columns, sort, explicit document-type placements) is configured per dossier type key in tenant settings, under `dossierBrowsing.byType`, with the fully qualified composed type key. See [Tenant settings](tenant-settings.md). The tree is virtual: it never moves or reclassifies a document, and dossiers without a matching setting keep their current presentation.

**Keep the boundary clear.** A dossier type is not a document type, a folder or an automatic retention or access rule. Do not infer required documents or orchestration from the label; configure those through case types and policies.

Full contract: [dossierTypes schema](../../contracts/schema/modules/dossier-types.schema.json).

## Connects to

- [Tenant settings](tenant-settings.md) — `dossierBrowsing.byType` keys are dossier type keys.
- [Taxonomy](taxonomy.md) — a classification tree is rooted at a taxonomy node (`taxonomyRootKey`).
- [Document types](document-types.md) — the tree places documents by their type's default taxonomy node.
