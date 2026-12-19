---
name: mozaik
description: Design, author, review and debug Mozaik tenant configuration packages - document types, entities, catalogs, datasets, cases, tasks, forms, workflows, schedules, agents, documents, spaces, views, dashboards, apps, integrations, permissions and modules - and convert Claude artifacts or other web pages into Mozaik apps. Use for packages, not platform application source.
---

Read [Mozaik fundamentals](../../fundamentals.md) first: the layout of a configuration, what the
platform does on its own, and the validate, push, review and activate cycle. Then read the
workspace's own instructions and the manifests the task touches. Preserve tenant instructions
and the user's unsaved work.

## Decide, discover, implement, verify

- Choose the concepts from [Features](../../docs/features.md) (what can be built, from which
  concepts, actions and tools) and [Authoring configuration](../../docs/index.md). Read the
  page and the schema of every concept you add or change.
- For a broad business request (reporting on other systems' data, automating a process, a team's
  workspace), follow [From a business request to a design](../../docs/how-to/business-request-to-design.md):
  recognise the [solution patterns](../../docs/features.md#solution-patterns), ask what changes
  the design, and have the user agree to the design before building it in slices.
- For a design question use [Architecture decisions](../../docs/how-to/architecture-decisions.md):
  explain the smallest suitable design and the open choices; a conceptual answer needs no scan
  of every file.
- Before a concrete change follow [Authoring workflow](../../docs/how-to/authoring-workflow.md):
  inspect existing definitions, reuse keys and namespaces, find the exact contracts, implement,
  validate, then leave pushing and activation to the user's request.
- Never invent fields, keys, action keys or tool names. The kit's `contracts/` holds the schemas,
  and `../../catalogs/` the platform's actions (`workflow-actions.json`), agent tools
  (`agent-tools.json`), ingestion pipelines (`ingestion-presets.json`) and icon keys (`icons.json`). `mozaik validate`
  warns about an action key or tool rule they do not list. The tenant's MCP server
  (`list_workflow_actions`) says what its platform version actually offers; it wins when the two
  differ.
- Report each [validation layer](../../docs/how-to/validation.md) separately. Missing tools,
  credentials and providers are limitations, never passing checks. Without a tenant, say that
  references between definitions, DMN rules and task queues are still unchecked.
- [Example packages](../../examples/README.md) are complete, validated configurations; each
  concept page also shows a schema-checked example of its own file.

## In Claude Code

Edit files with the native tools and run `mozaik validate` before and after a change: a local
check, then the tenant's validation, which is the one that counts. `mozaik status` compares the
project with the tenant; `mozaik push` stores a new inactive version; `mozaik seed`, `mozaik
review` and `mozaik activate` follow, each only when the user asks for it on that tenant. The
`mozaik` MCP server, signed in through `/mcp` as the user, reads the tenant and runs the
[Admin cycle](../../docs/how-to/admin-cycle.md); never send a package as base64 through it.
Other environments (offline, the web Studio) are in
[Authoring environments](../../docs/how-to/authoring-environments.md). Use only tools that are
actually advertised.

Use [Authoring evaluation scenarios](../../docs/how-to/authoring-evaluations.md) when asked to
assess authoring quality. Do not weaken independent tests or present the agent's own approval
as proof that a configuration works.

## Start here

- [Getting started](../../docs/getting-started.md): a first configuration, from an empty folder to active.
- [Features](../../docs/features.md): what can be built, and how the concepts combine.
- [Glossary](../../docs/glossary.md): the terms, each with one meaning.

## Concept pages

- **Document management:** [Document types (`documentTypes`)](../../docs/concepts/document-types.md), [Terms (`terms`)](../../docs/concepts/terms.md), [Taxonomy (`taxonomy`)](../../docs/concepts/taxonomy.md), [Document features (`documentFeatures`)](../../docs/concepts/document-features.md), [Dossier types (`dossierTypes`)](../../docs/concepts/dossier-types.md), [Intake profiles (`intakeProfiles`)](../../docs/concepts/intake-profiles.md), [Processing profiles (`processingProfiles`)](../../docs/concepts/processing-profiles.md), [Retention (`retention`)](../../docs/concepts/retention.md).
- **Business data and reference information:** [Entity types (`entityTypes`)](../../docs/concepts/entity-types.md), [Relationship types (`relationshipTypes`)](../../docs/concepts/relationship-types.md), [Entity seeds (`entitySeeds`)](../../docs/concepts/entity-seeds.md), [Catalogs (`catalogs`)](../../docs/concepts/catalogs.md), [Lists (`lists`)](../../docs/concepts/lists.md), [Datasets (`datasets`)](../../docs/concepts/datasets.md).
- **Business processes and human work:** [Case types (`caseTypes`)](../../docs/concepts/case-types.md), [Task definitions (`taskDefinitions`)](../../docs/concepts/task-definitions.md), [Forms (`forms`)](../../docs/concepts/forms.md), [BPMN definitions (`bpmnDefinitions`)](../../docs/concepts/bpmn-definitions.md), [Decisions (`decisions`)](../../docs/concepts/decisions.md), [Business roles (`businessRoles`)](../../docs/concepts/business-roles.md), [Business calendars (`businessCalendars`)](../../docs/concepts/business-calendars.md), [Schedules (`schedules`)](../../docs/concepts/schedules.md), [Services (`services`)](../../docs/concepts/services.md).
- **AI and knowledge:** [AI configuration (`aiConfig`)](../../docs/concepts/ai-configuration.md), [Knowledge bases (`knowledgeBases`)](../../docs/concepts/knowledge-bases.md), [Shared skills (`skills`)](../../docs/concepts/shared-skills.md), [Agents (`agents`)](../../docs/concepts/agents.md), [Agent graphs (`agentGraphs`)](../../docs/concepts/agent-graphs.md), [Chatbots (`chatbots`)](../../docs/concepts/chatbots.md).
- **Document generation:** [Document templates (`documentTemplates`)](../../docs/concepts/document-templates.md), [Document generations (`documentGenerations`)](../../docs/concepts/document-generations.md).
- **Workspaces and reporting:** [Spaces (`spaces`)](../../docs/concepts/spaces.md), [Views (`views`)](../../docs/concepts/views.md), [Dashboards (`dashboards`)](../../docs/concepts/dashboards.md), [Apps (`apps`)](../../docs/concepts/apps.md).
- **Integrations and communication:** [Sources (`sources`)](../../docs/concepts/sources.md), [Integrations (`integrations`)](../../docs/concepts/integrations.md), [ePost (`epost`)](../../docs/concepts/epost.md), [Notification policy (`notificationPolicy`)](../../docs/concepts/notification-policy.md).
- **Identity, permissions and security:** [Organization seeds (`organizationSeeds`)](../../docs/concepts/organization-seeds.md), [Authorization (`authorization`)](../../docs/concepts/authorization.md), [Tool policy (`toolPolicy`)](../../docs/concepts/tool-policy.md), [Secrets (`secrets`)](../../docs/concepts/secrets.md).
- **Packaging and shared configuration:** [Configuration packages](../../docs/concepts/configuration-packages.md), [Module packages](../../docs/concepts/module-packages.md), [Tenant settings](../../docs/concepts/tenant-settings.md), [Translations (`translations`)](../../docs/concepts/translations.md), [Key-value stores (`keyValueStores`)](../../docs/concepts/key-value-stores.md).

## How-to guides

- [Authoring workflow and completion criteria](../../docs/how-to/authoring-workflow.md): The stages of a change, from understanding the request to activation, and what to report at handoff.
- [Authoring environments](../../docs/how-to/authoring-environments.md): What each place you author from can do: Claude Code with the mozaik CLI, offline, or the web Studio.
- [From a business request to a design](../../docs/how-to/business-request-to-design.md): Turn a broad business request into questions, a solution design the user agrees to, and slices that each validate.
- [Choose the smallest correct Mozaik design](../../docs/how-to/architecture-decisions.md): Start with the business outcome, inputs, outputs, responsible people and failure consequences.
- [Validation, evidence and delivery](../../docs/how-to/validation.md): What each check proves, how to run it with the mozaik CLI or in the web Studio, and how to report it.
- [Admin MCP authoring and diagnostic cycle](../../docs/how-to/admin-cycle.md): Review, activate, test and diagnose a configuration through the tenant's admin MCP server, after mozaik push.
- [Engineering patterns: guarantees and authored responsibilities](../../docs/how-to/engineering-patterns.md): What the platform guarantees (idempotency, concurrency, retries, permissions) and what remains the author's responsibility.
- [Converting a web artifact into an app](../../docs/how-to/converting-artifacts.md): A Claude artifact, an exported HTML page or a prototype often becomes a Mozaik app.
- [Seeding and importing documents](../../docs/how-to/document-imports.md): Create documents with their type, metadata, text, relations, access and source history: seed a demo tenant with mozaik seed, or migrate from another system with mozaik documents import.
- [Writing and reviewing agent prompts](../../docs/how-to/agent-prompts.md): Use this guide when creating, changing or reviewing a tenant agent's prompt.
- [Authoring structured human questions](../../docs/how-to/human-questions.md): Read this guide before creating an agent graph that asks a person for clarification.
- [Configurable action approvals](../../docs/how-to/approvals.md): An approval belongs to a business action, not to an agent or to the case as a whole.
- [Forms, catalogs, schedules, and administration](../../docs/how-to/business-capabilities.md): Reusable forms, catalogs of entity records, catalog knowledge for agents, scheduled starts and the administrative MCP tools.
- [Evaluate authoring quality](../../docs/how-to/authoring-evaluations.md): Review scenarios that test whether an agent designs, discovers and reports correctly, and how to grade them.
