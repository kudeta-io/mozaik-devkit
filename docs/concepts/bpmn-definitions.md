---
title: "BPMN definitions"
description: "A BPMN definition registers an executable process resource and its bindings."
---

**Concept key:** `bpmnDefinitions`. **Source:** a directory selected by `definitions.bpmnDefinitions`.

A BPMN definition registers an executable process resource and its bindings. Use it when service actions, asynchronous work, decisions and human waits must follow a durable workflow. Do not use it for a tracked business situation with stages, evidence and parallel human work: that is a [case type](case-types.md), which can call processes.

The descriptor key identifies the configured definition; `processKey` must match the process ID inside the referenced XML. Bind workflow user tasks to declared task definitions and use actual registered action keys in Mozaik extensions. The example assumes a companion `invoice-review.bpmn20.xml` resource implementing that process.

**Example file:** `src/bpmn-definitions/example.json`.

**Example schema:** [bpmnDefinitions-definitions.schema.json](../../contracts/schema/definitions/bpmnDefinitions-definitions.schema.json).

```json
{
  "key": "office.invoice-review",
  "name": "Invoice review",
  "processKey": "office.invoice-review",
  "version": "1.0.0",
  "resource": "resources/office/bpmn/invoice-review.bpmn20.xml",
  "deployment": {
    "enabled": true,
    "engine": "flowable"
  },
  "bindings": {
    "userTasks": [
      {
        "bpmnElementId": "reviewInvoice",
        "taskDefinitionKey": "office.review-invoice"
      }
    ]
  }
}
```

**Complete example package:** [review-package](../../examples/review-package/package-manifest.json).

**Keep the boundary clear.** A JSON descriptor alone does not implement the process. Do not invent service-task implementations or action names, infer business logic from diagram labels, or treat a queued asynchronous action as complete.

Full contract: [bpmnDefinitions schema](../../contracts/schema/modules/bpmn-definitions.schema.json).

## Fields

