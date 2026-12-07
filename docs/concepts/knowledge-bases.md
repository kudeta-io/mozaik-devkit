---
title: "Knowledge bases"
description: "A knowledge base describes a retrieval scope."
---

**Concept key:** `knowledgeBases`. **Source:** a directory selected by `definitions.knowledgeBases`.

A knowledge base describes a retrieval scope: the documents or records an agent may search and cite. Use it to give an agent the current case dossier, selected files, a saved document view or a curated catalog instead of the tenant's entire information space. An agent lists the scopes it may use in `knowledgeBaseKeys`.

The source `kind` selects the scope mechanism, and optional `documentTypeKeys` and `classifications` filters narrow it further. The example is suitable for an agent that runs inside a case; it depends on that case context being available.

**Example file:** `src/knowledge-bases/example.json`.

**Example schema:** [knowledgeBases-knowledgeBases.schema.json](../../contracts/schema/definitions/knowledgeBases-knowledgeBases.schema.json).

```json
{
  "key": "office.case-evidence",
  "name": "Current case evidence",
  "source": {
    "kind": "CURRENT_CASE_DOSSIER"
  },
  "documentTypeKeys": [
    "office.supplier-invoice"
  ],
  "classifications": [
    {
      "nodeKey": "office.finance",
      "includeDescendants": true
    }
  ],
  "enabled": true
}
```

## Fields

- `source.kind`: the scope.
  - `TENANT_DOCUMENTS`: the tenant's documents; refused above 10,000 documents.
  - `CURRENT_DOCUMENT`: the document the agent was started on; fails without one.
  - `CURRENT_CASE_DOSSIER`: the dossier of the case the agent runs in; fails outside a case.
  - `DOSSIER`: a seeded dossier, by `namespace` and `dossierKey` (or a tenant `dossierId`).
  - `VIEW`: the documents of a saved view, by `viewKey`.
  - `FILES`: explicit `fileIds`.
  - `CATALOG`: the records of a catalog (`catalogKey`), optionally limited by `entityTypeKeys` and `attributes`.
  - `CORPUS`: a published corpus (`corpusKey`); it takes no filters or profiles of its own.
- `documentTypeKeys`: keep only documents of these types.
- `classifications`: keep only documents classified under one of these taxonomy nodes; `includeDescendants` defaults to `true`.
- `preparationProfileKey`, `embeddingProfileKey`: retrieval profiles. All knowledge bases assigned to one agent must use compatible profiles.

**Keep the boundary clear.** A knowledge assignment narrows eligible evidence; it never grants missing record permissions or tools. A conversation that starts before a case exists cannot require its current-case dossier. Catalog evidence and document evidence retain distinct identities. A scope that is too large (`KNOWLEDGE_SCOPE_TOO_LARGE`) is refused rather than truncated: narrow it with a view, dossier or catalog source.

Full contract: [knowledgeBases schema](../../contracts/schema/modules/knowledge-bases.schema.json). More detail: [Business Capabilities](../how-to/business-capabilities.md).

## Connects to

- [Agents](agents.md) — agents reference knowledge bases in `knowledgeBaseKeys`.
- [Document types](document-types.md) — `documentTypeKeys` filters by document type.
- [Taxonomy](taxonomy.md) — `classifications[].nodeKey` filters by taxonomy node.
- [Views](views.md) — a `VIEW` source reads a saved view by `viewKey`.
- [Document seeds](document-seeds.md) — a `DOSSIER` source names a seeded dossier by `namespace` and `dossierKey`.
- [Catalogs](catalogs.md) — a `CATALOG` source reads catalog records by `catalogKey`.
- [Entity types](entity-types.md) — `source.entityTypeKeys` limits a catalog source to record types.
- [Case types](case-types.md) — `CURRENT_CASE_DOSSIER` uses the dossier of the running case.
