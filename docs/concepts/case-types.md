---
title: "Case types"
description: "A case type defines a business situation with a dossier, inputs, participants and CMMN plan, forms, milestones and artifact history."
---

**Concept key:** `caseTypes`. **Source:** a directory selected by `definitions.caseTypes`.

A case type defines a business situation with a dossier, inputs, participants and CMMN plan, forms, milestones and artifact history. Use it when several pieces of work and evidence belong to one tracked request. Do not use it for a single straight-through workflow with no case file: a [BPMN definition](bpmn-definitions.md) started by a [service](services.md) is enough.

The example defines a service-request case with a dossier, a referenced input form and a companion CMMN resource. To orchestrate work, add a CMMN resource and task/process bindings. A document-first case can select a generation as its main view; that is separate from individual task layouts.

**Example file:** `src/case-types/example.json`.

**Example schema:** [caseTypes-types.schema.json](../../contracts/schema/definitions/caseTypes-types.schema.json).

```json
{
  "key": "office.service-request",
  "name": "Service request",
  "inputFormRef": "office.request-input",
  "cmmn": {
    "key": "office.service-request",
    "resource": "resources/office/cmmn/service-request.cmmn"
  },
  "dossier": {
    "create": true,
    "titleSuffix": " - service request"
  },
  "workspace": {
    "mainView": {
      "kind": "OVERVIEW"
    }
  }
}
```

**Keep the boundary clear.** A case type is not a running case. Its definition is pinned when work is created, so a new configuration must not silently rewrite an existing case’s process or forms. Case SLAs and calendars must follow their actual consumer semantics.

Full contract: [caseTypes schema](../../contracts/schema/modules/case-types.schema.json).

## Fields