- `key`: the configuration identity of the definition.
- `processKey`: the process ID inside the BPMN XML; other definitions reference the process by this key.
- `resource`: the BPMN XML file, relative to the module root (the directory holding the module's `manifest.json`), for example `resources/bpmn/review.bpmn20.xml`. A decision `resource` resolves from the decisions directory instead.
- `deployment`: `enabled` and the `engine` (`flowable`).
- `bindings.userTasks`: pairs of an XML `bpmnElementId` and the `taskDefinitionKey` of the [task definition](task-definitions.md) that task uses.
- `inputFormRef`: the [form](forms.md) that collects the process's start input.

## Business workflows

Start with the business outcome, participants, inputs, outputs and explicit approval
points. Inspect the existing configuration and choose only the concepts needed.

For an executable process, use a `bpmnDefinitions` item and its module-local BPMN XML.
The descriptor's `key` is the configuration identity; `processKey` identifies the XML
process. Bind human user tasks through `bindings.userTasks` to declared task definition
keys, using actual XML element IDs. Preserve Mozaik extension elements when changing the
diagram. Do not make up service-task implementations or platform action names. Reuse
supported ones evidenced in this package; ask for implementation details if support is
unknown.

Cases orchestrate stages, human activities, milestones and process tasks; trace static
CMMN process references to BPMN definitions and do not assume dynamic bindings work
(see [Case types](case-types.md)). [Services](services.md) expose entry points into
configured cases and processes. Generated documents run a process named by the
generation's `processKey`; its preparation, review and rendering steps are described in
[Document generations](document-generations.md). AI review, operator approval and
customer acceptance are distinct steps. Do not replace one with another.

A service task calls a platform action through a `<mozaik:action key="...">` extension
with an `<mozaik:input>` JSON binding. Every action is queued, even one the catalog marks
`SYNC`: the service task only sends the request. Set `completion="async"` on the action so the
process waits at the task until the action has finished, then continues:

```xml
<serviceTask id="decide" name="Is a partner needed?">
  <extensionElements>
    <mozaik:action key="platform.decision.evaluate" completion="async">
      <mozaik:input>{"decisionKey": "onboarding.partner-approval", "variables": {"country": "${variables.country}"}}</mozaik:input>
      <mozaik:result>{"partnerRequired": "${result.partnerRequired}"}</mozaik:result>
    </mozaik:action>
  </extensionElements>
</serviceTask>
```

Each key of the `<mozaik:result>` binding becomes a process variable; without a binding the
process gets `result`, `actionKey` and `workflowActionRequestId`.

**Template expressions.** The two bindings see different things:

| Binding | Can read |
| --- | --- |
| `<mozaik:input>` | `variables` (the process variables), `businessKey`, `bpmnElementId`, `actionKey` |
| `<mozaik:result>`, `<mozaik:failure>` | `result` (the action's output), `input` (what was sent), `error`, `actionRequest` |

So `${variables.x}` inside `<mozaik:result>` is always empty: use `${input.x}` for a value you
sent. A path is dotted, and a number picks a list item: `${result.hits.0.objectId}`. There is no
bracket syntax, so a map key that itself contains a dot, such as the namespaced term key
`base.property-manager` under `metadata`, cannot be read. A missing path renders as an empty
string, never an error. When the whole value is one `${...}`, it keeps its type (a number stays
a number, a map stays a map); text with an expression inside becomes a string. A `<mozaik:failure>` binding does the same for `error`. The
alternatives, `successMessage` (or `failureMessage`) on the action or `messageName` on the
binding, only send a message to the process's business key: the process then needs its own
message catch event to wait for it. A result binding without any of the three fails
`mozaik validate` with `bpmn.workflowAction.result.successMessage.missing`.

The keys inside `<mozaik:input>` (`decisionKey`, `agentKey`, `caseId`, ...) are not checked by
validation: a mistyped key validates and fails only when the action runs. Copy them from the
definitions they name.

**Task outcomes in the process.** Completing a user task bound to a task definition copies the
chosen outcome's `variables` into the process, together with `taskOutcome` (the outcome key),
`taskComment` and `completedByUserId`. A gateway branches on them:
`${decision == 'approved'}` or `${taskOutcome == 'approved'}`.

**Assigning a user task to a person.** A task definition's `assignment` names groups, queues
or a fixed user. To give a task to someone known only at run time, such as the person who
started the case, set `flowable:assignee` on the BPMN user task to one plain variable that
holds a user id or principal key: `<userTask id="placeOrder" flowable:assignee="${requesterUserId}"/>`
(see [variables from a case](case-types.md#variables-in-the-process)).

Some actions run only from a [schedule](schedules.md) and refuse any other caller:
`platform.case.start`, `platform.case.startForEach`, `platform.case.checkServiceLevels`
and `platform.dataset.runFeed`. A service task that calls one fails `mozaik validate` with
`bpmn.workflowAction.scheduleOnly`.

**Action contracts.** Each action's input and output are JSON Schemas: `inputSchema` and
`outputSchema` in the kit's `catalogs/workflow-actions.json` and in the tenant's
`list_workflow_actions` (authoritative for its platform version). They are published for the
actions authors use most: `platform.task.create`, `platform.notification.create` and `.send`,
`platform.integration.outbound`, `platform.search.query`, `platform.decision.evaluate`,
`platform.workflow.startProcess`, `platform.catalog.createRecord`, `platform.case.start`,
`platform.case.updateData`, `platform.dataset.runFeed`, `platform.agent.run`, the five
`platform.documentGeneration.*` actions, `platform.file.updateMetadata` and `platform.task.assign`,
`.update`, `.complete` and `.cancel`. An action
without them is not described yet: do not guess its fields. `platform.agent.run` is currently
refused when it runs from a process or a schedule (`ROUTED_WORKFLOW_CONVERSATION_UNQUALIFIED`):
do not build on it until the tenant's `list_workflow_actions` and a test run show it works. To call an external HTTP API, see
[Calling an external API from a process](integrations.md#calling-an-external-api-from-a-process).


**When an action fails.** A failed action is tried again, up to five attempts with a growing
delay, then opens an incident that an administrator can retry. A failure no retry can
change opens the incident at once, with the action's error: a refused input (an HTTP
`4xx` answer such as `400` or `422`; `404`, `408`, `409`, `423`, `425` and `429` are
still retried), denied access, or an endpoint whose origin the operator has not allowed.
Fix the input or the package, then retry the incident. `platform.integration.outbound`
only queues the call: a refused answer or an origin that is not allowed fails its
integration request and sends the binding's `failure` message (see
[integrations](integrations.md#failures-retries-and-the-request-log)).

A process notifies people with `platform.notification.create` or
`platform.notification.send`; see [Notifications from a process](#notifications-from-a-process).

Recurring starts belong to a [schedule](schedules.md), which can start a process with
`platform.workflow.startProcess`. A process cannot loop over search hits (the allowed
BPMN subset has no multi-instance activities or expression conditions): to start one
case per client or other record, use a schedule with
[`platform.case.startForEach`](schedules.md#starting-one-case-per-record). Keep the schedule cadence separate from case
service-level budgets and business workflow completion. Approval gates on business
actions are configured on the action, not modelled with loops in the process: see
[Configurable action approvals](../how-to/approvals.md).

**A loop that passes a service task again needs its own scope.** Each action request is keyed by
the process, the element, the action and the engine execution, and a sequence flow back to an
earlier element keeps the same execution: the second pass is taken for a replay of the first, so
the action does not run again and the process waits for good, without an incident. Put the
repeated steps (for example "search for the report, ask for it, search again") in an embedded
`subProcess` and loop around the sub-process, which gets a new execution on every pass. An action
that must repeat in place takes `iterationVariable="<variable>"` on `mozaik:action`, naming a
whole-number variable that changes on each pass. `mozaik validate` warns about a service task on a
loop in its own scope.

Use the kit's [purchase-request-package](../../examples/purchase-request-package/package-manifest.json) for a
complete case: a service, a case type with its start form, the CMMN plan, a BPMN process whose
task outcome drives a gateway, a task for the requester and `platform.case.updateData`.
`examples/review-package` shows the minimal descriptor, XML and task relationship. Validate the full package
with `mozaik validate` and report any tenant readiness or external execution still
untested.

### Notifications from a process

`platform.notification.create` (synchronous) and `platform.notification.send` (queued)
notify in the app. Input:

- the recipient: `userId` (or `actorUserId`) for one person, or `recipientGroupKey`, the key
  of a group, team or department of the tenant's organization, for its active members
  (through nested groups; service accounts and suspended members are left out). Give one or
  the other, never both. A group of more than 200 active members is refused: nobody is
  notified, so split the audience or assign a task to the group instead.
- `title` (required, at most 255 characters), `body`, `priority` (`LOW`, `NORMAL` or
  `HIGH`), `type`, `targetRoute` (an app route such as `/tasks/<id>`) and `dedupeKey`.
- `emailImmediately` (`send` only): also e-mail each recipient now, through the tenant's SMTP
  server ([notification policy](notification-policy.md#e-mail-settingsjson)). Without a
  server the e-mail is recorded `SKIPPED` and the in-app notification still goes out.

A notification with a `dedupeKey` is created once: a repeat returns the first one. A group
notification gives each member the key `<dedupeKey>:<userId>`; without a `dedupeKey` it uses
the action request, so a retried action never notifies a member twice. The output of a
group notification is `recipientGroupKey`, `recipientCount` and `notifications`
(`notificationId` and `userId` per member); for one person it is the notification.
A notification does not grant access to what its route shows, and the action does not
prove anyone read it.

`platform.notification.digest` (queued) sends a formatted list of open work, from a view or
a query read as each recipient, to a person or group; it is mostly run by a schedule (see
[Sending a digest of open work](schedules.md#sending-a-digest-of-open-work)). A process
cannot format a search result itself: `${variables.hits}` in an input renders a raw list.

### What BPMN the platform accepts

Every process must stay inside a fixed subset and match the BPMN 2.0 schema (every element
`id` unique in the file, even across sub-processes; `targetNamespace` on `<definitions>`).
`mozaik validate` runs the same checks as activation and reports anything else on the process
file before you push: `bpmn.unsupported` (`Unsupported BPMN: <reason>`) or `bpmn.schema.invalid`.
`mozaik validate --local` does not run these checks; only the tenant does.
Stay inside it:

- **Elements.** Start, end, intermediate catch and boundary events (message, timer,
  error, terminate), user, manual, receive and service tasks, sub-processes, call
  activities, exclusive, parallel and event-based gateways, sequence flows. No script
  tasks, listeners, delegate classes or expressions, multi-instance or other engine
  extensions. A service task has exactly one `<mozaik:action>`.
- **A boundary event on a service task needs `completion="async"`.** Without it the task
  queues its action and the process moves on in the same step, so a boundary timer,
  message or error on it never fires (`mozaik validate` warns with
  `bpmn.workflowAction.boundaryEvent.neverFires`). With `completion="async"` the task
  waits for its action, and an interrupting boundary timer takes the other path while the
  action is still running or in an incident. To bound the wait for a result message,
  put a timer next to the message catch events of an event-based gateway after the task.
- **Timers are literal ISO values** (`<timeDuration>P3D</timeDuration>`,
  `<timeDate>2027-01-31T08:00:00Z</timeDate>`). `${firstWorkingDay}` in a timer is
  refused. A deadline computed from a date the user enters belongs to a
  [case](case-types.md) (CMMN timers with `inputDateBindings` or task-form
  `dateBindings`, which accept offsets such as `-P30D`), not to a process.
- **No expressions in names or documentation.** A task `name` or `<documentation>`
  containing `${...}` is refused (`unsupported attribute name`, `expression outside a
  supported binding`). To show request data with a user task, set its task definition's
  `subject.objectLabel` (`"Purchase: ${variables.item}"`, see
  [task definitions](task-definitions.md)), or create the task with
  `platform.task.create`, whose `title` and `description` accept
  [input templates](#action-input-templates).
- **Conditions** (`conditionExpression` on sequence flows) use `${...}` over plain
  variable names: booleans, null, string and number literals, parentheses, `!`/`not`,
  `&&`/`and`, `||`/`or` and the comparisons `==`, `!=`, `<`, `<=`, `>`, `>=`. No
  property access (`${routing.group}`), method calls, indexing or ternaries: copy a
  nested value into its own variable first (a `<mozaik:result>` binding can).
- **Call activities** name the called process key literally or through one
  `${variable}`.

### Assigning a user task from process data

A process user task's assignee is taken, in this order, from:

1. process variables `assigneePrincipalKey`, `assigneeUserId`, `assigneeGroupKey` (or
   `candidateGroupKey`), `assigneeQueueKey`, `assigneeAgentKey`. These apply to **every**
   user task created while the variable is set, so use them only in processes with one
   human step, or clear them;
2. the task's own `flowable:assignee` (a user UUID or principal key) or
   `flowable:candidateGroups` (a group key), each either literal or exactly one
   `${variable}` with a plain name: `flowable:assignee="${managerUserId}"`;
3. the bound [task definition](task-definitions.md)'s `assignment`.

So "the manager named in the request approves" is a start-form choice whose values are
the managers' user ids (an `enum`; forms have no free person picker, so people see the ids;
`mozaik members` prints them), bound into a variable, and `flowable:assignee="${manager}"`
on that task: one task definition, no gateway per manager. Adding a manager changes the
choice list, not the process. An assignee the directory does not know falls back to the
task's candidate group, then to the task definition's `assignment`, or leaves the task
unassigned; the task's reason then names the unknown assignee, so test each choice. Prefer
user ids to seeded person keys: a seeded person resolves only once linked to a member who
has signed in. There is no fact "the requester is a member of group X" for a decision or a
condition: ask it in the form, and keep `approval.excludes: ["requester"]` on the task
definition so a wrong answer cannot let people approve their own request.

### Action input templates

Every string in a `<mozaik:input>` binding may contain `${...}` expressions, at any depth
of the JSON. An expression is a dotted path into `variables` (the process variables),
`businessKey`, `bpmnElementId` or `actionKey`; a number segment selects a list item
(`${variables.items.0.amount}`).

- A string that is exactly one expression keeps the value's type: `"${variables.amount}"`
  passes a number, `"${variables.request}"` a whole object.
- Inside a longer string each expression is replaced by its text:
  `"Change for ${variables.clientName}"`.
- A missing value becomes an empty string. There is no default syntax and no
  arithmetic; compute such values in the process first. An empty string where an action
  expects a number (a decision input typed `number`, an amount) fails the action with a bare
  `HTTP 400`, retried until it opens an incident: make the field required on the form that
  sets it.
- Without an `<mozaik:input>` binding the action receives all process variables.

**Reading one document's metadata.** There is no "read document" action, and `platform.search.query`
cannot select a file by id. A process that knows a `fileId` reads its metadata through
a `platform.file.updateMetadata` that records something the process needs anyway (for example
a status field), whose result is the document's whole metadata: input
`{"fileId": "${variables.fileId}", "actorUserId": "${variables.actorUserId}", "metadata": {"base.approval-status": "pending"}}`
and `<mozaik:result>{"invoice": "${result.metadata}"}</mozaik:result>` (the catalog publishes no
schema for it). Keys keep their namespace (`base.total-amount`), which
templates cannot address because of the dot: pass the result to a [decision](decisions.md) that
returns plain outputs.

**In a process a case started, give actions that act as a person `completion="async"`.**
Such a process has no starter of its own: an action that needs an actor (for example
`platform.case.updateData`) runs as the case's creator only when it is declared
`completion="async"`; without it the action fails with `WORKFLOW_ACTOR_REQUIRED` on every
retry. For `platform.case.updateData`, passing `actorUserId` in the input does not help (the
platform ignores it there). Other actions that act as a person, such as
`platform.file.updateMetadata`, read it from their input and fail with "userId or actorUserId
is required" without it: pass `"actorUserId": "${variables.actorUserId}"` (the case hands
`actorUserId` to its process through `flowable:in`).

The platform always adds `businessKey` (unless the binding sets it), `bpmnElementId`
and `actionKey` to the input.

### `platform.task.create`

Creates (or, on a retry of the same service task, finds again) one open task.

| Input | Meaning |
|---|---|
| `title` | Required. The task title. |
| `description`, `reason` | Free text shown on the task. |
| `taskDefinitionKey` | The [task definition](task-definitions.md) whose viewer, outcomes and SLA apply. |
| `type` (or `taskType`) | Task type; defaults to `taskDefinitionKey`. |
| `category` | Defaults to `workflow-action`. |
| `severity` | Defaults to `info`. |
| `assigneeType` | `USER`, `GROUP`, `QUEUE` or `AGENT`. Inferred when omitted: queue, then group, agent, user; `GROUP` if none is given. |
| `assigneeUserId`, `assigneeGroupKey` (or `assigneePrincipalKey`), `assigneeQueueKey`, `assigneeAgentKey` | The assignee for that type. |
| `objectType`, `objectId`, `objectLabel` | The record the task is about; `objectId` is a UUID. |
| `reporterType` (default `SYSTEM`), `reporterUserId`, `reporterAgentKey` | Who raised the task. |
| `actionLabel` (default `Open task`), `route` (default `/tasks`) | The task's call to action. |
| `slaPolicyKey` | An SLA policy for the task's deadline. |
| `actorUserId` | Recorded as the creator. |

Output, for a `<mozaik:result>` binding: `taskId`, `displayId`, `status`, `type`,
`category`, `title`, `assigneeType`, `assigneeUserId`, `assigneeGroupKey`,
`assigneeQueueKey` and `createdAt`.

The task keeps only references to its process (process key, business key and element
ID), not the process variables or other input fields. To show structured request data
in the task's viewer, store it on a record and link the task with
`objectType`/`objectId`, or put a short summary in `description`.

### Structured human questions

Use `platform.questions.ask` for a workflow-owned human-input task. Supply a validated
`questionSet`, an explicit `assigneeUserId` (selected by workflow configuration, not
model output), and an optional title. The action waits for submission and returns
`answers`, `questionSetId`, `questionSetRevision`, actor and timestamp. Draft saving
never resumes a workflow. The platform presents the task with its questions viewer; do
not select this UI through task names.

Question sets use `schemaVersion` 1 and a `questions` array. Each question has `id`,
`title`, `question`, `required`, and `kind` (`singleChoice` or `text`). Single-choice
options have a stable `id` and `label`, with optional `description`.
`recommendedOptionId` must match an option. The UI offers custom text and never
preselects the recommendation. Optional `explanation`, `evidence` (`label`, `text`,
`fileId`), and `impact` provide context. An optional `path` (a JSON pointer such as
`/customer`) names the part of the reviewed document the question is about; the review
marks that place. The format is
[questions.schema.json](../../contracts/schema/questions.schema.json).
Duplicate IDs and unknown fields/options are rejected. Never encode selectable answers
in prose.

Questions raised while reviewing a generated document use the generation's
`workspace.questions` and a recheck action instead; see
[Document generations](document-generations.md#review-questions-and-recheck). For
graph bindings, lifecycle selection and examples, read
[Structured human questions](../how-to/human-questions.md) before authoring
clarification flows. Opt in only in new package definitions; existing pinned tasks are
not migrated.

## Connects to

- [Task definitions](task-definitions.md) — `bindings.userTasks[].taskDefinitionKey` names the task each user task creates.
- [Forms](forms.md) — `inputFormRef` collects the process's start input.
- [Case types](case-types.md) — CMMN process tasks start processes by key.
- [Services](services.md) — a service's execution can start a process.
- [Document generations](document-generations.md) — `processKey` names the process that prepares, reviews and renders a document.
- [Decisions](decisions.md) — processes evaluate DMN decisions, such as document routing.
- [Schedules](schedules.md) — `platform.workflow.startProcess` starts a process on a timer.
- [Intake profiles](intake-profiles.md) — custom profiles name workflow processes by `workflowProcessKey`.
- [Integrations](integrations.md) — integration workflow bindings reference a `processKey`.
- [Document types](document-types.md) — `secondaryWorkflowProcessKey` names a process a custom intake process can look up and start for a document type; standard ingestion does not start it.
