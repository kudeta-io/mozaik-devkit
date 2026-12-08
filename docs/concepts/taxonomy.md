---
title: "Taxonomy"
description: "A taxonomy is the tenant’s vocabulary for organizing documents into business categories."
---

**Concept key:** `taxonomy`. **Source:** a directory selected by `definitions.taxonomy`.

A taxonomy is the tenant’s vocabulary for organizing documents into business categories. Use it when people need to browse or filter by subject, such as Finance, Facilities or Correspondence, independently of the document’s technical format.

Nodes have stable keys and may reference a parent through `parentKey`, forming a tree. Document types recommend or constrain taxonomy nodes; views, dossier trees, knowledge bases and document routing consume the classification. Keep category labels understandable to users and keys stable when labels change.

**Example file:** `src/taxonomy/example.json`.

**Example schema:** [taxonomy-nodes.schema.json](../../contracts/schema/definitions/taxonomy-nodes.schema.json).

**Complete example package:** [invoice-routing-package](../../examples/invoice-routing-package/package-manifest.json).

```json
{
  "key": "office.finance",
  "label": "Finance",
  "description": "Invoices, statements and financial correspondence",
  "icon": "folder",
  "iconColor": "#2563EB"
}
```

## Fields

- `key`, `label`, `description`: identity and user-facing text.
- `parentKey`: the parent node's key; omit for a root. The parent must exist in the composed configuration.
- `sortOrder`: position among siblings.
- `status`: `ACTIVE` (default) or `INACTIVE`.
- `icon`: a key from the [icon catalog](../../catalogs/icons.json); omit for the default taxonomy icon.
- `iconColor`: a hexadecimal web color (`#RGB`, `#RGBA`, `#RRGGBB` or `#RRGGBBAA`); omit to inherit the theme color.

## Appearance

`icon` and `iconColor` change presentation only, never classification, ordering or access. Colors are not restricted to the UI's semantic palette; prefer opaque, contrasting colors for small icons. They appear in administration, classification facets and dossier trees. When a dossier tree compacts a path of single-child nodes, the path uses the deepest configured icon and color; if its last node is a document type without an appearance, the taxonomy icon immediately above it is kept.

A common pattern is separate roots for business documents and technical resources (templates, fonts, logos), so saved views can search one branch; see [Views](views.md).

**Keep the boundary clear.** Taxonomy is not a document type, a folder tree, an approval state or an access grant. Putting a document in Finance does not by itself make it confidential, and hiding a branch from a view does not protect its documents.

Full contract: [taxonomy schema](../../contracts/schema/modules/taxonomy.schema.json).

## Connects to

- [Document types](document-types.md) — `defaultTaxonomyNodeKeys` and `allowedTaxonomyNodeKeys` reference nodes by key.
- [Document seeds](document-seeds.md) — seeded documents are classified with `taxonomyKeys`.
- [Knowledge bases](knowledge-bases.md) — `classifications[].nodeKey` narrows a retrieval scope to a branch.
- [Document generations](document-generations.md) — `references[].taxonomyKey` selects reference documents by classification.
- [Views](views.md) — FILE views filter `taxonomy_node_ids` by node key, including descendants.
- [Decisions](decisions.md) — document-routing decisions match `taxonomyNodeKeys` and `taxonomyKeys`.
- [Tenant settings](tenant-settings.md) — `dossierBrowsing.byType.*.taxonomyRootKey` roots a dossier classification tree.
