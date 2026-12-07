---
title: "Forms, catalogs, schedules, and administration"
description: "Reusable forms, catalogs of entity records, catalog knowledge for agents, scheduled starts and the administrative MCP tools."
---

These capabilities extend the existing entity, knowledge, case, task, workflow,
schedule and configuration services. Definitions belong to tenant package versions;
there is no separate live definition store.

## Authoring

Declare `catalogs` and `forms` source directories in a module's `manifest.json`
`definitions` map. Each source file contains one definition, not an array wrapper.
Use the generated item schemas under `schema/definitions` as the authoritative contract.

A catalog definition:

```json
{"key":"parts","name":"Parts","entityTypeKeys":["part"]}
```

The `part` entity type must already exist in the composed package. Membership is
explicit: an existing entity is not automatically included just because its type
is allowed. One entity can belong to several catalogs. Archiving the entity makes
it unavailable in all of them; restoring preserves membership.

A reusable form:

```json
{
  "key":"order-input",
  "name":"Order input",
  "schema":{
    "type":"object",
    "required":["part","quantity"],
    "additionalProperties":false,
    "properties":{
      "part":{"type":"string","format":"uuid"},
      "quantity":{"type":"integer","minimum":1}
    }
  },
  "catalogFields":[{"pointer":"/part","catalogKey":"parts"}],
  "outputBindings":{"selectedPartId":"/part","quantity":"/quantity"}
}
```

Case types and BPMN descriptors use `inputFormRef`; task definitions and case task
forms use `formRef`. Existing inline schemas remain supported. A reference and an
inline schema cannot both be specified. The package assembler resolves and copies
the form into the owning definition. Workflow-owned snapshots preserve that copy.
Catalog fields store entity IDs and validate live availability on submission.
External JSON Schema references are rejected.

`outputBindings` maps workflow variable names to JSON Pointers in the submitted
input. Unbound values remain in the submission record. Reserved identity variables
cannot be overridden. Cases and process starts also retain their existing `input`
variable. Task and case transitions remain owned by their existing domain services.
The generic task workspace renders the resolved form; `/processes/start/:processKey`
renders a configured process start form.

## Reference field types

A reusable form can collect an entity ID through a dedicated selector. Declare
`x-mozaik-reference` on the string field itself:

```json
{
  "type": "object",
  "properties": {
    "supplier": {
      "type": "string",
      "title": "Supplier",
      "x-mozaik-reference": {"kind": "catalog-item", "catalogKey": "suppliers"}
    },
    "contact": {
      "type": "string",
      "title": "Contact",
      "x-mozaik-reference": {"kind": "entity", "entityTypeKeys": ["person"]}
    }
  }
}
```

Catalog item selectors search one configured catalog. Entity selectors search
permitted active entities; omit `entityTypeKeys` to allow all permitted types.
The form stores the selected ID while the selector displays its name. Submission
rechecks catalog membership or entity access, active status and configured type
restrictions. Optional empty selectors are skipped; requiredness is controlled
by JSON Schema `required`.

Legacy `catalogFields` mappings remain readable. New authoring uses the inline
reference annotation; do not apply both forms of configuration to the same field.
Selectors support nested properties, array items and local `$ref` schemas. They
are not supported in `not`, `contains`, `propertyNames`, unevaluated schema
positions, or with dynamic schema references. Package validation rejects these
combinations rather than silently skipping access validation.

## Catalog operations and indexing

REST endpoints under `/api/v1/catalogs` list definitions and provide catalog-scoped
record read, create, update, archive, restore, attach, and search. Creation requires
`requestId`; updates and lifecycle operations require `expectedRevision`. Catalog
mutations reuse entity management authorization, validation and audit behavior.

`POST /api/v1/catalogs/{key}/search` accepts `query`, `entityTypeKeys`, `attributes`,
`sort`, `offset` and `limit`. Attribute filters are exact, typed scalar comparisons;
`1`, `"1"` and `true` are distinct. Supported sorts are `NAME_ASC` and `NAME_DESC`
with entity-ID tie-breaking. Pages contain at most 100 records and stay inside the
10,000-hit search window. Null, compound, range and vector filters are unsupported.

