---
title: "Decisions"
description: "A decision definition registers a versioned rule resource, currently DMN, with input/output schema references."
---

**Concept key:** `decisions`. **Source:** a directory selected by `definitions.decisions`; collections: `definitions`, `schemas`.

A decision definition registers a versioned rule resource, currently DMN, with input/output schema references. Use it for configurable routing or eligibility rules that should be explicit and testable rather than buried in prompts or workflow labels. Do not use it for a human business approval: that is a task with outcomes.

Store descriptors under `definitions/`, contract schemas under `schemas/`, and the DMN resource in the decisions directory. `resource` resolves from the decisions directory (the one `definitions.decisions` selects, usually `src/decisions`), not from the module root as a BPMN `resource` does: the example below reads `src/decisions/resources/office/decisions/dispatch.dmn`. `decisionKey` must identify the decision inside that resource. A workflow or standard-ingestion routing binding calls the decision with the declared inputs and interprets the typed result.

**Example file:** `src/decisions/definitions/example.json`.

**Example schema:** [decisions-definitions.schema.json](../../contracts/schema/definitions/decisions-definitions.schema.json).

```json
{
  "key": "office.document-dispatch",
  "label": "Document dispatch",
  "type": "DMN",
  "resource": "resources/office/decisions/dispatch.dmn",
  "decisionKey": "document-dispatch",
  "inputSchemaRef": "office.routing-input",
  "version": "1.0.0",
  "status": "ACTIVE"
}
```

**Example file:** `src/decisions/schemas/example.json`.

**Example schema:** [decisions-schemas.schema.json](../../contracts/schema/definitions/decisions-schemas.schema.json).

```json
{
  "key": "office.routing-input",
  "schema": {
    "type": "object",
    "properties": {
      "documentTypeKey": {
        "type": "string"
      }
    },
    "required": [
      "documentTypeKey"
    ]
  }
}
```

**Keep the boundary clear.** Declaring DMN does not invoke it. The consumer must define the meaning of its result. Keep human business approval separate from an automated routing decision, and pin compatible versions where required.

**Arithmetic in expressions.** Numbers a process passes in arrive as decimals. Division keeps the fraction to 16 significant digits, so `(s1 + s2 + s3 + s4 + s5 + s6) / 6` over scores summing to 23 gives 3.833…, and a rule `>= 4` does not match it. An exact quotient compares equal to the whole number (`8 / 2 == 4`).

Full contract: [decisions schema](../../contracts/schema/modules/decisions.schema.json).

## Fields

- `key`, `version`, `status`: the identity and exact version consumers pin.
- `type`: `DMN`.
- `resource`: the DMN file, relative to the decisions directory (for example `src/decisions`); it cannot leave that directory.
- `decisionKey`: the decision ID inside that file.
- `inputSchemaRef`, `outputSchemaRef`: keys of entries in the `schemas` collection describing the facts and the result.

## DMN document routing

Standard ingestion **1.1.0** evaluates DMN decisions for document routing. Version
1.0.0 retains its original resources and behavior. Selection is explicit; upgrading the runtime does not opt an existing tenant into a new profile.

An [intake profile](intake-profiles.md) selects two decisions: `intervention` for recognition problems
and exhausted action retries, and `dispatch` for business work after activation.
The profile declares their exact versions and an allowlist of task-template and
queue keys. Unknown or inactive queues fail explicitly. Queue membership and
object access remain runtime administration responsibilities.

```json
{
  "preset": "fast",
  "version": "1.1.0",
  "operatorGroupKeys": ["operations"],
  "routing": {
    "intervention": {"key": "routing.intervention", "version": "1"},
    "dispatch": {"key": "routing.business-dispatch", "version": "1"},
    "allowedTaskDefinitionKeys": ["routing.review", "routing.process"],
    "allowedQueueKeys": ["document-review", "business-work"],
    "fallbackTaskDefinitionKey": "routing.review",
    "fallbackQueueKey": "document-review"
  }
}
```

The decision contract is independent of a particular business domain. Inputs:

| Fact | Meaning |
| --- | --- |
| `documentTypeKey` | Saved document type from the pinned configuration, or empty before classification |
| `metadata` | Persisted metadata, not unaccepted extraction suggestions |
| `taxonomyNodeKeys` | Directly assigned, accepted classification nodes |
| `taxonomyAncestorKeys` | Their ancestors in the pinned taxonomy |
| `taxonomyKeys` | Union of direct nodes and ancestors, for subtree matching |
| `mode` | `INTERVENTION` or `DISPATCH` |
| `issueCode`, `stage` | Stable issue category and failing/review checkpoint |
| `fileId`, `fileVersionId` | The document and version being processed |

Match taxonomy keys, not labels or UUIDs. A rule such as
`taxonomyNodeKeys.contains('finance.invoices')` applies to that directly assigned
node; `taxonomyKeys.contains('legal')` also includes descendants. Multiple
classifications do not imply multiple business tasks. Use a single-result policy
such as UNIQUE and make overlapping conditions explicit. Cycles, foreign nodes
and nodes outside the pinned configuration are rejected.