- `inputSchema` or `inputFormRef`: the case's start input; `inputFormRef` names a [form](forms.md). `initialInput` and `variables` supply defaults.
- `dossier`: the case's dossier (`create: true`, optional `titleSuffix` for the ones the case creates) and what the case may start from; see [Starting from documents](#starting-from-documents). A dossier the case creates has no [dossier type](dossier-types.md): there is no field to give it one, so do not define a dossier type for case files.
- `cmmn`: the CMMN plan (`key` and module-local `resource`) with stages, human tasks, milestones and process tasks. A plan item with a `repetitionRule` and no entry criterion repeats as soon as it completes, so a repeating stage without an entry criterion must hold something open: validation refuses an `autoComplete="true"` one whose items are only event listeners or items waiting on an entry criterion (mark the awaited item with a `requiredRule`, or give the stage an entry criterion). A plan that still never comes to rest fails its command with `CASE_PLAN_RUNAWAY` instead of hanging.
  A process task names its process by the `processKey` of a [BPMN definition](bpmn-definitions.md) in the package, as the text of a `processRefExpression` child, and must stay blocking (the default):
  `<processTask id="prepareContract" name="Prepare contract"><processRefExpression>office.prepare-contract</processRefExpression></processTask>`.
  Any other form (a `processRef` attribute, a `${...}` expression, a key not declared in `bpmnDefinitions`) fails with `Unknown CMMN process reference`. See [Writing the CMMN plan](#writing-the-cmmn-plan) for the attributes every process task needs. The process runs under the case's business key, so its user tasks belong to the case. It receives `caseId` and `actorUserId` (the person who created the case), so its actions run as that person and its approval tasks know the requester. A `flowable:in` mapping of `actorUserId` replaces it, which also changes who counts as the requester: map it only when someone else should.
- `taskForms`: per CMMN task, the form or reusable [task definition](task-definitions.md) (`taskDefinitionRef`), outcomes, source requirements and presentation.
  `kind` says what a completion does. A `DECISION` applies the chosen outcome's `variables` (which `ifPart` sentries read) and never changes the case's start input. A `PREPARATION` edits the start input: the fields its form declares replace theirs, every other start field is kept; it cannot declare outcomes. A `PLAIN` task (check a file, call the client, leave a note) changes no case data: completing it keeps the start input and sets no variables, its submitted values stay on the task record and in the case activity, and it cannot declare `outcomes`, `outputBindings`, `variables`, `dateBindings` or `inputRequirement`. Its form may be empty (`"schema": {"type": "object"}`), and it then completes with `{"input": {}}`. Without `kind`, a task with outcomes is a decision and one without is a preparation. An outcome with `requiresComment: true` refuses a blank comment (`COMMENT_REQUIRED`); the task's form then needs a top-level `comment` field. A decision reads its outcome from the submitted input (`outcomePointer`, default `/outcome`) after the form schema checked it, so a closed form (`additionalProperties: false`) must declare that field; validation rejects one that does not.
- `actions` is not supported: validation rejects it, because case actions are never run. A step that starts a workflow is a CMMN process task (bound to a [BPMN definition](bpmn-definitions.md)); a step that must run when the case is created is a plan item without an entry criterion; a step a person triggers is a human task.
- `generationInputBindings`: how case data fills a generation's input.
- `workspace`: header fields, assignment, participant roles, milestones, the main view and an optional case map.
- `artifactHistory`: keep generated artifacts and their revisions on the case.
- `serviceLevels`: request and step time budgets (see below).
- `businessLifecycle`: business stages separate from engine status (see below).
- `businessData`: public, revisioned summary fields that views can filter (see below).
- `events`: named events the case can receive, each mapped to a CMMN `eventListener`, with an optional payload schema.
- `conversation`: binds each case to one address on a messaging channel, read from its input; inbound messages from that address arrive as case events.

## Starting from documents

A case can start from documents people already have: from an existing dossier, or from files
collected in the Collection panel. `dossier.startFrom` lists what the type accepts; without it a
case starts empty, as before.

```json
"dossier": {
  "create": true,
  "titleSuffix": " - purchase review",
  "startFrom": ["dossier", "files"],
  "dossierTypes": ["property"],
  "prefill": {
    "/building": { "documentField": "property_address", "document": "register" },
    "/price": { "documentField": "purchase_price" }
  },
  "documents": [
    { "key": "register", "label": "Land register extract", "types": ["land-register"], "required": true, "max": 1 },
    { "key": "others", "label": "Other documents", "types": ["*"] }
  ]
}
```

- `startFrom`: `dossier` (that dossier becomes the case's dossier; the person needs the right to
  change it, because results are filed there), `files` (a new dossier that links to the collected
  files), `empty`. Without `empty` the start page asks for documents, and a schedule, an agent or
  a process cannot start the type. Start buttons appear only where the type accepts the source and
  the person may start its [service](services.md).
- `dossierTypes`: only dossiers of these [types](dossier-types.md). Absent: any dossier.
- `documents`: the documents the case needs, by `key`. Each document goes to the first entry that
  takes its [document type](document-types.md) (`*` takes any) and has room (`max`); the person can
  correct that before the start. A `required` entry without a document blocks the start. A
  document no entry takes is not used. Without `documents`, all are used under the key `documents`.
- `prefill`: start-form fields (JSON pointers) filled from a document's metadata (`documentField`,
  a term key; `document` limits it to one key) or from the dossier (`{"dossier": "title"}`). When
  documents disagree, the person picks.

A case takes at most 30 documents. A document without readable text is left out; one that is still
processed is accepted, and the workflow waits for it. Access never changes: every reader of the
dossier keeps seeing exactly what they could.

The process reads the documents with the action `platform.case.documents`. It waits, so its result
needs a `messageName`; push refuses it without one, and `mozaik validate` does not catch that yet:

```xml
<serviceTask id="documents" name="Read the documents"><extensionElements>
  <mozaik:action key="platform.case.documents" completion="async">
    <mozaik:input>{"caseId": "${variables.caseId}"}</mozaik:input>
    <mozaik:result messageName="case.documents.ready">{"provided": "${result.provided}", "fileIds": "${result.sourceFileIds}", "registerId": "${result.byKey.register.0.fileId}"}</mozaik:result>
  </mozaik:action>
</extensionElements></serviceTask>
```

