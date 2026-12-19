---
title: "Intake profiles"
description: "An intake profile selects how newly arriving documents are prepared, classified and reviewed."
---

**Concept key:** `intakeProfiles`. **Source:** a directory selected by `definitions.intakeProfiles`.

An intake profile selects how newly arriving documents are prepared, classified and reviewed. Use different profiles when a lightweight scan, a deeper extraction path or a dedicated mailroom needs distinct intake behavior. Sources and connectors can select a profile by key; otherwise the default profile applies.

## The default pipeline

**You don't need one to start.** A configuration that declares no intake profile, and
deploys no `document-ingestion-v1` process of its own, gets the built-in **Mozaik Default
Pipeline** (`mozaik.default-intake`). It does only what the platform does itself: it splits
scanned batches, creates thumbnails, extracts text (with OCR), detects the language and
tables, activates every upload and indexes it for full-text search. It calls no AI model, so
it works for a tenant without an AI key, and it creates no review tasks and needs no groups.
It does not classify: documents stay without a type, and reclassifying one is refused
(`RECLASSIFICATION_UNAVAILABLE`). For classification and field extraction, select the Fast
or Deep pipeline.

`mozaik validate` reports it as `intake.defaultPipelineAdded`, and the activation review names it. Declare a profile of your own when you need classification, review routing or
the Deep pipeline; the default then no longer applies. You can also select it explicitly,
which `mozaik init` does for a new project:

```json
{
  "key": "office.default-intake",
  "label": "Office intake",
  "isDefault": true,
  "ingestionPipeline": { "preset": "default", "version": "1.0.0" }
}
```

The `default` preset accepts `financialTableConfidence`, and rejects review groups and routing.

## Standard Fast and Deep pipelines

`ingestionPipeline` selects a product-owned pipeline and its exact version. The product supplies the process and review-task templates when the configuration is composed; the package supplies document types, extraction hints, AI settings, thresholds and the review groups. Do not copy or edit the standard pipeline.

- `fast` keeps lightweight OCR and table enrichment; `deep` adds layout-aware preparation and entity-graph extraction. Both classify and extract with AI, using the tenant's own provider key (see [AI configuration](ai-configuration.md)). Before the AI, the type is matched from the **file name**: a file name that contains a document type's key or name (accents, case and punctuation ignored, so `client-letter-2026.pdf` matches a type named "Client letter") is typed at 0.90 to 0.95 confidence, above the default acceptance threshold of 0.85, with no review task and no AI call. Name types so that this cannot misfire on your users' file names, or test with neutral names.
- On a tenant without an AI key (none declared, or declared without a value) both finish without AI: the document becomes active and searchable, and keeps the type and metadata that file names, codes and rules gave it. No review task is created for the skipped steps. Its lifecycle panel says "No AI key configured" and offers an administrator **Run AI steps**, which runs the pipeline again once the key is set.
- `classificationThreshold` and `financialTableConfidence` are numbers between 0 and 1.
- `operatorGroupKeys` and `reviewerGroupKeys` name groups of the tenant's organization (declare them in [organization seeds](organization-seeds.md)); module dependencies must allow the reference.
- The version must be available on the tenant; there is no fallback to the latest version.
- `ingestionPipeline` was formerly named `standardWorkflow`; that name is still accepted, and validation reports `intake.pipelineFieldRenamed` until you rename it. Don't use both in one profile.

**Example file:** `src/intake-profiles/example.json`.

**Example schema:** [intakeProfiles-intakeProfiles.schema.json](../../contracts/schema/definitions/intakeProfiles-intakeProfiles.schema.json).

**Complete example package:** [invoice-routing-package](../../examples/invoice-routing-package/package-manifest.json).

```json
{
  "key": "office.default-intake",
  "label": "Office intake",
  "isDefault": true,
  "orchestrationMode": "BPMN",
  "ingestionPipeline": {
    "preset": "fast",
    "version": "1.0.0",
    "classificationThreshold": 0.85,
    "financialTableConfidence": 0.75,
    "operatorGroupKeys": [
      "office.operators"
    ],
    "reviewerGroupKeys": [
      "office.reviewers"
    ]
  }
}
```

Version **1.1.0** adds optional routing of review and business work through [DMN decisions](decisions.md): the profile's `routing` names an intervention and a dispatch decision with exact versions, the allowed task definitions and queues, and a fallback. A profile selecting 1.1.0 must supply that routing configuration; no 1.0.0 profile is upgraded automatically.

Entity review is a tenant-wide review binding: an existing tenant template is kept; without one, all standard profiles must share the same operator groups, and validation rejects conflicting bindings rather than routing reviews to an arbitrary profile. Other review templates are per profile.

## Custom profiles

A profile without `ingestionPipeline` runs a process of the package: `orchestrationMode` (`BPMN`, `SYSTEM_AUTOMATION` or `DISABLED`), `workflowProcessKey` and optional `contentRefreshWorkflowProcessKey` name [BPMN definitions](bpmn-definitions.md); `steps`, `typeDetection`, `activationPolicy` and `failurePolicy` describe it. Prefer a standard pipeline for new packages.

**Keep the boundary clear.** Do not combine `ingestionPipeline` with custom process keys, custom steps or `typeDetection`. At most one active profile may set `isDefault`. Editing or upgrading a profile never reprocesses existing documents; running processes keep the version they started with.

Full contract: [intakeProfiles schema](../../contracts/schema/modules/intake-profiles.schema.json).

## Connects to

- [Sources](sources.md) — `intakeProfileKey` on a source selects the profile for imported content.
- [Organization seeds](organization-seeds.md) — `operatorGroupKeys` and `reviewerGroupKeys` name tenant groups.
- [Decisions](decisions.md) — version 1.1.0 `routing` calls DMN decisions by key and version.
- [Task definitions](task-definitions.md) — `routing.allowedTaskDefinitionKeys` and `fallbackTaskDefinitionKey` reference task templates.
- [BPMN definitions](bpmn-definitions.md) — custom profiles name processes with `workflowProcessKey`.
- [Document types](document-types.md) — the Fast and Deep pipelines classify into these types, using their hints and routing rules.
- [Processing profiles](processing-profiles.md) — per-type processing within the intake journey.
- [AI configuration](ai-configuration.md) — classification and extraction use the tenant's AI settings and key.
