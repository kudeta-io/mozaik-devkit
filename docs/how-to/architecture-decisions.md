---
title: "Choose the smallest correct Mozaik design"
description: "Start with the business outcome, inputs, outputs, responsible people and failure consequences."
---

Start with the business outcome, inputs, outputs, responsible people and failure
consequences. For a conceptual question, explain the alternatives without scanning
every package file. Before proposing concrete keys, bindings or changes, inspect
the selected manifests, relevant definitions and deployed contracts.

## Vocabulary and decisions

| Concept | Responsibility | Choose it when | Do not use it for |
| --- | --- | --- | --- |
| Module | Namespaced business capability; versioned when installed on its own | Related definitions should be reused or upgraded together | One module per file or supplier without an ownership reason |
| Configuration/package | Complete tenant composition, its modules and tenant settings | Selecting which capabilities a tenant receives | Replacing a complete tenant with one module |
| Release | Stored configuration revision reviewed for activation | Reproducible deployment and rollback | Assuming local edits already run in production |
| Agent | Bounded model-assisted judgement with explicit tools and outputs | Extraction, research, synthesis or uncertain classification | Deterministic transport, arithmetic or an unrestricted admin script |
| Agent graph | Coordination of agents/tools and typed intermediate results | Parallel research, specialist review, joins and supported human waits | Assuming graph completion is human acceptance |
| BPMN workflow | Durable business process with service/human tasks and explicit failures | Ordered operational work, retries, events and human responsibilities | Turning every short model call into a process |
| Case | Long-lived business context with documents, participants, tasks and milestones | Work needs a dossier-like lifecycle or case management | A timer or isolated API call without a case lifecycle |
| Task | Assigned human work and validated submission | A person must supply information or decide | An AI reviewer impersonating human authorization |
| Entity | Structured business record with stable identity and revisions | Persisting a supplier, product or other domain object | Storing an unstructured document as arbitrary attributes |
| Catalog | Explicit membership and scoped lookup over entity records | Reusable reference data and agent-grounded lookup | Assuming all entities of a type are automatically members |
| Document | Versioned source/business file with metadata and provenance | Preserving received or authored content | Internal agent execution reporting |
| Generated document | A configured preparation/render/review lifecycle | Repeatable templated business output | Assuming a rendered PDF proves business approval |
| Integration | Authored external connection, contract and credential references | HTTP/MCP/provider access requires controlled transport | Hiding credentials or invented API contracts in prompts |
| Tool | Bounded operation exposed to an agent | The agent needs an authorized capability | Granting access merely by mentioning it in a prompt |
| Action | Registered operation with a concrete input/output contract | A workflow or schedule dispatches platform work | An arbitrary action key invented from prose |
| Schedule | Tenant-owned trigger dispatching a registered action | Recurring work or service-level checks | A guarantee that the downstream business result completed |

A graph need not *become* a workflow. Embed agent work in a workflow when durable
business sequencing, ownership or service-task recovery is required. Add a case
only when long-lived business context warrants it. Keep deterministic fetching and
record writes in supported integration/actions/tools; ask a model only for the
uncertain part. First verify that the needed operation exists in this deployment.

## Ownership and evolution

Tenant packages own business names, fields, prompts, policies, schedules and
bindings. Platform code owns authorization, tenant isolation, revision checks,
execution protocols and generic guarantees. A missing platform capability is a
reported gap, not permission to invent configuration syntax.

Reuse existing definitions and namespaces before adding new ones. Read
[Modules and configurations](../concepts/module-packages.md) for dependency pins, ownership, upgrades,
removal and rollback. Read [Engineering patterns](engineering-patterns.md) for
failure boundaries. Choose a module boundary by cohesive capability and lifecycle;
use configuration values or records for supplier-specific differences.

Examples: a nightly price import usually needs a schedule, a supported fetch/write
operation and a catalog. Add an extraction agent for ambiguous source content; add
a workflow for independently recoverable stages; add a case only if humans manage
each import as a business case. A research council can be an agent graph producing
a document without requiring a case or BPMN workflow.