Catalog search is eventually consistent: a saved change becomes searchable shortly
after. Results are rechecked against current membership, status, type, restrictions
and access before they are returned, and when search is unavailable the request fails
rather than returning unfiltered records.

## Knowledge and evidence

A knowledge base may select a catalog:

```json
{"key":"parts-knowledge","name":"Parts knowledge","source":{"kind":"CATALOG","catalogKey":"parts","entityTypeKeys":["part"],"attributes":{"published":true}}}
```

Assign its key through the agent's existing `knowledgeBaseKeys`. Assignment narrows
read scope; it does not grant permissions or administrative tools. Catalog-only,
document-only and mixed assignments share the existing knowledge policy snapshot.
Record availability and authorization are evaluated live.

The read-only tools `search_catalog` and `read_catalog_record` use server-resolved
scope and configuration. Evidence has `kind: CATALOG_RECORD`, `catalogKey`,
`entityId`, `revision` and typed supporting `fields`. Agent memory and the evidence
viewer preserve record citations without fabricated document/file references.
Previously used records are rechecked before subsequent scoped execution.

## Scheduling

Schedules are tenant-owned package definitions dispatched by Quartz through the
workflow-action queue. Read [Tenant schedules](../concepts/schedules.md) for source layout,
trigger semantics, action identities, templates, retries, run history, validation
and the complete case-SLA example. Use the `mozaik-schedules` skill for authoring.

Supported triggers are `DAILY`, Quartz `CRON` and `INTERVAL`. Built-in launch actions
require `policy.runAsUserId`; `platform.case.checkServiceLevels` instead derives
its authority from the persisted tenant schedule and accepts empty input. SLA
budgets stay in case types. Editing a schedule does not activate it.

## Administrative MCP

The separate authenticated `/api/v1/admin/authoring/mcp` endpoint requires tenant
administration access for discovery and invocation. Ordinary agent knowledge
assignments do not expose these tools.

- Drafts: `open_capability_draft`, `read_capability_draft`,
  `edit_capability_definition`, `diff_capability_draft`,
  `validate_capability_draft`, `save_capability_draft`, `plan_capability_activation`.
  Edits and saves require the current draft revision. A source file edit does not
  activate configuration.
- Catalogs: `list_data_catalogs`, `search_catalog_records`, `get_catalog_record`,
  `create_catalog_record`, `update_catalog_record`, `archive_catalog_record`,
  `attach_catalog_record`. Archive accepts `restore: true` for restoration.
- Knowledge: `preview_agent_knowledge`.
- Scheduling: `list_schedules`, `list_schedule_runs`, `run_schedule_now`.

Use the existing configuration review and activation operations after validating
and saving a draft. `review_configuration` returns readiness and activation
preconditions; `activate_configuration` is a separate explicit mutation. Preserve
revision and package-hash preconditions from that review.

## Verification

Do not activate a package merely to test that it installs: validate it and review the
version instead. Check what the package does end to end on a disposable tenant.

## Acceptance-test preflight

Call `get_authoring_contract` to compare the server kit with Studio's selected
knowledge kit and inspect the authoritative schema for each concept. Use the
package concept `catalogs` (not `dataCatalogs`). `list_workflow_actions` reports
registered action metadata and schema references; it does not execute actions.

A refreshed Studio bundle provisions its updated kit when the trusted package is
reopened. Start a new authoring chat after the update; existing chats retain their
old instructions. Do not build an acceptance package against a known stale kit.

Create the disposable tenant through platform administration, then connect a
separate Studio package window to that tenant using an authorized account. Tenant
admin MCP deliberately cannot provision tenants or switch authenticated identity.
Use separate authenticated restricted-user and other-tenant contexts for negative
authorization tests. A single administrator context cannot verify those denials.

Scheduled target input examples (replace the definition keys and supply valid form
values; the execution identity belongs in `policy.runAsUserId`):

```json
{"actionKey":"platform.case.start","input":{"typeKey":"purchase-request","title":"Scheduled purchase review","input":{"quantity":1}}}
```

