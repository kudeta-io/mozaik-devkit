---
title: "Task definitions"
description: "A task definition describes work assigned to a person, group, queue or agent."
---

**Concept key:** `taskDefinitions`. **Source:** a directory selected by `definitions.taskDefinitions`.

A task definition describes work assigned to a person, group, queue or agent. Use it for an invoice review, a classification exception or a follow-up requiring a clear completion contract. Do not use it to model the whole process: the BPMN process, case or routing decision that creates the task owns the sequence of work.

The definition specifies type, assignment, presentation, optional form, outcomes and notification/SLA behavior. A BPMN user-task binding, a case task form (`taskDefinitionRef`), a routing decision or an SLA escalation references its key. Agent-task assignment and execution policy are separate: assigning a specialist does not automatically authorize an unattended write.

**Example file:** `src/task-definitions/example.json`.

**Example schema:** [taskDefinitions-taskDefinitions.schema.json](../../contracts/schema/definitions/taskDefinitions-taskDefinitions.schema.json).

```json
{
  "key": "office.review-invoice",
  "label": "Review invoice",
  "type": "human",
  "assignment": {
    "candidateGroupKeys": [
      "office.reviewers"
    ]
  },
  "completion": {
    "outcomes": [
      {
        "key": "confirm",
        "label": "Confirm"
      },
      {
        "key": "return",
        "label": "Return for correction",
        "requiresComment": true
      }
    ]
  }
}
```

**Complete example packages:** [review-package](../../examples/review-package/package-manifest.json), [invoice-routing-package](../../examples/invoice-routing-package/package-manifest.json), [purchase-request-package](../../examples/purchase-request-package/package-manifest.json).

**Keep the boundary clear.** A task definition is not a live task, and completing an arbitrary task cannot substitute for a document-review or question owner’s operation. Human approval, agent review and client acceptance are different outcomes.

Full contract: [taskDefinitions schema](../../contracts/schema/modules/task-definitions.schema.json).

## Fields

