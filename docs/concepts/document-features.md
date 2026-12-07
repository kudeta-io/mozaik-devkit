---
title: "Document features"
description: "Document features name characteristics detected or reported about a document, such as the presence of a Swiss QR payment slip."
---

**Concept key:** `documentFeatures`. **Source:** a directory selected by `definitions.documentFeatures`.

Document features name characteristics detected or reported about a document, such as the presence of a Swiss QR payment slip. Use them when a characteristic influences interpretation or classification without being the document’s entire business identity. Use a [document type](document-types.md) for what the document is, and a [term](terms.md) for a value read from it.

A feature carries a `label`, an optional `category` and `description`, a `source` naming the detector that reports it, a `status` (`ACTIVE`/`INACTIVE`) and an optional `defaultDocumentTypeKey`, the type a document with this feature usually has. The source must correspond to a capability the platform actually provides.

**Example file:** `src/document-features/example.json`.

**Example schema:** [documentFeatures-documentFeatures.schema.json](../../contracts/schema/definitions/documentFeatures-documentFeatures.schema.json).

```json
{
  "key": "office.payment-slip",
  "label": "Payment slip present",
  "category": "payments",
  "status": "ACTIVE"
}
```

**Keep the boundary clear.** A feature declaration does not implement OCR, a QR decoder or a new extraction algorithm. An arbitrary source string is not evidence that a processor exists. Keep the feature key separate from the metadata terms used to store extracted values.

Full contract: [documentFeatures schema](../../contracts/schema/modules/document-features.schema.json).

## Connects to

- [Document types](document-types.md) — `defaultDocumentTypeKey` names the type usually associated with the feature.
- [Terms](terms.md) — extracted values belong in terms, not in the feature.