```json
{"actionKey":"platform.workflow.startProcess","input":{"processKey":"purchase-review","variables":{"input":{"quantity":1}}}}
```

```json
{"actionKey":"platform.agent.run","input":{"agentKey":"product-support","prompt":"Review published products","title":"Scheduled product review"}}
```

Catalog creation takes `record: {entityTypeKey, entity: {displayName, attributes,
aliases, identifiers}}`. Updating takes `record: {expectedRevision, displayName,
attributes, aliases, identifiers}`. Only submit fields supported by the entity
type; attribute updates are validated by the entity service. Use the dedicated
archive/restore operation to change lifecycle status.

## Record access and form submission

Catalog knowledge assignments narrow available records; they do not grant record access. Use `get_catalog_record_access` and revision-guarded `update_catalog_record_access` to inspect or replace independent READ permissions. Entries use existing same-tenant principal IDs, not user IDs. `restricted: true` with no entries denies all readers; `restricted: false` retains tenant-member reads. Administrative write permission is separate. Search prefilters authorized IDs and rechecks records live.

Discover forms with `list_forms` and `get_form`. `submit_form` routes `owner` (`CASE_START`, `PROCESS_START`, `TASK`) plus `submission` to the matching owning operation; its schema contains that operation's revision/configuration/requestId requirements. It never creates an orphan form submission. Use the task/case/process context to obtain existing work's pinned form.

Queued conversation workers have bounded leases. Worker loss records an explicit uncertain failure and rejects late results; it does not replay potentially completed external effects. Inspect the failed run before starting a separately authorized retry.

## Start work services and process acceptance

Configure a process service with `execution.kind: "PROCESS"` and
`execution.definitionKey` referencing an enabled BPMN definition. Put
`inputFormRef` on that process definition. The service inherits the resolved
reusable form, including catalog fields; process `inputBindings`, when supplied,
replace the reusable form's output bindings. Do not duplicate a conflicting
inline schema or bindings on the service: package validation rejects conflicts.
A process without a reusable form retains the service's legacy inline input
contract. A process with no fields still has a start confirmation.

Use `get_authoring_contract` with `concept: "services"` to inspect the server
schema. Discover cards through `list_services` (optional `spaceId`), then use
`get_service` with `serviceKey` and the same space to read its resolved form and
`configurationId`. Call `start_service` with `serviceKey`, `configurationId`,
`title`, object `input`, UUID `requestId` and optional `spaceId`. Reuse the exact
request on uncertain retries. A stale unaccepted configuration requires refresh;
an accepted retry returns its original target.

Read the returned `startId` with `get_service_start`; use `processInstanceId`
with `get_process_workspace` for the authorized summary, pinned BPMN, activities
and task links. Continue human work through `get_task_context` and `complete_task`.
Assert acceptance, engine creation and business completion independently. Never
mark an accepted or running target complete without observing its terminal result.

Call `get_server_build` during preflight. It returns artifact build metadata,
separately from the kit version. `UNAVAILABLE` means revision cannot be verified;
`dirty: true` means the artifact includes local changes beyond the reported commit.
These are admin-authoring tools, not a substitute for separate restricted-user
and foreign-tenant UI/REST checks. Run mutations only in an authorized disposable
tenant. Preserve baseline evidence and record unavailable checks as blocked.

Kit 1.8.5 regenerates service item schemas to allow omitted inline `inputSchema`
for inherited-form and no-form process cards. An import-serialized null
`inputForm` does not select form inheritance; legacy service schemas and bindings
remain valid. Retain legacy inline-form fixtures when testing this boundary.

## Service naming compatibility

New packages declare the `services` concept, use `services` as the collection,
and reference it through navigation kind `service` and `serviceKey`. The former
`offerings`, `offering` and `offeringKey` spellings remain read aliases for older
packages and stored navigation. Do not declare both old and new owners. Service
keys and existing launch identities are unchanged. Existing database identifiers
and retry fingerprints remain stable. New API clients use `/services` and
`/service-starts`; the former URL paths remain compatibility aliases.