It answers when every document is processed and fixes their versions, so a later version never
changes a running case (the case page says that a document changed). Its output:

- `provided`: `false` when the case started empty; keep a search for that branch if `startFrom`
  contains `empty`;
- `sourceFileIds`: the usable documents, for `platform.documentGeneration.createForCase`;
- `byKey`: the documents by key, every declared key present (an empty list when there is none);
- `missing`: labels of required documents that turned out to be unusable; `unreadable`: names left
  out. Decide in the process what to do about them, for example ask a person.

In a dossier that existed before the case, a final decision protects only the documents the case
used; the rest of the dossier stays open to everybody who may change it.

## Writing the CMMN plan

The plan is Flowable CMMN 1.1 XML
(`xmlns="http://www.omg.org/spec/CMMN/20151109/MODEL"`, `xmlns:flowable="http://flowable.org/cmmn"`).
The tenant's validation enforces these rules; the local check does not read the XML.

- Exactly one `<case>`, whose `id` equals `cmmn.key`.
- A `processTask` is blocking (no `isBlocking="false"`), has
  `flowable:inheritBusinessKey="true"` and `flowable:sameDeployment="true"`, and names its
  process in a `<processRefExpression>`. The first two attributes are each reported on their
  own run (`CMMN process tasks must inherit the case business key ...`, then `... must pin
  sameDeployment`), so set both from the start.
- A `humanTask` has either `flowable:assignee` or `flowable:candidateGroups` (a declared group),
  not both, and no `candidateUsers`; a `flowable:formKey` names an entry in `taskForms`.
- A `decisionTask` is blocking, names an active package decision in `<decisionRefExpression>`,
  and has no `flowable:*` attributes. The decision sees **only the inputs you map** and only
  **mapped outputs** come back as case variables; without mappings it is evaluated with nothing
  and its result is dropped (the tenant accepts that; `mozaik validate` warns). Map inputs from
  case variables or fields of them, and outputs by the decision's output names:

  ```xml
  <decisionTask id="findManager" name="Find the responsible manager" isBlocking="true">
    <extensionElements>
      <flowable:in source="input.buildingCode" target="buildingCode"/>
      <flowable:out source="managerUserId" target="managerUserId"/>
    </extensionElements>
    <decisionRefExpression>rentals.building-manager</decisionRefExpression>
  </decisionTask>
  ```

  Declare an output a timer or task reads (`managerUserId`, a computed date) in `variables`
  too, so its name is known before the decision has run.
- A timer reads a declared date variable: `<timerExpression>${followUpDate}</timerExpression>`.
  Event listeners are plain `eventListener` elements, one per `events` entry.
- Not allowed: `task`, `caseTask`, `discretionaryItem`, `userEventListener`, and any extension
  other than `flowable:in` and `flowable:out`.
- Reserved, and refused as names in form `variables`, `outputBindings` and `dateBindings`:
  `input`, `sourceFileIds`, `_submission`, `caseId`, `tenantId`, `actorUserId`, `ownerUserId`,
  `dossierId`, `configurationId`, and any name starting with `_`.

### Variables in the process

When a case starts, the platform sets the case type's `variables`, the start form's bindings,
`input` (the whole start input), `caseId`, `dossierId`, `actorUserId` (the person who started
the case), `configurationId` and `sourceFileIds`. A process started by a process task receives
only `caseId`, `configurationId` and the business key (`case:<caseId>`) by itself. Pass anything
else in with `flowable:in`, and return values with `flowable:out`. Always pass `actorUserId` on
under its own name: four-eyes approvals and `platform.documentGeneration.createForCase` need it.

```xml
<processTask id="approval" name="Approve the purchase" isBlocking="true"
             flowable:sameDeployment="true" flowable:inheritBusinessKey="true">
  <extensionElements>
    <flowable:in sourceExpression="${input.amount}" target="amount"/>
    <flowable:in source="actorUserId" target="requesterUserId"/>
    <flowable:in source="actorUserId" target="actorUserId"/>
    <flowable:out source="decision" target="decision"/>
  </extensionElements>
  <processRefExpression>purchases.purchase-approval</processRefExpression>
</processTask>
```

