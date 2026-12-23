---
title: "Document generations"
description: "A document-generation definition joins a structured draft schema, preparation graphs, review fields, calculations and a rendering workflow."
---

**Concept key:** `documentGenerations`. **Source:** a directory selected by `definitions.documentGenerations`.

A document-generation definition joins a structured draft schema, preparation graphs, review fields, calculations and a rendering workflow. Use it for correspondence, offers or reports that people must inspect and approve before an artifact is produced. Do not use it to fill a fixed layout from a document's existing metadata without review: a [document template](document-templates.md) does that.

The example shows a small draft with an editable body, prepared by an agent graph and rendered with a Typst template the package ships. A working installation also needs the referenced BPMN process, the agent graph and the template and logo files. Review questions use a declared array and an explicit recheck action; approval must be a separate path to rendering.

**Example file:** `src/document-generations/example.json`.

**Example schema:** [documentGenerations-definitions.schema.json](../../contracts/schema/definitions/documentGenerations-definitions.schema.json).

```json
{
  "key": "office.letter",
  "name": "Correspondence letter",
  "processKey": "office.generate-letter",
  "preparation": {
    "steps": [
      {
        "key": "draft",
        "graphKey": "office.draft-letter",
        "resultBindings": {
          "/draft": ""
        },
        "rebuildDocument": true
      }
    ]
  },
  "inputSchema": {
    "type": "object",
    "properties": {
      "request": {
        "type": "string"
      }
    }
  },
  "draftSchema": {
    "type": "object",
    "required": [
      "body"
    ],
    "properties": {
      "body": {
        "type": "string"
      }
    }
  },
  "template": {
    "title": "Letter",
    "blocks": [
      {
        "label": "Body",
        "path": "/draft/body",
        "type": "markdown"
      }
    ]
  },
  "reviewFields": [
    {
      "path": "/body",
      "label": "Body"
    }
  ],
  "rendering": {
    "engine": "TYPST",
    "template": "resources/documents/letter.typ",
    "assets": [
      {
        "resource": "resources/documents/letterhead-logo.png",
        "path": "assets/logo.png"
      }
    ],
    "documentTypeKey": "office.letter"
  }
}
```

**Keep the boundary clear.** Generation is not a template asset, and a successful writer is not a human approval. Keep printed business content separate from internal agent reports. Never route every review outcome to PDF rendering or treat answers as automatic approval.

Full contract: [documentGenerations schema](../../contracts/schema/modules/document-generations.schema.json).

## Fields

