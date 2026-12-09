# Mozaik fundamentals

Read this once before changing a configuration. It is the model every other page assumes.

## What you are editing

A Mozaik tenant behaves the way its **configuration** says: which documents it knows, which
metadata they carry, which cases, tasks, processes, agents, views and dashboards exist. This
project holds that configuration as JSON files, not application code.

- The **configuration** is the folder with `package-manifest.json`. It selects its modules
  (key, namespace, path) and optionally a tenant settings file.
- A **module** is a folder with `manifest.json`. Its `definitions` map names, for each concept
  it uses, the directory under `src/` that holds that concept's definitions, for example
  `"documentTypes": "src/document-types"`. Resources (BPMN and DMN files, prompts, templates,
  fonts, app bundles) live beside them, usually under `resources/`.
- A **definition** is one JSON object in one file. The file name is only for people; the
  `key` (or the identity field the concept declares) is what counts. When the module declares a
  `definitionNamespace`, every key starts with it: `base.supplier-invoice` in namespace `base`.
  A module without one keeps plain keys (as in the gmail-intake example); give new modules a
  namespace, and put `authorization` in a module without one.
- Definitions refer to each other by exact key: a document type lists the term keys of its
  fields, a task names its form, a schedule names an action. A key that does not resolve fails
  the tenant's validation.
- A concept's `settings.json` holds metadata about the concept, never definitions. Keep `$order`
  where it is present. AI configuration, authorization and translations are
  documents rather than collections; see their pages.

[definition-sources.json](contracts/schema/definition-sources.json) lists every concept with its directory
layout, identity field and item schema. Each concept has a page in `docs/concepts/`.

## What the platform does without configuration

An empty configuration still gives a working tenant: uploaded documents go through the Mozaik
Default Pipeline (scanned batches split, text extracted with OCR, language and tables detected,
the document activated and indexed for full-text search), and people can search, browse and work
on tasks. Configuration adds meaning (document types, metadata, classification), work (cases,
tasks, processes, schedules), AI (agents, graphs, knowledge) and presentation (spaces, views,
dashboards, apps). [Features](docs/features.md) lists what can be built and from which concepts.

There is no platform AI key. Every model call runs on the tenant's own provider key, stored as a
secret (`mozaik secret set`). A tenant without one has no AI: AI steps are skipped, and the
default pipeline still indexes documents for full-text search.

## The cycle

1. **Edit** files in this project.
2. **Validate:** `mozaik validate` checks structure and schemas locally, then has the tenant
   validate the configuration (references, composition, processes, generated documents). Only
   the tenant's verdict counts. Run it before and after every change.
3. **Push:** `mozaik push` stores the project as a new, inactive version on the tenant. A version
   label holds one content: without `metadata.version` in `package-manifest.json` the tenant
   names the version after its content (`sha-…`), so every push of changed content is a new
   version. With one, raise it before each push of changed content.
4. **Seed:** `mozaik seed` creates the people and groups the version's organization seeds name
   and the tenant lacks. It never changes what the tenant has. It then loads the datasets the
   configuration's `seed` in `mozaik.json` names (demo or test rows, not part of the package): a
   table already holding its file is left unchanged.
5. **Review:** `mozaik review` shows what activating the version would change and what blocks it.
6. **Activate:** `mozaik activate` makes the version live after the user confirms it.

Editing, pushing and activating are separate steps. Pushing never activates. Activating changes
the live tenant, and activating the previous version again does not undo every effect. Push,
seed and activate only when the user asks, for the tenant they named. `mozaik status` tells
whether this project is the active version, a stored one, or changed.

## Rules for every change

- Read the manifests and the existing definitions before editing; reuse keys, namespaces and
  conventions that are already there.
- Read the concept's page and schema before writing a definition. Never invent fields, action
  keys, tool names or schemas: find them in the kit (`contracts/`) or on the tenant.
- Keep three facts apart: the platform **supports** something (its contract exists), this
  configuration **configures** it, and it is **available now** (permissions, credentials and
  providers are in place). A schema-valid file proves only the first two.
- An agent's review is not a person's approval. Cases, tasks, agents and agent graphs are
  different concepts; keep human decisions with people.
- Keep credentials out of the configuration: declare a secret and let the user set its value.
- Report what you checked and how: local check, tenant validation, review, behaviour actually
  observed. A check you could not run is a limitation, never a pass.

Start with [Getting started](docs/getting-started.md) for a first configuration, or
[Authoring configuration](docs/index.md) to choose concepts. [Glossary](docs/glossary.md)
defines the terms.