In the process, `${variables.caseId}` is the case id that
`platform.case.updateData` needs; a case's business data starts at revision `0`, and each
update must pass the current revision. When the plan ends because its process ended, the case
currently keeps the status `IN_PROGRESS` until something else happens to it (a task, a timer);
do not rely on `RESOLVED` to list finished cases yet, record the outcome in `businessData` and
filter on it. Likewise, do not make a later plan item wait for a process task to
complete (a sentry `onPart` on its `complete` event): a process task whose process waits on a
`completion="async"` action was seen to stay `active` after the process ended, so the waiting
item never starts, without an error. Start later steps from a timer, from a human task's
completion, or from the process itself (it can create the tasks), and keep the dependency there. A complete case is in
[purchase-request-package](../../examples/purchase-request-package/package-manifest.json).

### Timers, stages and conditions in a plan

A plan can do more than run one process task. The pattern below was tried on a tenant (an
onboarding case): a stage per department; inside it, the department's task, a timer at a date
computed by `inputDateBindings`, and a "late" task for HR that starts when the timer fires and
ends by itself once the department's task completes. An `ifPart` sentry on a case variable picks
one of several tasks (here by office); the stage completes with its task (`autoComplete`).

```xml
<stage id="itStage" name="IT" autoComplete="true">
  <planItem id="pi_it_de" definitionRef="it_de"><entryCriterion id="ec_it_de" sentryRef="s_it_de"/></planItem>
  <planItem id="pi_it_en" definitionRef="it_en"><entryCriterion id="ec_it_en" sentryRef="s_it_en"/></planItem>
  <planItem id="pi_itDeadline" definitionRef="itDeadline"/>
  <planItem id="pi_itLate" definitionRef="itLate">
    <entryCriterion id="ec_itLate" sentryRef="s_itLate"/>
    <exitCriterion id="xc_itLate_de" sentryRef="s_itDone_de"/>
    <exitCriterion id="xc_itLate_en" sentryRef="s_itDone_en"/>
  </planItem>
  <sentry id="s_it_de"><ifPart id="if_it_de"><condition><![CDATA[${office == 'Zurich'}]]></condition></ifPart></sentry>
  <sentry id="s_it_en"><ifPart id="if_it_en"><condition><![CDATA[${office != 'Zurich'}]]></condition></ifPart></sentry>
  <sentry id="s_itLate"><planItemOnPart id="op_itLate" sourceRef="pi_itDeadline"><standardEvent>occur</standardEvent></planItemOnPart></sentry>
  <sentry id="s_itDone_de"><planItemOnPart id="op_itDone_de" sourceRef="pi_it_de"><standardEvent>complete</standardEvent></planItemOnPart></sentry>
  <sentry id="s_itDone_en"><planItemOnPart id="op_itDone_en" sourceRef="pi_it_en"><standardEvent>complete</standardEvent></planItemOnPart></sentry>
  <humanTask id="it_de" name="IT: Laptop und Konten vorbereiten" flowable:candidateGroups="onboarding.it" flowable:formKey="it-de"/>
  <humanTask id="it_en" name="IT: prepare laptop and accounts" flowable:candidateGroups="onboarding.it" flowable:formKey="it-en"/>
  <timerEventListener id="itDeadline" name="Ready-by date"><timerExpression>${readyBy}</timerExpression></timerEventListener>
  <humanTask id="itLate" name="Late: IT" flowable:candidateGroups="onboarding.hr" flowable:formKey="late-it"/>
</stage>
```

- Every element id, sentry and criterion included, is unique in the whole file.
- `office` is a start-form value bound with `outputBindings`; `readyBy` comes from
  `inputDateBindings` (calendar offsets only). A timer whose date has passed fires at once.