- `processKey`: the [BPMN](bpmn-definitions.md) process that prepares, reviews and renders the document.
- `inputSchema`, `initialInput`: the request input and its defaults.
- `draftSchema`: the structured business result that people review; the PDF is rendered from it.
- `preparation.steps`: ordered [agent graphs](agent-graphs.md) (`graphKey`) whose results are written into the draft through `resultBindings`; `phase` is `initial` or `recheck`. Each graph needs at least one `AGENT` node, directly or in a subgraph: a graph without one cannot run, and validation refuses it. The exception is an automatic generation (`workspace.actions: []`) created with `initialDraft`: it is rendered from that draft and never runs its preparation, so an agent-free graph there only warns (`generation.preparation.agentless`).
- `template.blocks` and `reviewFields`: what the editor shows and which draft paths people may edit.
- `calculation.outputs`: values derived from the draft, read-only in review.
- `rendering`: the Typst rendering (see [Rendering with Typst](#rendering-with-typst)).
- `workspace`: review actions (`approveRevision`, `completeReview`), findings, questions, decisions, the review viewer and visual-review regions.
- `reviewerRoles`, `workspace.actions[].roles` and `approvalRequirements.override.roles`: who may review, take an action or override its review prerequisites. Each lists membership roles and [business role](business-roles.md) keys; a member qualifies with either.
- `editorGraphKey`, `feedbackGraphKey`, `feedbackSchema`: optional graphs for editing assistance and feedback.
- `workspace.proposals`: agent proposals for draft items, optionally selecting records of a [catalog](catalogs.md) through `catalogKey`.
- `findingsPolicy`, `blockingFindingsPath`: whether agent findings block approval.

## Generating a document for a case

`processKey` is the process a person's request runs (a generation created in the app). It is
required even when only `createForCase` creates the generation, which never starts it: then name
the process that drives the generation (the one that calls `createForCase`, `prepare`, `review`
and `render`), and know that a person who creates such a generation by hand in the app starts that
process too. For a
case, model the generation in the case's own [CMMN plan](case-types.md#writing-the-cmmn-plan):
a blocking process task runs a BPMN that creates the generation and drives its steps. Case-type
`actions` are refused (`caseTypes.actions.unsupported`). The five actions:

| Action | Input | Result | Notes |
| --- | --- | --- | --- |
| `platform.documentGeneration.createForCase` | `caseId`, `generationKey`, `actorUserId` (all required); `input` (checked against the definition's `inputSchema`), `sourceFileIds` (at most 30), `initialDraft` (automatic generations only: saved as revision 1, so `prepare` is not needed and `render` takes `expectedRevision: 1`) | `generationId` | Creates the generation only; it does **not** start `processKey`. Pass the case starter in: `<flowable:in source="actorUserId" target="actorUserId"/>`. A case type's `generationInputBindings` overwrite fields of `input`. |
| `platform.documentGeneration.prepare` | `generationId` | `generationId` | Runs the preparation graph. Without a tenant AI provider key it fails; it is not skipped. |
| `platform.documentGeneration.review` | `generationId` | `generationId`, `revision`, `outcome`, the action's variables | Waits for the reviewer (a review task). Needs `completion="async"` **and** a message name on its result, see below. |
| `platform.documentGeneration.render` | `generationId`, optional `expectedRevision` | `fileId` | Needs an approved revision. |
| `platform.documentGeneration.inspect` | `generationId`, optional `reviewActionKey`, `citationPolicy` | `revision`, `draft`, `calculation`, `status`, `reviewsSatisfied`, `evidenceValid` | Reads the generation, for a gateway. |

There is no approve action: the reviewer approves in the workspace (an `approveRevision`
workspace action), which completes the waiting review step. Each action's `inputSchema` and
`outputSchema` are in the kit's `catalogs/workflow-actions.json` and the tenant's
`list_workflow_actions`.

```xml
<serviceTask id="create" name="Create the letter">
  <extensionElements>
    <mozaik:action key="platform.documentGeneration.createForCase" completion="async">
      <mozaik:input>{"caseId": "${variables.caseId}", "actorUserId": "${variables.actorUserId}",
        "generationKey": "office.client-reply", "input": "${variables.input}"}</mozaik:input>
      <mozaik:result>{"generationId": "${result.generationId}"}</mozaik:result>
    </mozaik:action>
  </extensionElements>
</serviceTask>
<serviceTask id="prepare" name="Prepare the draft">
  <extensionElements>
    <mozaik:action key="platform.documentGeneration.prepare" completion="async">
      <mozaik:input>{"generationId": "${variables.generationId}"}</mozaik:input>
    </mozaik:action>
  </extensionElements>
</serviceTask>
<serviceTask id="review" name="Lawyer reviews the draft">
  <extensionElements>
    <mozaik:action key="platform.documentGeneration.review" completion="async">
      <mozaik:input>{"generationId": "${variables.generationId}"}</mozaik:input>
      <mozaik:result messageName="document.generation.review.completed">{"reviewOutcome": "${result.outcome}"}</mozaik:result>
    </mozaik:action>
  </extensionElements>
</serviceTask>
<serviceTask id="render" name="Render the PDF">
  <extensionElements>
    <mozaik:action key="platform.documentGeneration.render" completion="async">
      <mozaik:input>{"generationId": "${variables.generationId}"}</mozaik:input>
      <mozaik:result>{"letterFileId": "${result.fileId}"}</mozaik:result>
    </mozaik:action>
  </extensionElements>
</serviceTask>
```

The waiting `review` action is refused at push without a message name
(`WAIT_FOR_EVENT workflow action requires a success messageName`), even with
`completion="async"`: give `messageName` on its `<mozaik:result>` (or `successMessage` on
`<mozaik:action>`). `mozaik validate` does not catch this yet.

The preparation graph receives the generation input under `input`, so its bindings read
`/input/input/<field>`; next to it are `/input/sources`, `/input/phase` (`initial` or `recheck`),
`/input/previousDraft` and, after review questions, `/input/answers`. A preparation graph needs
an AGENT node (`GRAPH_AGENT_NODE_REQUIRED`; validation refuses one without it, except in an
automatic generation filled by `initialDraft`, see Fields), so a generation that is prepared
needs a working AI provider: there is no draft without one, and people cannot type the first
draft themselves (without a preparation run the generation stays `QUEUED` with an empty draft
and every workspace action is disabled). A letter where "AI may help" but must also work
without it is not a generation today: use a [document template](document-templates.md) filled
from a form. The agent in a preparation graph uses the node's `modelOverride`, else its own
`model`, else the tenant's `defaultAgentModel`, as in [agent graphs](agent-graphs.md); with
none of them the run is refused before it starts with `AGENT_AI_CONFIGURATION_INVALID`. Without the tenant's own AI key (no `credentialRef`, or a secret it names
that has no value) the preparation is refused before the graph starts with
`AI_TENANT_CREDENTIAL_MISSING`; a key that goes missing while the graph runs fails the run with
the same code, not `GRAPH_EXECUTION_FAILED`.

**Who reviews.** Each `review` step creates one task, always assigned to the generation's owner
(the person the generation was created for, `actorUserId` of `createForCase`). It cannot be
offered to a group or routed per step. `reviewerRoles` and a workspace action's `roles` list
**tenant membership roles** (`TENANT_ADMIN`, `USER`, ...) allowed to act, not business roles
or groups: they disable actions for others, they do not route the task. For "HR drafts, an
HR partner approves", end the generation after HR's review and put the partner's approval in
an ordinary process user task with `approval` and `excludes: ["requester"]`.

## Data and presentation boundary

Agents and workflows produce values validated against their declared schemas.
Generation revisions retain the structured draft, calculations, source evidence
and decisions. A PDF is a rendered artifact, not the authoritative business data.
Changing paragraphs, columns or fonts must not change those values, and rendering
must not re-assess the business request or change its classification, confidence,
prices, approvals or citations.

A semantic editor can coexist with structured business data. Its editable blocks
and projections are not a reason to discard the structured result or duplicate it
as unverified agent-generated prose. Keep data ownership and editing rules explicit.

## Rendering with Typst

Configure `rendering` for every customizable PDF. `engine` is `TYPST`;
`template` is the path of the `.typ` template in the package, relative to the owning
module; the file must exist and must not be empty. `assets` lists further package files
(fonts, logos, images), each with `resource`, its package path, and `path`, the path
under `assets/` at which the template reads it; the template itself is
`assets/template.typ`. The files are read from the activated package version.
`documentTypeKey` assigns a declared, active [document type](document-types.md) to the
generated PDF when it is created; the file keeps its ordinary ownership and access
rules and does not depend on a later AI classification.
`readerGroupKeys` lists the [organization](organization-seeds.md) units whose members may
read the generated PDF besides its author, for example the group that decides on it in the
next task. Without it only the author and administrators can open the file. Reading the file
does not open the case it belongs to.

The package owns the `.typ` template, assets, labels, loops, paragraphs, tables,
fonts, spacing and pagination. A request to change document layout is a package
change. Without `rendering`, the platform uses a fixed built-in block layout for
simple Markdown, lists and tables; it is not customizable. When a requested layout
needs more than that, add a `rendering` section rather than working around the
default.

The rendering context includes `draft`, `calculation`, `evidence` and an optional
semantic `document`, together with presentation metadata. Bind the Typst template to
the structured values the document needs. For example, where a draft schema declares
an `items` array with `title` and `explanation`:

```typst
#let data = json("document.json")
#for item in data.draft.items [
  == #item.title
  #par(item.explanation)
]
```

These strings are data. Do not evaluate request text as Typst source. Prefer
deterministic Typst loops and formatting over asking an agent to generate another
prose copy merely to satisfy a layout requirement. The runtime checks access, pins
the template and asset files and renders the document. An existing Typst-enabled
definition is a useful starting point, not permission to copy its business fields or
approval requirements.

## Interactive Typst document review

A generation opts into inline PDF review with `workspace.viewer: "typst-document-review"`
and `workspace.visualReview.regions`. Each region declares `id`, `label`, `kind`
(`narrative`, `field`, `table`, or `calculated`) and a JSON pointer `path`.
Editable pointers reference existing review fields; narrative pointers reference
a configured Markdown/list section. Calculated pointers start with `/calculation/`
and stay read-only. The resulting review task uses the `typst-document-review`
viewer. Omission keeps the ordinary document editor.

Templates import `visual-review.typ` and call `review-region("region-id", content)`.
Only interactive previews include these markers. Identifiers select authorized
editors and must never be followed as URLs. Save, questions and approval remain
separate operations; a preview never saves a revision or publishes an artifact.
A case can open this review as its main view (see
[Case types](case-types.md#configured-case-main-view)).

## Decisions on the entries of a list

When a person must decide the entries of a list one by one, for example each clause of a
contract, declare `workspace.decisions`. The review task then shows every open entry as a
numbered request, linked to its line in the document, instead of one general remark:

```json
"decisions": {
  "path": "/clauses",
  "field": "choice",
  "open": "To decide",
  "options": [
    { "value": "Accept", "label": "Use the new wording" },
    { "value": "Refuse", "label": "Keep the contract's wording" }
  ],
  "numberField": "id",
  "titleField": "title",
  "reasonField": "why",
  "warningField": "rejected",
  "showFields": ["original"],
  "editFields": ["proposal"],
  "detailFields": ["article", "lawText"],
  "checkPath": "/checks"
}
```

- `path` names a list of the draft that is also a `table` region of `visualReview`. Print each
  entry with `review-row(regionId, index, reference, content)`, or it gets no mark.
- `field` holds the choice; `open` and every option value are values of its `enum`. An entry
  with any other value needs no decision and is not listed.
- The labels of the shown fields are their `title` in the draft schema.
- Choices are saved together as one new revision. They do not approve the document: keep a
  blocking finding for open entries, and name it in `checkPath` so that it is not shown twice.

## Review questions and recheck

For document review, declare `workspace.questions: {"path":"/questions","submitActionKey":"recheck"}`.
The path is relative to the draft and must reference a declared array of strict
question objects (the format is described in
[BPMN definitions](bpmn-definitions.md#structured-human-questions)). Declare the
named action with command `completeReview` and a recheck outcome. Keep document
approval as a separate `approveRevision` action. The workflow must route the recheck
outcome back to preparation, not rendering.

Preparation steps may declare phase `initial` or `recheck`. Recheck receives
`answers`, `answerEvidence` and `previousDraft` in its context. Bind these explicitly
through `/input/answers`, `/input/answerEvidence`, `/input/previousDraft` in a recheck
graph. Initial graphs must not require a previous draft. Return unresolved questions
again after rechecking; user answers are evidence, not automatic clearance of blockers
or commercial approval. Question submission is bound to the generation revision.
Further clarification creates another question set and retains completed history.
See [Structured human questions](../how-to/human-questions.md) for the full flow, and
[Configurable action approvals](../how-to/approvals.md) for agent reviews required
before `approveRevision`.

## Verification

Validate the package with `mozaik validate` and render representative data, including
long multi-page explanations, multiple items, empty optional values and Unicode.
Inspect the PDF visually and check that classifications, amounts, confidence and
citations agree with the persisted structured result. A missing rendering service is
a validation limitation, not a successful rendering check. Report whether a change is
only authored, validated or actually activated.

New versions do not rewrite historical generation revisions or exported PDFs.
Preserve the original data, source pins, approvals and provenance when an explicit
document revision is requested. A presentation change does not authorize billing,
communication, overwriting completed documents or paid agent runs.

## Connects to

- [BPMN definitions](bpmn-definitions.md) — `processKey` names the process that runs the generation.
- [Agent graphs](agent-graphs.md) — `preparation.steps[].graphKey`, `editorGraphKey` and `feedbackGraphKey` name the graphs that prepare and assist.
- [Module packages](module-packages.md) — `rendering.template` and `rendering.assets[].resource` name files the module ships.
- [Document types](document-types.md) — `rendering.documentTypeKey` types the generated PDF.
- [Agents](agents.md) — `workspace.actions[].approvalRequirements.reviews[].agentKeys` names agent reviewers required before approval.
- [Catalogs](catalogs.md) — `workspace.proposals.targets[].catalogKey` lets agent proposals select active catalog records.
- [Case types](case-types.md) — `workspace.mainView.generationKey` uses a generation.
- [Document templates](document-templates.md) — the simpler, review-free way to fill a layout from document data.