A matched decision returns `outcome` (`TASK` or `REVIEW`) and `taskDefinitionKey`.
An optional `assigneeQueueKey` overrides the template assignment. If omitted or
null, routing uses the pinned template’s `assignment.assigneeQueueKey` or
`assignment.assigneeAgentKey`. Queue assignments must be in the profile allowlist.
Agent assignment is permitted for TASK dispatch only, with explicit eligible and
automatic agent execution, the selected agent in `agentExecution.agentKeys`, and
a configured service actor. The existing agent runtime rechecks the agent, actor,
knowledge permissions, approvals and completion policy. Unsupported or ambiguous
assignments fail explicitly; an agent never silently replaces human intervention. Intervention decisions may return REVIEW only. No match or
multiple returned results selects the profile's explicit fallback review.
Malformed results and evaluator failures stop the action; they do not select an
arbitrary destination or downgrade authorization. Output references are validated
against the allowlist and the pinned task definitions. The reusable schemas are
[document-routing-facts.schema.json](../../contracts/schema/decisions/document-routing-facts.schema.json) and
[document-routing-result.schema.json](../../contracts/schema/decisions/document-routing-result.schema.json).

Review templates must have outcomes whose configured `resolutionOutcome` values
are RETRY and REJECT. A selected outcome is read from the task's recorded transition
and immutable definition snapshot, rather than trusting arbitrary request variables.
RETRY returns to the relevant recognition/validation action. Closing a review task
never declares the document correct. A dispatch fallback retries its DMN decision
against the corrected saved facts. It does not permit arbitrary queue overrides.

Built-in intervention codes are CLASSIFICATION_UNCERTAIN, METADATA_INVALID,
ENTITY_PROCESSING_FAILED, ACTIVATION_FAILED and PROCESSING_FAILED. Technical actions
enter review only after the existing retry policy finishes. The existing entity
candidate review lifecycle and durable wait remain in place; this change routes
entity-processing failures but does not duplicate or replace entity candidate tasks.

The workflow pins the configuration version active when it starts. DMN evaluation
and task-template lookup use that version and the explicit decision version, and
tasks hold their definition snapshot, so activating a new version does not change
documents already in flight. Retries reuse the same evaluation; business dispatch
happens once per configuration, profile and document version.

Business dispatch creates one task referencing the existing document, without
moving or copying its bytes. Dispatch completion is separate from completion of
the business task.

A routing module typically contains the DMN tables, their decision definitions, the
task templates they return, the taxonomy nodes they match and a selectable intake
profile; it needs no custom BPMN. Installing such a module does not replace an
active default profile. Make sure the tenant has the queues the allowlist names, and
try the routing on a test tenant before activating it on a productive one.

### Agent-assigned template

DMN may return `{"outcome":"TASK","taskDefinitionKey":"library.brief"}`.
The template can then supply:

```json
{
  "assignment": {"assigneeAgentKey": "library.reader"},
  "agentExecution": {
    "eligible": true,
    "automatic": true,
    "agentKeys": ["library.reader"],
    "serviceActorUserId": "<active tenant SERVICE user UUID>",
    "completionOutcome": "briefed",
    "requiredOutputTypes": []
  }
}
```

This fragment of a [task definition](task-definitions.md) requires an existing
`briefed` completion outcome and an enabled TASK-capable agent. Provision the service actor and its least-privilege document
access for each tenant; do not copy another tenant’s actor UUID. A successful
read-only briefing can be recorded as an execution outcome without generating a
new document. Launch is deduplicated by the routed task and assignment revision.


### Classification agent tasks

The `classify_and_apply_document_type` tool classifies a document and applies its
document type. Configure `options.classificationIntakeProfileKey` on the agent;
its pinned standard profile supplies `classificationThreshold`. The tool accepts
only `fileId`, checks the authorized document version and applies a known active
type only above the configured threshold. Existing types are protected by the
version-aware reclassification path. The service actor needs document WRITE access.

Use `agentExecution.requiredSuccessfulToolKeys` to require the applying tool before
agent completion. A failed/low-confidence or proposed tool call does not satisfy
this requirement, even if the model says it finished. Below-threshold results leave
the document unchanged and the task requiring attention. The agent's tool list and
tenant tool policy must explicitly permit this mutation. This does not approve an
invoice or perform subsequent business processing.


Classification confidence is the explicit model-returned 0–1 score; missing or
invalid values are rejected. It is not a calibrated probability. Historical taxonomy
assignments retain their stable keys across configuration versions; routing maps only
keys present in the pinned taxonomy.

## Connects to

- [Intake profiles](intake-profiles.md) — `ingestionPipeline.routing.intervention` and `.dispatch` select decisions by key and version.
- [Task definitions](task-definitions.md) — a routing result's `taskDefinitionKey` names the task template to create; it must be in the profile's allowlist.
- [Taxonomy](taxonomy.md) — routing rules match `taxonomyNodeKeys` and `taxonomyKeys`.
- [Document types](document-types.md) — routing facts include the saved `documentTypeKey`.
- [Terms](terms.md) — routing facts include persisted metadata.
- [Agents](agents.md) — an agent-assigned template names the agent in `assignment.assigneeAgentKey` and `agentExecution.agentKeys`.
- [BPMN definitions](bpmn-definitions.md) — processes evaluate decisions as steps.
- [Tool policy](tool-policy.md) — the tenant tool policy must permit a mutating tool such as document-type assignment.