- Each `formKey` names a `taskForms` entry of the case type. A plan whose last step must still
  happen after everything is done (a reminder on the start date) sets `autoComplete="false"` on
  the `casePlanModel`.
- Do not hang later items on a process task's `complete` (see above); start them from timers
  and human tasks as here.
- A stage with `autoComplete="true"` completes as soon as nothing in it is active: a timer
  waiting to fire does not hold it open, and neither does a task still waiting for its entry
  criterion. The example works because a task is active in it. A stage that holds only a timer
  and the task the timer starts needs `autoComplete="false"` (and an exit criterion), or it ends
  at once and terminates both, with no error.
- A timer is scheduled when its stage becomes active, not when an entry criterion of a sibling
  is met: a timer whose date comes from a later task (a review date set at approval) belongs in a
  stage entered after that task. Its variable must exist when the stage starts, or the case
  fails (`Unknown property`), which only `export_diagnostics` shows.
- A repeating stage (`<itemControl><repetitionRule/></itemControl>`) needs an entry criterion.
  Without one it restarts as soon as it completes, the case stops moving and nothing reports an
  error.

## Case presentation and task workspaces

### Request and step service levels

Case types may declare `serviceLevels`, pinned when each case is created:

```json
{"serviceLevels":{"key":"first-offer","label":"First approved offer","durationSeconds":420,"warningBeforeSeconds":84,"completionActionKey":"platform.documentGeneration.render","pauseTaskTypes":["CASE_HUMAN_TASK","TYPST_DOCUMENT_REVIEW"],"steps":[{"key":"prepare","label":"Prepare offer","actionKey":"platform.documentGeneration.prepare","durationSeconds":300,"warningBeforeSeconds":60}],"taskTargets":[{"key":"review","label":"Human review","taskType":"TYPST_DOCUMENT_REVIEW","durationSeconds":14400,"warningBeforeSeconds":2880}]}}
```

The overall clock starts at persisted case creation and ends at the first recorded
successful matching workflow action. Step clocks start at action request creation,
include queue and retry time, and end at recorded success. Human task targets start
at task creation; completing late retains `MISSED` in the case timing view and
`BREACHED` on the task. Only explicitly listed task types pause the overall
processing clock. Overlapping human waits count once; total elapsed time remains
visible. Pausing after a missed deadline cannot erase it.

Durations are 24/7 elapsed seconds, not office hours or business-calendar
durations. Warnings must be shorter than their target. Target keys, action keys
within steps, and task types within task targets must be unique. A task already
owned by a task definition's own `sla` cannot also be managed by this policy.
Policies are pinned: changing a package does not silently change existing cases or
restart their clocks. Subsequent offer revisions retain the original overall
first-offer result and add separate action/task rows; they do not claim a fresh
first-offer SLA.

The case workspace shows request, start, finish, deadline, elapsed, processing,
excluded-human and queue times. Missing completion evidence is `UNKNOWN`, not a
successful SLA. A tenant [schedule](schedules.md) with the action
`platform.case.checkServiceLevels` refreshes up to 100 cases per run; opening a case
also refreshes it. Search indexing is asynchronous, so saved views are operational
monitoring, not a guaranteed real-time alarm.

