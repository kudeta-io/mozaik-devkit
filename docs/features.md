---
title: "Features"
description: "What a configuration can build, by business outcome, and which concepts, actions and tools each feature combines."
---

What a tenant configuration can build, by business outcome. Each feature names the concepts
it combines, the platform actions (run by a BPMN service task or a schedule) and agent tools
(granted with an agent's `enabledTools`) it relies on, and where to start. Read the concept
pages before writing definitions.

The kit's `catalogs/` folder lists every action (`workflow-actions.json`), agent tool
(`agent-tools.json`) and ingestion pipeline (`ingestion-presets.json`) of the platform
release it ships with, with the input and output schemas of the most used actions. Your
tenant's platform version is authoritative: the admin MCP tool `list_workflow_actions`
lists its actions and their schemas.

## Solution patterns

A business request rarely names concepts. Most requests are one of these patterns, or a
combination of two or three. Recognise the pattern, settle its open questions with the
user, then build its features one at a time (see
[From a business request to a design](how-to/business-request-to-design.md)).

### Reporting on data from your other systems

*Load the exports of our ERP, CRM or ticketing tool and show revenue, margin and workload by client, team and month.*

- **Combines:** [Reporting over large tabular data](#reporting-over-large-tabular-data), [Custom web apps](#custom-web-apps), [Workspaces per business area](#workspaces-per-business-area), [Who may see and do what](#who-may-see-and-do-what), [Call and receive external APIs](#call-and-receive-external-apis), [Recurring work and deadlines](#recurring-work-and-deadlines), [AI assistants with tools and knowledge](#ai-assistants-with-tools-and-knowledge)
- **Decide first:** Which systems and tables does the data come from, and how big are they? Is a file export enough to start, or must it refresh by itself (a feed from a database or an API, and how often)? Which figures and breakdowns does each audience need, and who may see which dataset?
- **Watch out:** Built-in dashboards count records in saved views or show a figure, trend or breakdown from a dataset's named query; apps draw what dashboards do not. Start with a file import (mozaik dataset import, or the workspace's Import CSV screen for a team granted import), then add a feed once the tables are right. Access applies to a whole dataset, never to rows: split datasets by audience. An agent granted the dataset tools can answer questions about the data.

### Watching the work

*Show managers how many requests are open, overdue or waiting, per team and per person, and let them open the list behind each number.*

- **Combines:** [Operational dashboards](#operational-dashboards), [Saved views](#saved-views), [Workspaces per business area](#workspaces-per-business-area), [Case management](#case-management), [Recurring work and deadlines](#recurring-work-and-deadlines)
- **Decide first:** Which work items count (tasks, cases, documents) and which states matter? Who watches which numbers, and over which period?
- **Start from:** [dashboard-package](../examples/dashboard-package/package-manifest.json)
- **Watch out:** Dashboard aggregates are shared with everyone who can open the dashboard, whatever their access to the records.

### Incoming documents become work

*Invoices, letters and contracts arrive by email or are scanned; recognise them, extract what matters and send them to the right person.*

- **Combines:** [Import from mailboxes and cloud storage](#import-from-mailboxes-and-cloud-storage), [Every document searchable, without AI](#every-document-searchable-without-ai), [Classify documents and extract their metadata](#classify-documents-and-extract-their-metadata), [Document types with their metadata](#document-types-with-their-metadata), [Route documents to the right people with rules](#route-documents-to-the-right-people-with-rules), [Approvals and questions to people](#approvals-and-questions-to-people), [Dossiers](#dossiers)
- **Decide first:** Which document types arrive, through which channels, and how many a day? Which fields must be extracted, and what happens when the AI is unsure? Who handles each type, and which rules decide it?
- **Start from:** [gmail-intake-package](../examples/gmail-intake-package/package-manifest.json)
- **Watch out:** AI recognition needs the tenant's own provider key. Rules belong in decision tables, not in prompts.

### Following a matter from start to end

*Track every client onboarding, complaint or claim as a case with its documents, deadlines, people and steps until it is closed.*

- **Combines:** [Case management](#case-management), [Dossiers](#dossiers), [Structured input forms](#structured-input-forms), [Approvals and questions to people](#approvals-and-questions-to-people), [Recurring work and deadlines](#recurring-work-and-deadlines), [Notifications](#notifications), [The organization the configuration expects](#the-organization-the-configuration-expects)
- **Decide first:** What starts a case and what closes it? Which stages, roles and deadlines does it have? Which documents and data belong to it?
- **Start from:** [purchase-request-package](../examples/purchase-request-package/package-manifest.json)
- **Watch out:** Use a case only when people manage the matter over time; a single approval is a process, not a case.

### Requests and approvals

*Staff request purchases, access or leave through a form; the right managers approve; then something happens.*

- **Combines:** [Services people can start](#services-people-can-start), [Structured input forms](#structured-input-forms), [Durable processes with people and services](#durable-processes-with-people-and-services), [Business rules as decision tables](#business-rules-as-decision-tables), [Approvals and questions to people](#approvals-and-questions-to-people), [Notifications](#notifications), [Call and receive external APIs](#call-and-receive-external-apis)
- **Decide first:** Who may request what, with which information? Who approves, under which thresholds, and in which order? What must happen after approval, and in which system?
- **Start from:** [purchase-request-package](../examples/purchase-request-package/package-manifest.json), [review-package](../examples/review-package/package-manifest.json)
- **Watch out:** Approval chains and thresholds belong in decision tables so the business can change them.

### Producing documents

*Draft offers, contracts and letters from our templates and the client's data, have a senior review them, and send them.*

- **Combines:** [Draft, review and render documents](#draft-review-and-render-documents), [Documents filled from metadata](#documents-filled-from-metadata), [Specialist agents working together](#specialist-agents-working-together), [Approvals and questions to people](#approvals-and-questions-to-people), [Send letters by post](#send-letters-by-post), [Business records and their relationships](#business-records-and-their-relationships)
- **Decide first:** Which documents, from which templates and data? Who drafts (a person or an agent), who reviews, and who approves? How do they leave: download, email or post?
- **Start from:** [structured-drafting-package](../examples/structured-drafting-package/package-manifest.json)
- **Watch out:** A rendered PDF is not an approval. Electronic signature is not built in.

### Answers from your documents

*Let employees or clients ask questions about our policies, contracts or product documentation and get answers from our own documents.*

- **Combines:** [Answers grounded in your documents](#answers-grounded-in-your-documents), [AI assistants with tools and knowledge](#ai-assistants-with-tools-and-knowledge), [Question-answering chatbots](#question-answering-chatbots), [Approvals and questions to people](#approvals-and-questions-to-people), [Who may see and do what](#who-may-see-and-do-what)
- **Decide first:** Which documents are the source of truth, and who may see them? What happens when the answer is not in the documents?
- **Watch out:** Retrieval covers documents the tenant holds; keep the scope to what each audience may read.

### Keeping business records

*Keep our clients, suppliers, properties or contracts with their relationships, documents and history in one place.*

- **Combines:** [Business records and their relationships](#business-records-and-their-relationships), [Reference data to choose from and look up](#reference-data-to-choose-from-and-look-up), [Dossiers](#dossiers), [Saved views](#saved-views), [Recurring work and deadlines](#recurring-work-and-deadlines)
- **Decide first:** Which record types, fields and relationships? Where does the data come from today, and who maintains it? Which reminders or checks depend on it (renewals, expiries)?
- **Watch out:** Records are for things people open and edit; large tabular exports belong in datasets.

### Connecting other systems

*When something changes in our CRM, ERP or messenger, react here, and push the results back.*

- **Combines:** [Call and receive external APIs](#call-and-receive-external-apis), [Tools from external MCP servers](#tools-from-external-mcp-servers), [Durable processes with people and services](#durable-processes-with-people-and-services), [Recurring work and deadlines](#recurring-work-and-deadlines), [Credentials kept out of the configuration](#credentials-kept-out-of-the-configuration)
- **Decide first:** Which system starts the exchange, and which direction does data flow? Which API or database, with which credentials and allowed hosts? What happens when the other system is down?
- **Watch out:** Only the connection kinds and actions in the catalogs exist; an operator must allow each external host.

### Agents that analyse and recommend

*Have AI specialists go through a file, a data room or a set of figures, each from their angle, and write a recommendation for a person to decide.*

- **Combines:** [Specialist agents working together](#specialist-agents-working-together), [AI assistants with tools and knowledge](#ai-assistants-with-tools-and-knowledge), [Answers grounded in your documents](#answers-grounded-in-your-documents), [Reusable procedures for agents](#reusable-procedures-for-agents), [Draft, review and render documents](#draft-review-and-render-documents), [Approvals and questions to people](#approvals-and-questions-to-people)
- **Decide first:** Which specialists, reading which sources, producing which result? Which decision stays with a person, and on what evidence?
- **Start from:** [structured-drafting-package](../examples/structured-drafting-package/package-manifest.json)
- **Watch out:** An agent's review never replaces a person's approval. Every model call uses the tenant's own key.

### A workspace for a team

*Give each department its own space with its documents, work, reports, tools and the services it offers.*

- **Combines:** [Workspaces per business area](#workspaces-per-business-area), [Saved views](#saved-views), [Services people can start](#services-people-can-start), [Operational dashboards](#operational-dashboards), [Custom web apps](#custom-web-apps), [Who may see and do what](#who-may-see-and-do-what), [Multilingual labels](#multilingual-labels)
- **Decide first:** Which teams, and what does each need on its first screen? Which services does each team offer to others?

## Features by business area

- [Document intake and processing](#document-intake-and-processing)
- [Organize and find documents](#organize-and-find-documents)
- [Business data](#business-data)
- [Cases, tasks and processes](#cases-tasks-and-processes)
- [Documents out](#documents-out)
- [AI and knowledge](#ai-and-knowledge)
- [Workspaces and reporting](#workspaces-and-reporting)
- [Integrations and notifications](#integrations-and-notifications)
- [Organization and access](#organization-and-access)

## Document intake and processing

### Every document searchable, without AI

Uploads and imported files are split into documents, their text extracted (with OCR for scans), language and tables detected, and indexed for full-text search. This is what a tenant does with an empty configuration.

- **Concepts:** [Intake profiles](concepts/intake-profiles.md)
- **Ingestion pipelines:** `default`
- **Start from:** [Getting started](getting-started.md)

### Classify documents and extract their metadata

Arriving documents get a document type and their fields filled in by AI, with a review task when the result is uncertain.

- **Concepts:** [Intake profiles](concepts/intake-profiles.md), [Document types](concepts/document-types.md), [Terms](concepts/terms.md), [Taxonomy](concepts/taxonomy.md), [AI configuration](concepts/ai-configuration.md), [Secrets](concepts/secrets.md)
- **Ingestion pipelines:** `fast`, `deep`
- **Platform actions:** `platform.document.detectType`, `platform.ai.classifyDocument`, `platform.ai.extractMetadata`
- **Limits:** Needs the tenant's own AI provider key; without one, AI steps are skipped.

### Route documents to the right people with rules

After a document is understood, decision tables choose the follow-up task and queue, and send recognition problems to an operator.

- **Concepts:** [Intake profiles](concepts/intake-profiles.md), [Decisions](concepts/decisions.md), [Task definitions](concepts/task-definitions.md)
- **Ingestion pipelines:** `fast`, `deep`
- **Platform actions:** `platform.decision.evaluate`, `platform.document.routeTask`
- **Start from:** [invoice-routing-package](../examples/invoice-routing-package/package-manifest.json)
- **Limits:** Decision-based routing needs ingestion pipeline version 1.1.0, selected explicitly. It creates one task per document; a follow-up task after that task's outcome (approve, then book) needs a custom intake process. The queues the routing names are created by a tenant administrator, not by the package.

### Import from mailboxes and cloud storage

Attachments from Gmail and Microsoft 365 mailboxes, and files from Dropbox, Google Drive, SharePoint, OneDrive, S3 or a custom document system, arrive as documents with metadata set from where they came from.

- **Concepts:** [Sources](concepts/sources.md), [Secrets](concepts/secrets.md), [Intake profiles](concepts/intake-profiles.md), [Document types](concepts/document-types.md), [Terms](concepts/terms.md)
- **Start from:** [gmail-intake-package](../examples/gmail-intake-package/package-manifest.json)
- **Limits:** No IMAP or SFTP. Connection credentials and mailbox authorization are set on the tenant after activation, never in the configuration.

### Further processing for a known document type

Once a document's type is known, run the steps that type needs: data extraction, financial rows, entity extraction, a secondary workflow.

- **Concepts:** [Processing profiles](concepts/processing-profiles.md), [Document types](concepts/document-types.md), [Document features](concepts/document-features.md), [BPMN definitions](concepts/bpmn-definitions.md)
- **Platform actions:** `platform.document.extractData`, `platform.document.extractFinancialRows`, `platform.file.resolveSecondaryWorkflow`, `platform.file.updateMetadata`

### Retention periods and legal holds

Documents that cannot be deleted before the period set by law or contract has ended, starting from a date, a closed dossier or a recorded event, a legal hold that freezes any document, and an approved destruction that leaves a proof.

- **Concepts:** [Retention](concepts/retention.md), [Document types](concepts/document-types.md), [Authorization](concepts/authorization.md)
- **Limits:** Nothing is destroyed automatically: a member approves each destruction. It does not reach copies outside Mozaik, documents and conversations that quote the document, or backups.

## Organize and find documents

### Document types with their metadata

Business documents (an invoice, a contract, a letter) with named, typed fields people fill in or AI extracts, filed under the tenant's own classification.

- **Concepts:** [Document types](concepts/document-types.md), [Terms](concepts/terms.md), [Lists](concepts/lists.md), [Taxonomy](concepts/taxonomy.md), [Document features](concepts/document-features.md)
- **Start from:** [Getting started](getting-started.md)

### Dossiers

Collections of documents with a business identity, such as a client file or a property file, that people browse and agents fill.

- **Concepts:** [Dossier types](concepts/dossier-types.md), [Document types](concepts/document-types.md)
- **Agent tools:** `dossiers.create`, `dossiers.create_with_files`, `dossiers.files.add`

### Saved views

Saved queries over documents, dossiers, cases, tasks, processes or entities, with their filters, columns and grouping, placed in the menus of a space, including dates relative to today (older than three days, due in the next 90 days).

- **Concepts:** [Views](concepts/views.md), [Spaces](concepts/spaces.md), [Terms](concepts/terms.md)
- **Agent tools:** `views.create`
- **Start from:** [dashboard-package](../examples/dashboard-package/package-manifest.json)

## Business data

### Business records and their relationships

Structured records (suppliers, people, properties, products) with revisions, connected by typed relationships, optionally extracted from documents and reviewed.

- **Concepts:** [Entity types](concepts/entity-types.md), [Relationship types](concepts/relationship-types.md), [Entity seeds](concepts/entity-seeds.md)
- **Platform actions:** `platform.entity-graph.extract`, `platform.entity-graph.review`
- **Agent tools:** `entities.facts.extract`

### Reference data to choose from and look up

Catalogs of records that forms offer for selection and agents search, and lists of labeled values for fields and forms.

- **Concepts:** [Catalogs](concepts/catalogs.md), [Entity types](concepts/entity-types.md), [Lists](concepts/lists.md)
- **Platform actions:** `platform.catalog.createRecord`, `platform.case.resolveCatalogContext`
- **Agent tools:** `catalog.records.search`, `catalog.records.search_batch`, `catalog.records.read`
- **Start from:** [Forms, catalogs, schedules, and administration](how-to/business-capabilities.md)
- **Limits:** Catalog search matches exact values only (no date ranges), and catalog members are not in ENTITY views.

### Reporting over large tabular data

Typed tables (for example the facts and dimensions exported from another system) loaded by file, by scheduled feed or by an agent, and queried with SQL for dashboards and apps.

- **Concepts:** [Datasets](concepts/datasets.md), [Integrations](concepts/integrations.md), [Schedules](concepts/schedules.md), [Secrets](concepts/secrets.md), [Apps](concepts/apps.md)
- **Platform actions:** `platform.dataset.runFeed`
- **Agent tools:** `datasets.query`, `datasets.search`, `datasets.tables.list`, `datasets.tables.describe`, `datasets.imports.begin`
- **Start from:** [dashboard-package](../examples/dashboard-package/package-manifest.json)
- **Limits:** The mozaik CLI imports files and runs queries: mozaik dataset import, mozaik dataset sql. A dataset grant with the import action lets a team load files without being administrator. Feeds pull from a database or an HTTP API; there is no file-drop or object-storage feed.

### Small shared state

Controlled stores for small auxiliary values that processes and apps read and update, with expiry and optimistic updates.

- **Concepts:** [Key-value stores](concepts/key-value-stores.md)

## Cases, tasks and processes

### Case management

Long-lived business matters with their dossier, inputs, participants, tasks, milestones and service levels, started by people, agents or processes, empty or from the documents of a dossier or of the Collection panel.

- **Concepts:** [Case types](concepts/case-types.md), [Task definitions](concepts/task-definitions.md), [Forms](concepts/forms.md), [Dossier types](concepts/dossier-types.md), [Business roles](concepts/business-roles.md)
- **Platform actions:** `platform.case.documents`, `platform.case.start`, `platform.case.startForEach`, `platform.case.updateData`
- **Agent tools:** `cases.start`, `cases.workflow.read`, `cases.workflow.execute`
- **Start from:** [purchase-request-package](../examples/purchase-request-package/package-manifest.json)
- **Limits:** Case dates can be computed from entered dates (a reminder 30 days before an expiry) with date bindings. The admin tools cancel a test case with `cancel_case`; it stays on the tenant, cancelled.

### Durable processes with people and services

BPMN processes that assign tasks to people, call platform actions and external services, wait for events and recover from failures.

- **Concepts:** [BPMN definitions](concepts/bpmn-definitions.md), [Task definitions](concepts/task-definitions.md), [Forms](concepts/forms.md), [Decisions](concepts/decisions.md)
- **Platform actions:** `platform.task.create`, `platform.task.assign`, `platform.task.complete`, `platform.workflow.startProcess`, `workflow.message.correlate`
- **Start from:** [purchase-request-package](../examples/purchase-request-package/package-manifest.json), [review-package](../examples/review-package/package-manifest.json)
- **Limits:** Timers are literal ISO values; a deadline computed from an entered date belongs to a case. No loops over a list (multi-instance); a schedule can start one case per matching record instead.

### Approvals and questions to people

A process or an agent asks a person structured questions or for an approval, waits for the answer and continues with it.

- **Concepts:** [Task definitions](concepts/task-definitions.md), [BPMN definitions](concepts/bpmn-definitions.md), [Agent graphs](concepts/agent-graphs.md), [Forms](concepts/forms.md)
- **Platform actions:** `platform.questions.ask`
- **Agent tools:** `tasks.questions.create`, `tasks.human_input.request`
- **Start from:** [human-questions.bpmn](../examples/human-questions.bpmn), [Configurable action approvals](how-to/approvals.md), [Authoring structured human questions](how-to/human-questions.md)
- **Limits:** An agent's review never counts as a person's approval. Configurable action approvals guard document actions (approval, dispatch, client acceptance); an approval step in document routing is a task whose outcomes decide.

### Structured input forms

Reusable forms for starting work and completing tasks, validated against their schema, with fields bound to catalogs and lists.

- **Concepts:** [Forms](concepts/forms.md), [Task definitions](concepts/task-definitions.md), [Services](concepts/services.md), [Catalogs](concepts/catalogs.md), [Lists](concepts/lists.md)
- **Start from:** [Forms, catalogs, schedules, and administration](how-to/business-capabilities.md)

### Business rules as decision tables

Thresholds, routing and eligibility kept in versioned DMN decision tables that processes and intake evaluate.

- **Concepts:** [Decisions](concepts/decisions.md), [BPMN definitions](concepts/bpmn-definitions.md), [Intake profiles](concepts/intake-profiles.md)
- **Platform actions:** `platform.decision.evaluate`

### Recurring work and deadlines

Work that runs on a timetable (daily, cron or interval), including one case per matching record and a digest of open work to a team, task deadlines counted in working time, and service-level checks over open cases.

- **Concepts:** [Schedules](concepts/schedules.md), [Business calendars](concepts/business-calendars.md), [Task definitions](concepts/task-definitions.md), [Case types](concepts/case-types.md)
- **Platform actions:** `platform.case.checkServiceLevels`
- **Start from:** [scheduled-maintenance-package](../examples/scheduled-maintenance-package/package-manifest.json)
- **Limits:** Business calendars apply to task deadlines only; case service levels count elapsed time. Working time counts forward only (a task's sla from creation or assignment); a due date computed backwards from a date, or taken from a process variable, is not possible.

### Services people can start

A catalogue of outcomes people start from their workspace (prepare a letter, submit a request), each starting a case or a process with its form.

- **Concepts:** [Services](concepts/services.md), [Spaces](concepts/spaces.md), [Forms](concepts/forms.md), [Case types](concepts/case-types.md), [BPMN definitions](concepts/bpmn-definitions.md)

## Documents out

### Draft, review and render documents

Letters, offers and reports drafted from structured data (by people or agents), reviewed field by field, and rendered to PDF from a template.

- **Concepts:** [Document generations](concepts/document-generations.md), [Document templates](concepts/document-templates.md), [Agent graphs](concepts/agent-graphs.md), [Forms](concepts/forms.md)
- **Platform actions:** `platform.documentGeneration.prepare`, `platform.documentGeneration.review`, `platform.documentGeneration.render`, `platform.documentGeneration.createForCase`
- **Limits:** A rendered PDF is not a business approval; approval stays a separate human step.

### Documents filled from metadata

A reusable layout bound to a data schema, producing a document from metadata without an interactive drafting journey.

- **Concepts:** [Document templates](concepts/document-templates.md)

### Send letters by post

Approved letters delivered through a supported postal and digital delivery service.

- **Concepts:** [ePost](concepts/epost.md), [Secrets](concepts/secrets.md), [Document generations](concepts/document-generations.md)

## AI and knowledge

### AI assistants with tools and knowledge

Focused AI roles that read documents and records, search knowledge, and act through the tools they are granted, in a chat, on a task or inside a process.

- **Concepts:** [Agents](concepts/agents.md), [AI configuration](concepts/ai-configuration.md), [Secrets](concepts/secrets.md), [Knowledge bases](concepts/knowledge-bases.md), [Tool policy](concepts/tool-policy.md), [Shared skills](concepts/shared-skills.md)
- **Platform actions:** `platform.agent.run`, `platform.agent.runForTask`
- **Agent tools:** `documents.read`, `documents.search`, `knowledge.context.retrieve`, `catalog.records.search`
- **Start from:** [Writing and reviewing agent prompts](how-to/agent-prompts.md)
- **Limits:** Every model call uses the tenant's own provider key.

### Specialist agents working together

Several agents and tools connected with typed intermediate results: research in parallel, specialist review, joins, and questions to a person.

- **Concepts:** [Agent graphs](concepts/agent-graphs.md), [Agents](concepts/agents.md)
- **Platform actions:** `platform.agent.runGraph`
- **Start from:** [structured-drafting-package](../examples/structured-drafting-package/package-manifest.json)

### Answers grounded in your documents

Retrieval scopes over chosen document types and classifications, so agents and chatbots answer from the tenant's documents.

- **Concepts:** [Knowledge bases](concepts/knowledge-bases.md), [Agents](concepts/agents.md), [Document types](concepts/document-types.md), [Taxonomy](concepts/taxonomy.md)
- **Platform actions:** `platform.rag.indexFile`, `platform.rag.retrieve`
- **Agent tools:** `knowledge.context.retrieve`, `knowledge.search.hybrid`, `knowledge.retrieval.explain`

### Question-answering chatbots

A named chat experience with its own instructions that answers from selected documents, files or direct sources.

- **Concepts:** [Chatbots](concepts/chatbots.md), [Knowledge bases](concepts/knowledge-bases.md)
- **Platform actions:** `platform.chatbot.ask`, `platform.chatbot.retrieve`

### Reusable procedures for agents

Portable procedures following the Agent Skills standard that several agents load when a task needs them.

- **Concepts:** [Shared skills](concepts/shared-skills.md), [Agents](concepts/agents.md)
- **Agent tools:** `skills.load`, `skills.resources.read`

## Workspaces and reporting

### Workspaces per business area

A coherent area for the documents, cases, tasks, agents, views and services of one business area, with its own navigation; the space and each menu item can be shown only to chosen people, units or roles.

- **Concepts:** [Spaces](concepts/spaces.md), [Views](concepts/views.md), [Services](concepts/services.md), [Dashboards](concepts/dashboards.md)

### Operational dashboards

Numbers, trends, breakdowns and record lists computed over saved views or over a dataset's named queries, in a space.

- **Concepts:** [Dashboards](concepts/dashboards.md), [Views](concepts/views.md), [Spaces](concepts/spaces.md)
- **Start from:** [dashboard-package](../examples/dashboard-package/package-manifest.json)
- **Limits:** Metrics over views count records (no sum or average of a field; use a dataset query for amounts). WINDOW metrics look back from now; a forward-looking count is a CURRENT metric over a view with a relative date range.

### Custom web apps

Small web pages shipped in the configuration and opened in the workspace, for visualizations the dashboards do not draw; a Claude artifact can become one.

- **Concepts:** [Apps](concepts/apps.md), [Datasets](concepts/datasets.md), [Key-value stores](concepts/key-value-stores.md)
- **Start from:** [dashboard-package](../examples/dashboard-package/package-manifest.json), [Converting a web artifact into an app](how-to/converting-artifacts.md)
- **Limits:** Apps run sandboxed: no network calls, inline scripts or local storage; data comes through the Mozaik app SDK.

### Multilingual labels

Locale-specific text for the labels and messages the configuration defines.

- **Concepts:** [Translations](concepts/translations.md)

## Integrations and notifications

### Call and receive external APIs

Outbound calls to external systems from processes, and inbound APIs that external systems call, with declared schemas and connections.

- **Concepts:** [Integrations](concepts/integrations.md), [Secrets](concepts/secrets.md), [BPMN definitions](concepts/bpmn-definitions.md)
- **Platform actions:** `platform.integration.outbound`
- **Limits:** Outbound calls use GET, POST, PUT, PATCH or DELETE with a JSON body; a whole placeholder keeps its JSON type; a call that fails for good sends the binding's failure message, or none without one (add a timer). Calls are bounded by the connection's timeoutMs and the API's maxBodyBytes.

### Tools from external MCP servers

Agents use the tools of an external MCP server, authenticated with a declared secret.

- **Concepts:** [Integrations](concepts/integrations.md), [Agents](concepts/agents.md), [Secrets](concepts/secrets.md)

### Notifications

In-app notifications to the people related to a task when it is created or assigned, to a person or a whole group from a process, and a scheduled digest of open work; e-mail through the tenant's own SMTP server (configured in the notification policy's settings.json, email.smtp, with its password in a secret) and chat messages through an integration.

- **Concepts:** [Notification policy](concepts/notification-policy.md), [Task definitions](concepts/task-definitions.md), [Schedules](concepts/schedules.md)
- **Platform actions:** `platform.notification.send`, `platform.notification.digest`
- **Limits:** No SMS provider yet. A group notification reaches at most 200 active members. A digest lists the items of a TASK, ENTITY or document view or search; CASE views and dataset rows cannot be digested yet.

## Organization and access

### The organization the configuration expects

Departments, teams, groups and people that tasks, queues and permissions refer to, created on the tenant with mozaik seed when they are missing.

- **Concepts:** [Organization seeds](concepts/organization-seeds.md), [Business roles](concepts/business-roles.md)
- **Limits:** Seeds only create what the tenant lacks and never grant administrator roles.

### Who may see and do what

Access levels and policies for the configuration's resources, access lists that show a space, a menu item or an app only to chosen people, units or roles, and which agent tools are available and which need approval.

- **Concepts:** [Authorization](concepts/authorization.md), [Tool policy](concepts/tool-policy.md)
- **Limits:** There is no grant for writing entities or catalog records; editors are tenant administrators.

### Credentials kept out of the configuration

API keys and passwords declared by name in the configuration and set by an administrator on the tenant (mozaik secret set).

- **Concepts:** [Secrets](concepts/secrets.md)

## Concepts and the features that use them

| Concept | Features |
| --- | --- |
| [Agent graphs](concepts/agent-graphs.md) | [Approvals and questions to people](#approvals-and-questions-to-people), [Draft, review and render documents](#draft-review-and-render-documents), [Specialist agents working together](#specialist-agents-working-together) |
| [Agents](concepts/agents.md) | [AI assistants with tools and knowledge](#ai-assistants-with-tools-and-knowledge), [Specialist agents working together](#specialist-agents-working-together), [Answers grounded in your documents](#answers-grounded-in-your-documents), [Reusable procedures for agents](#reusable-procedures-for-agents), [Tools from external MCP servers](#tools-from-external-mcp-servers) |
| [AI configuration](concepts/ai-configuration.md) | [Classify documents and extract their metadata](#classify-documents-and-extract-their-metadata), [AI assistants with tools and knowledge](#ai-assistants-with-tools-and-knowledge) |
| [Apps](concepts/apps.md) | [Reporting over large tabular data](#reporting-over-large-tabular-data), [Custom web apps](#custom-web-apps) |
| [Authorization](concepts/authorization.md) | [Retention periods and legal holds](#retention-periods-and-legal-holds), [Who may see and do what](#who-may-see-and-do-what) |
| [BPMN definitions](concepts/bpmn-definitions.md) | [Further processing for a known document type](#further-processing-for-a-known-document-type), [Durable processes with people and services](#durable-processes-with-people-and-services), [Approvals and questions to people](#approvals-and-questions-to-people), [Business rules as decision tables](#business-rules-as-decision-tables), [Services people can start](#services-people-can-start), [Call and receive external APIs](#call-and-receive-external-apis) |
| [Business calendars](concepts/business-calendars.md) | [Recurring work and deadlines](#recurring-work-and-deadlines) |
| [Business roles](concepts/business-roles.md) | [Case management](#case-management), [The organization the configuration expects](#the-organization-the-configuration-expects) |
| [Case types](concepts/case-types.md) | [Case management](#case-management), [Recurring work and deadlines](#recurring-work-and-deadlines), [Services people can start](#services-people-can-start) |
| [Catalogs](concepts/catalogs.md) | [Reference data to choose from and look up](#reference-data-to-choose-from-and-look-up), [Structured input forms](#structured-input-forms) |
| [Chatbots](concepts/chatbots.md) | [Question-answering chatbots](#question-answering-chatbots) |
| [Dashboards](concepts/dashboards.md) | [Workspaces per business area](#workspaces-per-business-area), [Operational dashboards](#operational-dashboards) |
| [Datasets](concepts/datasets.md) | [Reporting over large tabular data](#reporting-over-large-tabular-data), [Custom web apps](#custom-web-apps) |
| [Decisions](concepts/decisions.md) | [Route documents to the right people with rules](#route-documents-to-the-right-people-with-rules), [Durable processes with people and services](#durable-processes-with-people-and-services), [Business rules as decision tables](#business-rules-as-decision-tables) |
| [Document features](concepts/document-features.md) | [Further processing for a known document type](#further-processing-for-a-known-document-type), [Document types with their metadata](#document-types-with-their-metadata) |
| [Document generations](concepts/document-generations.md) | [Draft, review and render documents](#draft-review-and-render-documents), [Send letters by post](#send-letters-by-post) |
| [Document templates](concepts/document-templates.md) | [Draft, review and render documents](#draft-review-and-render-documents), [Documents filled from metadata](#documents-filled-from-metadata) |
| [Document types](concepts/document-types.md) | [Classify documents and extract their metadata](#classify-documents-and-extract-their-metadata), [Import from mailboxes and cloud storage](#import-from-mailboxes-and-cloud-storage), [Further processing for a known document type](#further-processing-for-a-known-document-type), [Retention periods and legal holds](#retention-periods-and-legal-holds), [Document types with their metadata](#document-types-with-their-metadata), [Dossiers](#dossiers), [Answers grounded in your documents](#answers-grounded-in-your-documents) |
| [Dossier types](concepts/dossier-types.md) | [Dossiers](#dossiers), [Case management](#case-management) |
| [Entity seeds](concepts/entity-seeds.md) | [Business records and their relationships](#business-records-and-their-relationships) |
| [Entity types](concepts/entity-types.md) | [Business records and their relationships](#business-records-and-their-relationships), [Reference data to choose from and look up](#reference-data-to-choose-from-and-look-up) |
| [ePost](concepts/epost.md) | [Send letters by post](#send-letters-by-post) |
| [Forms](concepts/forms.md) | [Case management](#case-management), [Durable processes with people and services](#durable-processes-with-people-and-services), [Approvals and questions to people](#approvals-and-questions-to-people), [Structured input forms](#structured-input-forms), [Services people can start](#services-people-can-start), [Draft, review and render documents](#draft-review-and-render-documents) |
| [Intake profiles](concepts/intake-profiles.md) | [Every document searchable, without AI](#every-document-searchable-without-ai), [Classify documents and extract their metadata](#classify-documents-and-extract-their-metadata), [Route documents to the right people with rules](#route-documents-to-the-right-people-with-rules), [Import from mailboxes and cloud storage](#import-from-mailboxes-and-cloud-storage), [Business rules as decision tables](#business-rules-as-decision-tables) |
| [Integrations](concepts/integrations.md) | [Reporting over large tabular data](#reporting-over-large-tabular-data), [Call and receive external APIs](#call-and-receive-external-apis), [Tools from external MCP servers](#tools-from-external-mcp-servers) |
| [Key-value stores](concepts/key-value-stores.md) | [Small shared state](#small-shared-state), [Custom web apps](#custom-web-apps) |
| [Knowledge bases](concepts/knowledge-bases.md) | [AI assistants with tools and knowledge](#ai-assistants-with-tools-and-knowledge), [Answers grounded in your documents](#answers-grounded-in-your-documents), [Question-answering chatbots](#question-answering-chatbots) |
| [Lists](concepts/lists.md) | [Document types with their metadata](#document-types-with-their-metadata), [Reference data to choose from and look up](#reference-data-to-choose-from-and-look-up), [Structured input forms](#structured-input-forms) |
| [Notification policy](concepts/notification-policy.md) | [Notifications](#notifications) |
| [Organization seeds](concepts/organization-seeds.md) | [The organization the configuration expects](#the-organization-the-configuration-expects) |
| [Processing profiles](concepts/processing-profiles.md) | [Further processing for a known document type](#further-processing-for-a-known-document-type) |
| [Relationship types](concepts/relationship-types.md) | [Business records and their relationships](#business-records-and-their-relationships) |
| [Retention](concepts/retention.md) | [Retention periods and legal holds](#retention-periods-and-legal-holds) |
| [Schedules](concepts/schedules.md) | [Reporting over large tabular data](#reporting-over-large-tabular-data), [Recurring work and deadlines](#recurring-work-and-deadlines), [Notifications](#notifications) |
| [Secrets](concepts/secrets.md) | [Classify documents and extract their metadata](#classify-documents-and-extract-their-metadata), [Import from mailboxes and cloud storage](#import-from-mailboxes-and-cloud-storage), [Reporting over large tabular data](#reporting-over-large-tabular-data), [Send letters by post](#send-letters-by-post), [AI assistants with tools and knowledge](#ai-assistants-with-tools-and-knowledge), [Call and receive external APIs](#call-and-receive-external-apis), [Tools from external MCP servers](#tools-from-external-mcp-servers), [Credentials kept out of the configuration](#credentials-kept-out-of-the-configuration) |
| [Services](concepts/services.md) | [Structured input forms](#structured-input-forms), [Services people can start](#services-people-can-start), [Workspaces per business area](#workspaces-per-business-area) |
| [Shared skills](concepts/shared-skills.md) | [AI assistants with tools and knowledge](#ai-assistants-with-tools-and-knowledge), [Reusable procedures for agents](#reusable-procedures-for-agents) |
| [Sources](concepts/sources.md) | [Import from mailboxes and cloud storage](#import-from-mailboxes-and-cloud-storage) |
| [Spaces](concepts/spaces.md) | [Saved views](#saved-views), [Services people can start](#services-people-can-start), [Workspaces per business area](#workspaces-per-business-area), [Operational dashboards](#operational-dashboards) |
| [Task definitions](concepts/task-definitions.md) | [Route documents to the right people with rules](#route-documents-to-the-right-people-with-rules), [Case management](#case-management), [Durable processes with people and services](#durable-processes-with-people-and-services), [Approvals and questions to people](#approvals-and-questions-to-people), [Structured input forms](#structured-input-forms), [Recurring work and deadlines](#recurring-work-and-deadlines), [Notifications](#notifications) |
| [Taxonomy](concepts/taxonomy.md) | [Classify documents and extract their metadata](#classify-documents-and-extract-their-metadata), [Document types with their metadata](#document-types-with-their-metadata), [Answers grounded in your documents](#answers-grounded-in-your-documents) |
| [Terms](concepts/terms.md) | [Classify documents and extract their metadata](#classify-documents-and-extract-their-metadata), [Import from mailboxes and cloud storage](#import-from-mailboxes-and-cloud-storage), [Document types with their metadata](#document-types-with-their-metadata), [Saved views](#saved-views) |
| [Tool policy](concepts/tool-policy.md) | [AI assistants with tools and knowledge](#ai-assistants-with-tools-and-knowledge), [Who may see and do what](#who-may-see-and-do-what) |
| [Translations](concepts/translations.md) | [Multilingual labels](#multilingual-labels) |
| [Views](concepts/views.md) | [Saved views](#saved-views), [Workspaces per business area](#workspaces-per-business-area), [Operational dashboards](#operational-dashboards) |
