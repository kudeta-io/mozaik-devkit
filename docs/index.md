---
title: "Authoring configuration"
description: "A guide to tenant configuration in nine categories, with a chapter and schema-checked example for every concept."
tableOfContents:
  minHeadingLevel: 2
  maxHeadingLevel: 3
---

This guide explains how to design a Mozaik tenant configuration. It has a page for every
concept a configuration can contain, plus configuration packages, module packages and tenant
settings. Read it to decide **what to configure and why**; follow the linked schemas for the
complete field-level contract.

New here? Read [Mozaik fundamentals](../fundamentals.md), then [Getting started](getting-started.md)
for a first configuration. [Features](features.md) lists what you can build and which concepts
each feature combines; the [Glossary](glossary.md) defines the terms.

The examples use the fictional `office` namespace. They are small, schema-checked
examples of individual definitions, **not a complete deployable tenant**. Referenced
keys, prompt files, BPMN/DMN resources, templates, identities and providers must be
supplied by the composed installation. A schema-valid definition is not proof that
a deployed runtime implements every optional field or that an external service is
connected. The Contracts version shipped with the target server is authoritative.

## Before you start

A tenant configuration assembles versioned modules. A module's `manifest.json`
selects the source directories containing its definitions; definitions use stable,
qualified keys to refer to one another. Resources such as prompt files, fonts and
BPMN documents accompany those definitions. The [packaging chapters](#packaging-and-shared-configuration)
explain the complete layout and release settings.

Read by business responsibility using the categories below, or use the quick
lookup table to find a starting point. Validate individual definitions against
their schemas, then validate the composed package against the target server.
See [Validation and maintenance](#validation-and-maintenance) for the distinction
between structural validation and a verified live workflow.

- [Document management](#document-management)
- [Business data and reference information](#business-data-and-reference-information)
- [Business processes and human work](#business-processes-and-human-work)
- [AI and knowledge](#ai-and-knowledge)
- [Document generation](#document-generation)
- [Workspaces and reporting](#workspaces-and-reporting)
- [Integrations and communication](#integrations-and-communication)
- [Identity, permissions and security](#identity-permissions-and-security)
- [Packaging and shared configuration](#packaging-and-shared-configuration)

### Choose the right concept

| What you want to achieve | Start with | Common companion |
| --- | --- | --- |
| Distribute a reusable business capability | Module package | Configuration package |
| Classify documents and collect metadata | Taxonomy, terms, document types | Intake and processing profiles |
| Track business people, companies or products | Entity types | Entity seeds, relationships, catalogs |
| Give AI a focused role and evidence | Agents, knowledge bases | Agent graphs, tool policy |
| Collect structured human input | Forms | Task definitions, case types |
| Coordinate a durable business journey | Case types or BPMN definitions | Tasks, decisions, schedules |
| Generate a reviewed PDF | Document generations | Typst templates, graphs, document templates |
| Present a focused workspace | Spaces, views | Services, dashboards |
| Import external files or email | Sources | Secrets, intake profiles |
| Exchange service requests or correspondence | Integrations or ePost | Secrets, workflows |
| Control access and notifications | Authorization, tool policy | Organization seeds, notification policy |
| Localize tenant-authored labels | Translations | Tenant settings |

## Document management

Define what documents mean, which metadata they carry, how they are classified, and how they enter processing. Start here when building a content-based capability. External connections that supply content belong under [Sources](concepts/sources.md).

- [Document types](concepts/document-types.md) (`documentTypes`): Document types describe business documents, such as a supplier invoice, contract or correspondence letter.
- [Terms](concepts/terms.md) (`terms`): Terms define named metadata fields and their value types.
- [Taxonomy](concepts/taxonomy.md) (`taxonomy`): A taxonomy is the tenant’s vocabulary for organizing documents into business categories.
- [Document features](concepts/document-features.md) (`documentFeatures`): Document features name characteristics detected or reported about a document, such as the presence of a Swiss QR payment slip.
- [Dossier types](concepts/dossier-types.md) (`dossierTypes`): A dossier type gives a business identity to a collection of documents, such as a service request dossier or a property file.
- [Intake profiles](concepts/intake-profiles.md) (`intakeProfiles`): An intake profile selects how newly arriving documents are prepared, classified and reviewed.
- [Processing profiles](concepts/processing-profiles.md) (`processingProfiles`): A processing profile groups the processing steps appropriate to an already understood document.
- [Retention](concepts/retention.md) (`retention`): Retention keeps documents from being deleted until the period a rule sets has ended.

## Business data and reference information

Model the people, organizations and other business records that documents refer to. Use relationships to connect records and reference collections to make recurring selections consistent.

- [Entity types](concepts/entity-types.md) (`entityTypes`): An entity type defines the structure of records such as organizations, people, products or buildings.
- [Relationship types](concepts/relationship-types.md) (`relationshipTypes`): Relationship types define meaningful connections between business records.
- [Entity seeds](concepts/entity-seeds.md) (`entitySeeds`): Entity seeds supply a small, package-owned set of initial business records.
- [Catalogs](concepts/catalogs.md) (`catalogs`): A catalog is a named set of entity records offered for business selection and lookup.
- [Lists](concepts/lists.md) (`lists`): Lists provide labeled values for metadata or forms.
- [Datasets](concepts/datasets.md) (`datasets`): A dataset is a set of typed tables for business-intelligence reporting over tabular data that is too large or too flat to model as records, such as the facts and dimensions of a star schema exported from another system.

## Business processes and human work

Describe the journey from a request to an outcome: its cases, human tasks, inputs, rules and timing. Connect [agents](concepts/agents.md) where AI contributes to a step; keep durable process coordination and human responsibility explicit.

- [Case types](concepts/case-types.md) (`caseTypes`): A case type defines a business situation with a dossier, inputs, participants and optional CMMN plan, forms, actions, milestones and artifact history.
- [Task definitions](concepts/task-definitions.md) (`taskDefinitions`): A task definition describes work assigned to a person, group, queue or agent.
- [Forms](concepts/forms.md) (`forms`): Forms define reusable user-input schemas and presentation.
- [BPMN definitions](concepts/bpmn-definitions.md) (`bpmnDefinitions`): A BPMN definition registers an executable process resource and its bindings.
- [Decisions](concepts/decisions.md) (`decisions`): A decision definition registers a versioned rule resource, currently DMN, with input/output schema references.
- [Business roles](concepts/business-roles.md) (`businessRoles`): Business roles provide stable names for responsibilities in the tenant’s domain, such as case coordinator or technical reviewer.
- [Business calendars](concepts/business-calendars.md) (`businessCalendars`): A business calendar describes working weekdays, daily time intervals, holidays and timezone.
- [Schedules](concepts/schedules.md) (`schedules`): A schedule periodically dispatches a registered workflow action.
- [Services](concepts/services.md) (`services`): A service describes an outcome users can start: prepare a letter, submit a request or launch a process.

## AI and knowledge

Configure how AI receives evidence, follows business instructions and coordinates specialist work. Tenant-wide AI policy, retrieval scope and the instructions for an individual agent have separate responsibilities.

- [AI configuration](concepts/ai-configuration.md) (`aiConfig`): AI configuration supplies tenant-wide provider connections, model defaults, model routing, task policies and LangGraph settings.
- [Knowledge bases](concepts/knowledge-bases.md) (`knowledgeBases`): A knowledge base describes a retrieval scope.
- [Shared skills](concepts/shared-skills.md) (`skills`): A shared skill is a portable procedure following the Agent Skills standard.
- [Agents](concepts/agents.md) (`agents`): An agent declares a focused AI role: its instructions, optional model/provider choice, permitted tools, knowledge scopes and how users encounter it.
- [Agent graphs](concepts/agent-graphs.md) (`agentGraphs`): An agent graph connects AI specialists and typed intermediate results.
- [Chatbots](concepts/chatbots.md) (`chatbots`): The chatbot contract configures a named retrieval-oriented question-answering experience with its own instructions and source references.

## Document generation

Turn approved content into a reusable document or rendered artifact. Templates define layouts and bindings over files the package ships, and generation definitions describe a drafting and review journey. Combine them with [forms](concepts/forms.md), [agents](concepts/agents.md) and [human tasks](concepts/task-definitions.md) when input or approval is required.

- [Document templates](concepts/document-templates.md) (`documentTemplates`): A document template connects a reusable Typst layout to a data schema and bindings.
- [Document generations](concepts/document-generations.md) (`documentGenerations`): A document-generation definition joins a structured draft schema, preparation graphs, review fields, calculations and a rendering workflow.

## Workspaces and reporting

Give users a focused place to work, find relevant records and understand operational results. A space arranges the experience; [authorization](concepts/authorization.md) separately controls permitted access.

- [Spaces](concepts/spaces.md) (`spaces`): A space gives people a coherent area for related documents, cases, tasks, agents and navigation.
- [Views](concepts/views.md) (`views`): A view saves a query and display choices for a business record scope.
- [Dashboards](concepts/dashboards.md) (`dashboards`): Dashboards combine metric definitions into an operational view.
- [Apps](concepts/apps.md) (`apps`): An app is a small web page shipped in the package and opened inside the workspace, for visualisations the built-in dashboards do not draw.

## Integrations and communication

Connect external content and services, deliver correspondence, and notify the right people. These definitions describe connections and communication policy; their credentials are declared through [secrets](concepts/secrets.md).

- [Sources](concepts/sources.md) (`sources`): Sources declare where incoming content is read and where it is placed.
- [Integrations](concepts/integrations.md) (`integrations`): Integrations group reusable schemas, connection declarations, inbound/outbound API definitions and workflow bindings for an external system.
- [ePost](concepts/epost.md) (`epost`): ePost configures connections for a supported postal/digital delivery service.
- [Notification policy](concepts/notification-policy.md) (`notificationPolicy`): Notification policy describes which supported events produce notifications and which related people receive them.

## Identity, permissions and security

Seed the organizational structure the configuration expects, then define which resources and tools its actors can use. Keep access policy and confidential configuration explicit when assembling a tenant capability.

- [Organization seeds](concepts/organization-seeds.md) (`organizationSeeds`): The tenant owns its organization: its departments, teams and groups, the people in them and how they relate.
- [Authorization](concepts/authorization.md) (`authorization`): Authorization declares access-level vocabulary, subject aliases and policy-file selections.
- [Tool policy](concepts/tool-policy.md) (`toolPolicy`): Tool policy controls which registered tools are available and whether they require approval.
- [Secrets](concepts/secrets.md) (`secrets`): The secrets concept declares the identities of confidential values required by an installation.

## Packaging and shared configuration

Assemble definitions into reusable modules and complete tenant releases. Place shared settings, localization and auxiliary state here, after understanding the business concepts they support.

- [Configuration packages](concepts/configuration-packages.md): A configuration package selects the complete capability set for one tenant release.
- [Module packages](concepts/module-packages.md): A module packages related definitions and resources as a versioned capability.
- [Tenant settings](concepts/tenant-settings.md): Tenant settings hold cross-capability defaults such as localization, branding, search categories, case assignment bindings, dossier browsing and personal-data retention.
- [Translations](concepts/translations.md) (`translations`): Translations provide locale-specific text for tenant-authored labels and supported messages.
- [Key-value stores](concepts/key-value-stores.md) (`keyValueStores`): A key-value store definition describes a controlled storage space for small auxiliary values.

## How the concepts work together

A correspondence capability illustrates the separation of responsibilities:

1. A **module** declares a letter **document type**, its **terms**, **taxonomy**
   and ships the template, font and logo files.
2. A **knowledge base** scopes relevant evidence. A **writer agent** drafts
   structured content; a **reviewer agent** checks it in an **agent graph**.
3. A **document generation** binds the draft, graph, review fields and rendering.
   Its workflow owns human questions and the separate approval that permits PDF
   generation. A **document template** is useful where metadata binding, rather
   than an interactive drafting journey, is the required mechanism.
4. A **case type** collects the request and dossier. **Forms** and **task
   definitions** describe human work; **BPMN** or CMMN coordinates durable steps.
5. A **service** starts the journey in a **space**. **Views** find its records;
   **dashboard metrics** summarize the selected operational questions.
6. **Organization seeds**, **authorization** and **tool policy** govern access and
   actions. **Notification policy** informs the relevant people. Optional
   **ePost** delivery is a separate action after document approval.
7. The complete **configuration package** selects the module and tenant-wide
   settings. Validation and activation pin the resulting release; subsequent
   edits do not rewrite existing cases, reviews or generated artifacts.

Not every capability needs every concept. Start with the smallest meaningful
business outcome and add definitions only where a real responsibility requires
them. For example, a simple read-only handbook assistant may need a knowledge
base and agent without a case, BPMN process or document generation.

## Validation and maintenance

Check each definition against its item schema, then validate the composed package
against the target server’s contracts. Structural checks catch shape and source
errors; backend checks resolve references, resources, namespaces, compatible
bindings and installation policy. Neither establishes provider connectivity,
operator access, rendering quality or successful live workflow behavior.

Use a bounded authorized test scenario to verify the actual journey. Keep draft
questions, human approval, customer acceptance and external delivery distinct.
Review activation plans and seed changes before applying them. Preserve exact
release identities, migration constraints, credentials and live tenant data.

Every JSON example in this guide is checked against the schema it links, and every
concept in [definition-sources.json](../contracts/schema/definition-sources.json) has a page. The schemas remain the
field-level authority; that a field validates does not prove that your tenant's
platform version implements it or that its provider is connected.

## How-to guides

Procedures that span several concepts.

- [Authoring workflow and completion criteria](how-to/authoring-workflow.md): The stages of a change, from understanding the request to activation, and what to report at handoff.
- [Authoring environments](how-to/authoring-environments.md): What each place you author from can do: Claude Code with the mozaik CLI, offline, or the web Studio.
- [From a business request to a design](how-to/business-request-to-design.md): Turn a broad business request into questions, a solution design the user agrees to, and slices that each validate.
- [Choose the smallest correct Mozaik design](how-to/architecture-decisions.md): Start with the business outcome, inputs, outputs, responsible people and failure consequences.
- [Validation, evidence and delivery](how-to/validation.md): What each check proves, how to run it with the mozaik CLI or in the web Studio, and how to report it.
- [Admin MCP authoring and diagnostic cycle](how-to/admin-cycle.md): Review, activate, test and diagnose a configuration through the tenant's admin MCP server, after mozaik push.
- [Engineering patterns: guarantees and authored responsibilities](how-to/engineering-patterns.md): What the platform guarantees (idempotency, concurrency, retries, permissions) and what remains the author's responsibility.
- [Converting a web artifact into an app](how-to/converting-artifacts.md): A Claude artifact, an exported HTML page or a prototype often becomes a Mozaik app.
- [Seeding and importing documents](how-to/document-imports.md): Create documents with their type, metadata, text, relations, access and source history: seed a demo tenant with mozaik seed, or migrate from another system with mozaik documents import.
- [Writing and reviewing agent prompts](how-to/agent-prompts.md): Use this guide when creating, changing or reviewing a tenant agent's prompt.
- [Authoring structured human questions](how-to/human-questions.md): Read this guide before creating an agent graph that asks a person for clarification.
- [Configurable action approvals](how-to/approvals.md): An approval belongs to a business action, not to an agent or to the case as a whole.
- [Forms, catalogs, schedules, and administration](how-to/business-capabilities.md): Reusable forms, catalogs of entity records, catalog knowledge for agents, scheduled starts and the administrative MCP tools.
- [Evaluate authoring quality](how-to/authoring-evaluations.md): Review scenarios that test whether an agent designs, discovers and reports correctly, and how to grade them.
