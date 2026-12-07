---
title: "Glossary"
description: "The words the Mozaik authoring documentation uses, each with one meaning."
---

The documentation uses each of these words with one meaning. Concept names link to their page.

| Term | Meaning |
| --- | --- |
| Action | A registered platform operation with a key (such as `platform.case.checkServiceLevels`) and an input contract, run by a BPMN service task or a [schedule](concepts/schedules.md). Action keys are never invented: they come from the tenant's catalog. |
| Activate | Make a stored version the tenant's live configuration (`mozaik activate`). It runs durable steps bound to the reviewed version; activating an older version again does not undo every effect. |
| Agent | A focused AI role with instructions, permitted tools and knowledge ([Agents](concepts/agents.md)). Its review is never a person's approval. |
| Agent graph | Agents and tools connected with typed intermediate results ([Agent graphs](concepts/agent-graphs.md)). |
| Case | A long-lived business matter with its documents, participants, tasks and milestones, of a [case type](concepts/case-types.md). |
| Concept | One kind of definition, such as `documentTypes` or `schedules`. Each has a schema and a page in `docs/concepts/`. |
| Configuration | The complete set of modules and tenant settings a tenant runs, rooted at `package-manifest.json` ([Configuration packages](concepts/configuration-packages.md)). |
| Definition | One JSON object in one file, of one concept, identified by its key. |
| Dossier | A collection of documents with a business identity, of a [dossier type](concepts/dossier-types.md). |
| Entity | A structured business record (a supplier, a person, a property) of an [entity type](concepts/entity-types.md). |
| Intake | What happens to a document when it arrives: splitting, text extraction, classification, indexing. Chosen by an [intake profile](concepts/intake-profiles.md); without one, the Mozaik Default Pipeline. |
| Key | The identity of a definition. In a module with a `definitionNamespace`, it starts with that namespace: `base.supplier-invoice`. Definitions refer to each other by full key. |
| Module | A folder with `manifest.json` grouping the definitions and resources of one capability under one namespace ([Module packages](concepts/module-packages.md)). |
| Namespace | The prefix that makes a module's keys unique across modules. |
| Push | Store the project as a new, inactive version on the tenant (`mozaik push`). |
| Resource | A non-JSON file a definition points to: a BPMN or DMN file, a prompt, a template, a font, an app bundle. |
| Review | What activating a version would change, and what blocks it (`mozaik review`). |
| Secret | A confidential value (an API key, a mailbox credential) the configuration declares by key and the tenant administrator sets (`mozaik secret set`). It is never in the configuration. |
| Space | A workspace area grouping the documents, cases, tasks, views and services of one business area ([Spaces](concepts/spaces.md)). |
| Standalone module | A module built and installed on its own (`.mozaikmod`) into an existing configuration; it needs a version and exact dependencies. |
| Task | Work assigned to a person, group or queue, described by a [task definition](concepts/task-definitions.md). |
| Tenant | One organization's isolated Mozaik: its users, documents, records and active configuration. |
| Validation | The local check (structure and schemas, `mozaik validate --local`) and the tenant's validation (references, composition, processes; `mozaik validate`). Only the tenant's verdict counts, and neither proves that a provider is connected. |
| Version | A configuration stored on the tenant. One version is active; others are stored. |
| View | A saved query over documents, dossiers, cases, tasks, processes or entities ([Views](concepts/views.md)). |
