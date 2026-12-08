---
title: "Processing profiles"
description: "A processing profile groups the processing steps appropriate to an already understood document."
---

**Concept key:** `processingProfiles`. **Source:** a directory selected by `definitions.processingProfiles`.

A processing profile groups the processing steps appropriate to an already understood document. Use one when, for example, invoice documents need entity and metadata extraction while reference PDFs only need text preparation.

A document type selects it through `processingProfileKey`. Steps have a `key`, a `label`, an `enabled` flag and step-specific `options`. The step keys the platform reads are `classification`, `extract-entities` and `extract-metadata`: they decide which AI steps follow classification when a document is processed again. `start-workflow` (with `options.workflowProcessKey`) and `activate-document` are accepted and checked for consistency (not both enabled, a deployable process key), but nothing runs them yet. Validation refuses any other step key. The standard Fast and Deep pipelines of an [intake profile](intake-profiles.md) carry their own steps.

**Example file:** `src/processing-profiles/example.json`.

**Example schema:** [processingProfiles-processingProfiles.schema.json](../../contracts/schema/definitions/processingProfiles-processingProfiles.schema.json).

```json
{
  "key": "office.invoice-processing",
  "label": "Invoice processing",
  "steps": [
    {
      "key": "extract-metadata",
      "label": "Extract invoice metadata",
      "enabled": true
    }
  ]
}
```

**Keep the boundary clear.** An intake profile controls the arrival journey; a processing profile describes processing options for a document type within it. Neither profile overrides authorization or evidence checks, and editing a profile does not reprocess existing documents.

Full contract: [processingProfiles schema](../../contracts/schema/modules/processing-profiles.schema.json).

## Connects to

- [Document types](document-types.md) — `processingProfileKey` selects the profile for a type.
- [Intake profiles](intake-profiles.md) — the intake pipeline runs before and around these steps.