- `type`: `human`, `agent` or `system`.
- `assignment`: who receives the task: `assigneeUserId`, `assigneeGroupKey`, `assigneeQueueKey`, `assigneeAgentKey`, `assigneePrincipalKey`, or the candidates `candidateGroupKey` / `candidateGroupKeys` who may claim it. It is the fallback for process tasks: the process's own assignee wins (see [Assigning a user task from process data](bpmn-definitions.md#assigning-a-user-task-from-process-data)).
- `subject`: what a process task is about, shown with the task: `objectType` (`FILE`, `CASE`, `DOSSIER`, ...), `objectId` and `objectLabel`. `objectId` and `objectLabel` accept `${variables.<name>}` and `${businessKey}`, so `"objectLabel": "Onboarding of ${variables.newHireName}"` names the person on every task of that definition. A task of a process started by a case belongs to that case: without a subject the case is its subject, and with one (a document, say) the task is about that object and still listed with the case (`list_case_tasks`, `await_case`, `get_execution`). A case plan's human task always belongs to its case; its `objectLabel` is rendered from the variables the case started with (the case type's `variables`, the bound start-form values, `input`, `caseId`), and is the case title when the template has no value. `relatedObjects` names further records the task is about, each with `objectId`, and optionally `objectType` (default `FILE`), `objectLabel` and `relation`; an entry whose `objectId` renders empty is left out. The `document-duplicate-review` viewer compares the subject with the first related document. Only `subject.objectId`, `subject.objectLabel`, the same two fields of `subject.relatedObjects` and `chat.message` are templates: validation refuses `${...}` in any other field (`label`, `category`, outcome labels, `notification` texts, ...), which would otherwise be shown literally on every task. The task's title, which digests and Explorer show, is always the definition's `label`.
- `presentation`: `viewer` selects a registered task workspace (for example `generic-task`, `document-task`, `workflow-approval`); the document viewers (`document-task`, `document-metadata-review`) need `subject.objectId`, usually `${variables.fileId}` with `objectType` `FILE`; `layout` arranges a schema-backed form (see [Authored task layouts](#authored-task-layouts)).
- `form` or `formRef`: the input collected on completion; use one, never both. `formRef` names a [form](forms.md).
- `completion.outcomes`: the outcomes a person may choose, with optional `requiresComment`, `tone`, `variables` and an extra input `schema`. The outcome's `schema` is checked against the submitted form input together with the form schema (`OUTCOME_SCHEMA_INVALID` when it fails), so `{"required": ["payoutAmount"]}` on a payout outcome refuses a payout without an amount. The outcome's `variables` win over the form's `outputBindings`: a rejection with `"variables": {"payoutAmount": 0}` records 0 whatever was typed. The same holds for case tasks.
- `notificationPolicyKey`: the [notification policy](notification-policy.md) that decides which task events (created, assigned) notify which recipients. An inline `notification` object on the task definition takes precedence over the referenced policy.
- `chat`: offers the task on a messaging channel through a chat policy of the notification policy module; `mode: "notify"` sends a link, `mode: "answer"` also lets the person choose the outcome in the chat.
- `sla`: deadlines, reminders and escalation (see [below](#deadlines-reminders-and-escalation)).
- `approval`: several-person or four-eyes decisions (see [below](#approvals-by-several-people)).
- `agentExecution`: whether an agent may work the task. `eligible` and `automatic` must both be `true` for an agent-assigned task to start an agent run on its own; with `automatic` `false` a person starts it from the task, the run reads with that person's access and its result waits for their decision; `agentKeys` lists the [agents](agents.md) allowed to work it; `serviceActorUserId` is the tenant service user the run acts as; `completionOutcome` is the outcome recorded when the agent finishes; `requiredOutputTypes` (`FILE`, `DOSSIER`, `TASK`) and `requiredSuccessfulToolKeys` must be satisfied before the agent may complete the task. A failed or merely proposed tool call does not count.
- A task definition has no `workflowBindings` (validation refuses it): bind a BPMN user task on the [BPMN definition](bpmn-definitions.md) (`bindings.userTasks`).

## Tasks and human work

Task definitions have a stable key, label and type. Configure assignment,
presentation, actions and completion behavior only with supported fields.

For a BPMN user task, add or preserve the BPMN definition's binding from the actual BPMN
element ID to the task definition key. Keep the human-visible label meaningful and
identify who may act, what they review and what outcome advances the process.
Do not infer assignment from a label or treat an AI reviewer as a human approver.

Groups and people belong to the tenant's organization, not to the package: assign tasks
to group keys, and list the groups the package needs in its
[organization seeds](organization-seeds.md) so `mozaik seed` can create the ones the
tenant lacks. The review warns about a key the tenant does not have; that never blocks
activation. Business-role definitions do not prove a live tenant member has that role.
Never seed administrators or copy personal IDs from another tenant or a showcase.

Use existing supported viewers and action types. Distinguish task completion,
document approval and external customer acceptance. Validate the package with
`mozaik validate`, then report that actual assignment/permissions and external effects
require tenant readiness and runtime checks. The kit example intentionally has no
production assignment policy.

### Deadlines, reminders and escalation

A task definition's `sla` gives each task created from it a deadline. It applies
only when `durationMinutes` is set. `baseEvent` says when the clock starts: `CREATED`
(default) at creation, `ASSIGNED` at the first assignment, `CLAIMED` at the first claim of
a group or queue task (a task assigned to one user or agent counts from that assignment),
`STARTED` when work first starts (the task's start action, status `IN_PROGRESS`).
Until then the task has no deadline; a later reassignment, unclaim, claim or start does
not restart the clock. `businessCalendarKey` counts business minutes of a
[business calendar](business-calendars.md) in `timezone` (default UTC). The task gets
`dueAt`, `warningAt` (`dueAt` minus `warningBeforeMinutes`) and `escalationAt` (`dueAt`
plus `escalationAfterMinutes`). A task read through the API or `get_task_context` shows
them with `slaStatus` under `task.sla` (for example `task.sla.dueAt`); the task itself has
no top-level `dueAt`. TASK views expose them as `due_at` and `sla_status`.

The platform re-evaluates open tasks about every minute and moves `slaStatus`
through `ON_TRACK`, `WARNING`, `BREACHED` and `ESCALATED`. Each change is audited
and notifies the task's claimer, its assigned user and its reporter in the app.
Members of an assigned group or queue are not notified individually. A TASK view
lists late work with a filter such as `{"field": "sla_status", "op": "eq", "value": "BREACHED"}`
(see [Views](views.md)); reuse an existing overdue-tasks view when the package has one.

`pauseWhileWaiting` defaults to `true`, for an inline `sla` as for a referenced SLA
policy; set it to `false` to keep the clock's effects running while a task waits. With
it, a task in status `WAITING` (for example waiting on an
answer) gets `slaStatus` `PAUSED`: no warning, breach or escalation fires while it waits
(a `REMINDER` without `on` still repeats; give it `on` to stop that). When it leaves `WAITING`, the status follows its dates again. Pausing does not
move the deadline: `dueAt` stays where it was, so a task that waited past it is
`BREACHED` as soon as it resumes.

`sla.actions` adds behavior:

| `type` | Fires | Effect |
| --- | --- | --- |
| `REMINDER` | on the `on` status (any status if omitted), again every `repeatEveryMinutes` | In-app reminder to the same recipients. |
| `CREATE_ESCALATION_TASK` | on `ESCALATED` | New task (`title`, `instructions`, `assigneeType`, `assigneeGroupKey`, ...) of type `SLA_ESCALATION`. It is cancelled when the late task is completed, rejected or cancelled; it stays open if that task expires or fails. |
| `REASSIGN` | on `ESCALATED` | Moves the task to `assigneeType` and its target. |
| `EXPIRE` | on `ESCALATED` | Marks the task expired. |
| `WORKFLOW_ACTION` | on `ESCALATED` | Queues the `workflowActionKey` with `input`, for the late task's process (`processKey`, `bpmnElementId` and `businessKey` default to the task's). |

In a `WORKFLOW_ACTION`, `processKey`, `bpmnElementId`, `businessKey`, `idempotencyKey`
and the top-level `input` strings render `${task.<field>}` from the late task (`id`,
`taskKey`, `title`, `businessKey`, `taskDefinitionKey`, `objectType`, `objectId`,
`workflowProcessKey`, `workflowProcessInstanceId`, `workflowTaskId`, `workflowTaskKey`,
`slaStatus`); an action whose key renders empty is skipped. Validation refuses `${...}`
anywhere else in `sla`, and any other placeholder.

To tell a team about late work, escalate to a task assigned to that team's group:

```json
{
  "sla": {
    "durationMinutes": 4320,
    "warningBeforeMinutes": 1440,
    "escalationAfterMinutes": 60,
    "actions": [
      { "type": "REMINDER", "on": "BREACHED", "repeatEveryMinutes": 1440 },
      { "type": "CREATE_ESCALATION_TASK", "title": "Overdue approval", "assigneeType": "GROUP", "assigneeGroupKey": "operations" }
    ]
  }
}
```

Case tasks bound through `taskDefinitionRef` keep the definition's `sla` in their
pinned snapshot; existing tasks keep the deadlines they were created with. Case-level
budgets (`serviceLevels` on a [case type](case-types.md)) are a separate mechanism
checked by a [schedule](schedules.md). Their reminders are in-app notifications; with
the tenant's SMTP server set, an unread one is e-mailed as a follow-up (see
[Notification policy](notification-policy.md)). Neither sends chat messages. For a
periodic list of open work to a team, use the `platform.notification.digest` action on a
[schedule](schedules.md).

### Approvals by several people

To require that a decision is taken by people other than the requester, or by more
than one person, declare `approval` on the task definition. Do not build it in the
process: no counters, loops, or user ID checks in BPMN or CMMN.

```json
{
  "key": "approve-bank-change",
  "label": "Approve bank detail change",
  "type": "human",
  "assignment": { "candidateGroupKeys": ["operations"] },
  "completion": { "outcomes": [
    { "key": "approve", "label": "Approve" },
    { "key": "reject", "label": "Reject" }
  ] },
  "approval": { "required": 2, "approveOutcome": "approve", "excludes": ["requester"] }
}
```

The task completes with `approveOutcome` only once `required` different people have
chosen it (default 1). Any other outcome, such as a rejection, completes the task at
once. Each person decides once: repeating the same decision is ignored, changing it is
rejected (`TASK_APPROVAL_ALREADY_DECIDED`). With `excludes: ["requester"]`, the person
who started the case or process cannot decide at all, with any outcome, a rejection
included (`TASK_APPROVAL_REQUESTER_EXCLUDED`); "completes at once" applies to the other
deciders.
The platform records that person when the case or process starts; form input cannot
change it. A process started by a case's CMMN process task does not receive it on its own: map
it in, `<flowable:in source="actorUserId" target="actorUserId"/>` on the `processTask`, or
every decision on its tasks is refused with `TASK_APPROVAL_REQUESTER_UNKNOWN`.

After an approval that is not yet enough, the task returns to its group unclaimed, so
the next approver can claim it. The case or process sees a single completion with the
final outcome; bind outcome effects as usual. Each decision is audited
(`TASK_APPROVAL_RECORDED`). It applies to case tasks bound with `taskDefinitionRef`
and to tasks a process creates. Offer the task to a group with at least `required`
members other than the requester, or it can never complete. In a case, the group comes
from the CMMN `humanTask` (`flowable:candidateGroups`), not from the task definition's
`assignment`; validation rejects an approval task without one, since an assignee such
as `${actorUserId}` is the requester.

Four-eyes is `"required": 1, "excludes": ["requester"]`. `excludes` knows only the
requester. To also exclude whoever did an earlier step (the handler who proposed the payout,
not only who opened the case), add `"fourEyes": {"enabled": true, "disallowSameUserAs": ["proposerUserId"]}`,
naming a process variable that holds that user's id; it is enforced on process tasks too
(`TASK_FOUR_EYES_POLICY_VIOLATION`) and blocks **every** outcome for that person, a
"send back" included. Capture the id when the step completes: `completedByUserId` is
overwritten by every later task, so copy it at once into its own variable. A process has no
assignment step, but an action's `<mozaik:result>` can read the action's own input, so pass the
id through the next action and map it back:

```xml
<serviceTask id="recordInspection" name="Record the inspection">
  <extensionElements>
    <mozaik:action key="platform.case.updateData" completion="async">
      <mozaik:input>{"caseId": "${variables.caseId}", "expectedRevision": "${variables.dataRevision}",
        "values": {"inspectedBy": "${variables.completedByUserId}"}}</mozaik:input>
      <mozaik:result>{"dataRevision": "${result.revision}", "caretakerUserId": "${input.values.inspectedBy}"}</mozaik:result>
    </mozaik:action>
  </extensionElements>
</serviceTask>
```

The `disallowSameUserAs` variables are read when the task is completed, not when it was
created. A value an asynchronous step sets after the earlier task completes is only
checked once that step has run, so set it as early as the process allows.

Tenant owners and administrators may complete a task assigned to someone else; each
such completion is audited as an override (`TASK_ADMIN_OVERRIDE`,
`CASE_TASK_ADMIN_OVERRIDE`). It never bypasses approval, requester exclusion or
four-eyes: those rules apply to the administrator as to anyone.

A tenant that wants separation of duties without that exception turns it off in its
[authorization](authorization.md#task-operator-override) index with
`"tasks": {"operatorOverride": false}`. Tenant operators (owners, tenant administrators and
organization managers) then complete, start, update, delegate, release or cancel a task,
generic or case, only when it is theirs (assigned to them, claimed by them, or offered to a group or
queue they belong to), and claim only group or queue tasks they belong to, never over another
member's claim. Anyone else's task is refused as for any member (`TASK_ACTION_ASSIGNEE_REQUIRED`,
`TASK_ACCESS_DENIED`, or a 403 on a case task). They still see every task, reopen tasks and
reassign one to someone else, but not to themselves, a group or queue they are in, or nobody.
The default is on.

Not yet supported: approvers from different groups ("one from compliance and one from
operations"), a count that depends on case data, and showing the approvals so far in
the task view. Report these as platform gaps when a request needs them. Approval
requirements on document actions (agent reviews, overrides) are a different mechanism:
see [Configurable action approvals](../how-to/approvals.md).

### Structured human questions

A workflow that needs a person to answer strict questions creates a question task with
the `platform.questions.ask` action; the platform presents it with its own questions
viewer. The action, the question-set format and the document-review recheck loop are
described in [BPMN definitions](bpmn-definitions.md#structured-human-questions) and
[Structured human questions](../how-to/human-questions.md).

### Authored task layouts

A task layout does not select a case's landing view; for that, see
[Case types](case-types.md#configured-case-main-view).

A viewer selects a capability; a layout arranges that capability. Schema-backed
forms support `task` (existing behavior), `focused-workbench`, and
`guided-preparation`. Case `taskForms` also support `case-workspace`.
`document-split` remains the existing document/metadata layout. Guided preparation
is not available for decision forms; use a workbench for those.

Set `presentation.layout` on a task definition, a reusable form, or a case task
form. Reusable form presentation is copied during composition; explicit owner
presentation properties override its defaults. Omission preserves existing UI.
Case tasks resolve presentation from their immutable case configuration, not the
currently active configuration. Existing cases are not migrated when a new version
is activated.

Guided preparation defaults to form fields, case source selection, and review.
To author grouping, order, labels and instructions explicitly:

```json
{
  "presentation": {
    "layout": "guided-preparation",
    "steps": [
      {"key":"request","label":"Client request","kind":"fields","fields":["/request"]},
      {"key":"sources","label":"Source documents","kind":"sources","instructions":"Select the documents to include in this preparation."},
      {"key":"review","label":"Review and submit","kind":"review"}
    ]
  }
}
```

Step keys must be unique. Field pointers reference top-level properties of the
resolved object form (with JSON Pointer escaping); every property must appear
exactly once. Case tasks need exactly one source step. Ordinary form tasks cannot
have source steps. Review appears exactly once and last. Custom steps require
`guided-preparation`. Package validation rejects unsupported combinations before
activation. Navigation between steps does not save or complete work. Draft,
completion, outcomes, authorization, schema validation, source requirements and
revision checks remain owned by the task services.

The interactive PDF review task of a document generation is configured on the
generation, not here: see
[Document generations](document-generations.md#interactive-typst-document-review).

### Reusing tasks inside cases

A case's `taskForms` map binds the engine's local form key to reusable authoring
objects. Prefer `taskDefinitionRef` for new case tasks:

```json
{
  "taskDefinitionRef": "client-response",
  "outcomes": {
    "accept": { "variables": { "offerStage": "accepted" } }
  }
}
```

The referenced task definition must be `human` and have a schema-backed `form`
or `formRef`. Its form and `completion.outcomes` (keys, labels and input schemas)
are reused. The case binding contains case-specific outcome effects, source/review
requirements, variable/date bindings and optional case presentation overrides.
Outcome labels and schemas belong in the task definition; an unknown outcome
binding is rejected. Inline `schema` and direct `formRef` remain supported for
existing packages, but cannot be combined with `taskDefinitionRef`.

A case task takes its decision inside the submitted input: `{"input": {"outcome":
"reject", "comment": "Missing invoice"}}`. A top-level `outcome` or `comment` is
refused for case tasks. An outcome's `requiresComment` therefore needs a top-level
`comment` field in the task's form; validation rejects one without it. Likewise a
decision task whose form is closed (`additionalProperties: false`) must declare the
`outcome` field (or the field its `outcomePointer` names); validation rejects one
that does not, since such a task could never be completed.
A BPMN user task, by contrast, takes the outcome beside the input.

```json
"schema": {
  "type": "object",
  "additionalProperties": false,
  "required": ["outcome"],
  "properties": {
    "outcome": { "type": "string", "enum": ["confirmed", "not-relevant"] },
    "note": { "type": "string" }
  }
}
```

Resolution copies the shared definition and form into the case's immutable
configuration. Task records refer to that definition and retain its snapshot;
a later activation does not replace the definition on existing cases or tasks.
The case engine still owns task creation, assignment and completion. Reusing a
task does not transfer those responsibilities to the generic task lifecycle.
A task viewer or layout does not configure the case's main view. Preserve explicit
resource bindings, return context and the distinction between document approval
and task completion.

## Connects to

- [BPMN definitions](bpmn-definitions.md) — `bindings.userTasks[].taskDefinitionKey` binds a process user task to this definition.
- [Case types](case-types.md) — case `taskForms.<key>.taskDefinitionRef` reuses the definition's form and outcomes.
- [Decisions](decisions.md) — document-routing decisions return a `taskDefinitionKey` to create.
- [Intake profiles](intake-profiles.md) — routing `allowedTaskDefinitionKeys` and `fallbackTaskDefinitionKey` list the templates routing may use.
- [Forms](forms.md) — `formRef` reuses a form as the task's input.
- [Notification policy](notification-policy.md) — `notificationPolicyKey` selects the event policy; `chat.policy` selects a chat policy.
- [Business calendars](business-calendars.md) — `sla.businessCalendarKey` counts deadlines in business time.
- [Agents](agents.md) — `assignment.assigneeAgentKey` and `agentExecution.agentKeys` name the agents that may work the task.
- [Organization seeds](organization-seeds.md) — group keys in `assignment` and SLA actions name the tenant's groups.
- [Lists](lists.md) — `completion.outcomesListId` and form field `listId` take values from a list.
- [Views](views.md) — TASK views filter tasks by SLA status and definition.
- [Apps](apps.md) — an app's `tasks` and `taskUpdates` permissions name task definitions.