CASE [views](views.md) can filter `sla_status` and show `sla_due_at`, `sla_warning_at`,
and `sla_label`; TASK views retain `sla_status`, `due_at`, and `warning_at`, and may
filter `related_case_type`. Use separate filters for `WARNING`, `BREACHED`/`MISSED`,
and `FAILED`. No automatic notification or escalation is implied; task-level
reminders and escalation are configured on
[task definitions](task-definitions.md#deadlines-reminders-and-escalation).

### Supported presentation settings

These presentation concerns are separate:

- Case `workspace.headerFields` declares labeled input pointers for the header.
  Other case workspace settings cover assignment, participant roles, milestones
  and feedback; inspect the schema for their exact shapes.
- Case `taskForms.<planItemKey>.presentation` selects a supported form layout and,
  for guided preparation, explicit steps. Reusable form presentation supplies
  defaults. See [Authored task layouts](task-definitions.md#authored-task-layouts).
- Task `presentation.viewer` selects a registered workspace capability.
  `presentation.layout` arranges supported schema-backed forms; it does not
  select a case's landing view.
- Document-generation `workspace.viewer: "typst-document-review"` and
  `workspace.visualReview.regions` opt into PDF inline review. The Typst template
  must contain matching region markers. See
  [Interactive Typst document review](document-generations.md#interactive-typst-document-review).
  This setting belongs to a generation definition, not the case workspace.

### Configured case main view

Set `workspace.mainView` on the case type. It is separate from task viewers and
form layouts. Supported examples (fragments of a case-type definition):

```json
{"workspace":{"mainView":{"kind":"OVERVIEW"}}}
```

```json
{"workspace":{"mainView":{"kind":"DOCUMENT","generationKey":"it-offer","fallback":"OVERVIEW"}}}
```

```json
{"workspace":{"mainView":{"kind":"TASK","taskFormKey":"inspection","fallback":"OVERVIEW"}}}
```

`DOCUMENT` requires `artifactHistory: true` and an existing generation definition
with `workspace.viewer: "typst-document-review"`. `generationKey` is a definition
reference, not a document ID or input pointer. The case opens its latest
non-cancelled case-owned generation with a saved revision from authorized history.
It does not select an unrelated newer artifact. Before one exists, the overview is
shown. Completed/exported revisions remain available in read-only form.

`TASK` binds to a key in this case's `taskForms`. The case opens exactly one
unsubmitted active task with that form key. No match or multiple matches fall back to
the overview so the person can choose explicitly. `OVERVIEW` has no resource binding.
The only supported `fallback` is `OVERVIEW`; omission has that same behavior.
Omitting `mainView` preserves the existing overview. Unknown kinds, conflicting
bindings, missing targets and invalid capabilities fail validation. `mozaik validate`
runs the tenant's own validation, so an older tenant runtime reports a setting it does
not support even when the kit is newer.

Choose the default for the business activity, not the artifact format alone. An
offer case may benefit from document review; an investigation, service request or
coordination case may need evidence, forms or parallel tasks. Documents remain
supporting material when they are not the work itself. Do not use saved document
[views](views.md) as a case layout registry; they have separate query semantics.

Opening a case applies its pinned default; opening a task uses that task's configured
workspace. Never infer resource bindings from case titles, task names, agent roles,
prose or the most recent blocker. Never reopen a completed workflow just to make an
editor available.

### Authoring procedure

1. Inspect the manifests, case definition and referenced tasks, forms, generations
   and templates. Establish with `mozaik validate` what the tenant supports.
2. State the desired case default, the resource it should show, the no-resource
   fallback and explicit navigation into other workspaces. Reuse the user's
   stated intent; ask only for consequential missing business choices.
3. Author supported header fields, task layouts and viewer bindings in their
   owning definitions. For PDF review, author both allowed region bindings
   and matching template markers. Protect calculated fields. Keep save, document
   approval, task completion and customer acceptance separate.
4. If the tenant lacks the requested main-view support, record the intent in the
   package's design notes and report the platform gap. Do not invent parameters or
   claim the landing view was configured.
5. Report source changes, validation and runtime checks separately. Existing cases
   retain their pinned definitions. Package editing does not authorize activation of
   a version or migration of existing cases.

Validation checks view identities, resource bindings and fallback combinations; it
does not show that a case opens the intended workspace. After activating on a test
tenant, open a document-centered case and an unrelated form/decision case, including
no document, multiple open tasks, read-only history and a user with restricted access.

### Business stages, dispatch and response follow-up

Keep business progress in the case. `businessLifecycle` binds a `stageVariable`,
`initialStage`, and `stages` (each with `key`, `label`, optional `tone`, `terminal`
and `taskFormKeys`). An active configured task form selects its stage (the first stage, in declared
order, whose `taskFormKeys` holds an active task's form); otherwise the stage variable
applies. The lifecycle reads only the case type's `variables` defaults and what completed
**case tasks** wrote (their form `outputBindings`, `dateBindings` and outcome `variables`):
a start form's `inputDateBindings` and a process task's `flowable:out` are not visible to it. `engineStages` may map native
terminal states such as `TERMINATED` to an authored terminal business stage.
Form `variables` and decision outcome `variables` set stages without parsing labels.
Undeclared stage values or task forms fail package validation.

Optional `sentAtVariable`, `recipientVariable`, `responseDueAtVariable` and
`lastReminderAtVariable` expose the corresponding recorded case values. Every binding
reads the case's current variables, whatever set them: initial `variables`, task
completions, `inputDateBindings`, or a process or decision task's `flowable:out`
(a process that returns a new stage moves the business stage). Only text, number,
boolean and date values bind; structured values do not.
Case business data has no date type, so `response_due_at` is the one date of your own a CASE
view can filter with relative dates. That makes it the way to list cases by a business date
("contracts ending in the next 6 months", "leases ending within 3 months"): take the date from the start form
(`inputDateBindings`) or a first case task (`dateBindings`, offset `P0D`), name that variable as
`responseDueAtVariable`, and filter the view on `response_due_at` with
`{"kind": "relativeDate", "offset": "P0D"}` to `{"kind": "relativeDate", "offset": "P6M"}`. Label
the column for the business ("Contract ends"); the field keeps its name.
`followUpTaskFormKey` identifies the real workflow follow-up task; it does not
create one. The header reads this projection. CASE views support `business_stage`,
`business_stage_label`, `sent_at`, `recipient`, `response_due_at`, `last_reminder_at`
and `follow_up_status` (`NONE`, `WAITING`, `DUE`). Indexing is asynchronous.

A form's `dateBindings` maps variable names to `{sourcePointer?, offset}`. The
source is a date-time or a date (`2027-03-31`, the start of that day in the tenant's
time zone) in the submitted input. **A missing or empty source uses the submission time
instead**, so an optional date (a deadline only some letters have) still yields a date: "now
minus 7 days" sorts first in a due-date view. Record whether the source was given (an indexed
boolean) and filter on it. `offset` is a signed ISO-8601 calendar period or duration,
at most 3660 days either way: `P7D`, `P1M` (a calendar month), `PT4H`, and `-P30D`
for 30 days *before* the source. Offsets are calendar time: no business calendar applies, so
"5 working days before" cannot be computed. Example:
`"responseDue":{"sourcePointer":"/sentAt","offset":"P7D"}`.

Dates can also be computed when the case starts: the type's `inputDateBindings`
(same shape, needs `inputFormRef`) reads the start form. A reminder a month before a
certificate expires:

```json
"inputFormRef": "certificate-intake",
"inputDateBindings": {
  "renewalReminderAt": { "sourcePointer": "/expiresOn", "offset": "-P30D" }
}
```

Store actual dispatch separately from PDF generation. A standard CMMN
`timerEventListener` may use `${responseDue}`; its variable must be declared in
initial variables, task form date bindings or `inputDateBindings` (a timer
expression is a single named variable, not `${input.x}`). Use an explicit sentry to create a human
follow-up and an exit sentry to cancel it on client decision. Repeated follow-up
cycles need a fresh due date after each recorded contact.

Due CMMN timers are handled eventually, within a few minutes, not to the second.
They create configured tasks and never send customer messages themselves.

For a decision requiring the exact artifact from a previous step, set
`reviewArtifacts: true` and `requirePriorSnapshotOutcome` to that prior outcome.
The earlier outcome must use `snapshot: true`. The generation ID, revision,
artifact file ID and file version must all match. Recording a decision remains
separate from document approval. Terminal outcomes can record a snapshot and
lock the case. Preserve evidence and cancellation history; cancelled follow-ups
must not look like completed customer contacts.

Generated PDFs can declare `rendering.documentTypeKey` in the
[document generation](document-generations.md#rendering-with-typst); the PDF then gets
that document type when it is created.

Action approval requirements are described in [Configurable action approvals](../how-to/approvals.md).
Keep internal document approval distinct from dispatch and client acceptance.

## Business data

Case types may declare public scalar `businessData.schema` properties and explicit
`businessData.indexedFields`. Start with a closed object schema (`type: object`,
`additionalProperties: false`); string, number, integer and boolean fields are
optional and can be set incrementally. The workflow action `platform.case.updateData`
writes a partial `values` object using `caseId` and `expectedRevision`, returning the
new revision. The case workspace shows the revisioned values. Indexed fields are
available to saved case views as `caseData:<case-type-key>:<TEXT|NUMBER|BOOLEAN>:<field-key>`.
Keep confidential material in protected case inputs or documents, not public
business summary fields. Model changes do not rewrite existing cases.

## Case Map authoring (v1)

A case map is an optional presentation resource showing the case's stages, activities
and their connections. It does not change CMMN, BPMN or agent-graph execution.

Store it as `resources/case-maps/<case-key>.case-map.json` in the module and reference
it from the case type's `workspace.caseMap.resource`. The file follows
[case-map.schema.json](../../contracts/schema/case-map.schema.json):
`schemaVersion: 1`, `caseTypeKey`, stable stage and activity IDs, explicit
CMMN/BPMN/LANGGRAPH/CASE bindings, typed connections, and optional geometry. Runtime
status, users, findings and answers are never stored in this file. Composition copies
the resource into the case's immutable definition snapshot.

Without an authored map, the platform generates one from declared structure: CMMN
containment and entry criteria ,
declared CMMN process references into BPMN definitions, and the preparation graphs of
generations started by known document-generation actions. Only stages directly owning
work become business columns. These rules use declared IDs and containment, never
labels or time order. Unresolved bindings are reported as diagnostics; a malformed
authored map is never presented as valid. Business-specific titles come from the
package: CMMN/BPMN element names and agent-graph names supply the generated labels.

### Business-stage matrix and nested groups

The optional `layoutMode: "stage-lanes"` shows stages as business columns, with human,
AI and other activities in one dependency-ordered flow per stage. Maps that omit
`layoutMode` keep the original layout.

A map may define `groups`, each with a stable `id`, `label`, `stageId` and `kind`
(`graph` or `process`), plus optional `parentActivityId` and `collapsed`. An
activity's optional `groupId` must resolve to a group in that activity's stage. Group
stage references and any parent activity reference must resolve. Keep source bindings
on the individual activities; the group is presentation metadata, not an execution
identity. Authored geometry is kept as written; check newly authored positions in both
collapsed and expanded states, since arbitrary placement is not guaranteed to route
cleanly.

In the running case, the map overlays recorded execution: solid connectors are
evidenced handoffs, dashed connectors are modelled dependencies, and work without a
confirmed relationship appears under **Unlinked work**. Missing evidence is shown as
unknown, never inferred from names or timestamps.

## Connects to

- [Forms](forms.md) — `inputFormRef` and `taskForms.<key>.formRef` reuse forms.
- [Task definitions](task-definitions.md) — `taskForms.<key>.taskDefinitionRef` reuses a task definition's form, outcomes and SLA.
- [Document generations](document-generations.md) — `workspace.mainView.generationKey` uses a generation.
- [BPMN definitions](bpmn-definitions.md) — CMMN process tasks start processes.
- [Agents](agents.md) — outcome `approvalRequirements.reviews[].agentKeys` names agent reviewers; agents can be bound to a case type by `caseTypeKey`.
- [Services](services.md) — a service with `execution.kind: "CASE"` starts this case type by `caseTypeKey`.
- [Schedules](schedules.md) — `platform.case.start`, `platform.case.startForEach` (one case per matching record) and `platform.case.checkServiceLevels` run on a schedule.
- [Views](views.md) — CASE views filter SLA, business-stage and indexed business-data fields.
- [Document types](document-types.md) — generated PDFs get a document type through the generation's `rendering.documentTypeKey`.
