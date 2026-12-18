---
title: "Authoring structured human questions"
description: "Read this guide before creating an agent graph that asks a person for clarification."
---

Read this guide before creating an agent graph that asks a person for clarification.
Read `schema/questions.schema.json` and the agent-graph, document-generation and BPMN
definition schemas before editing. The examples below are contract fragments, not a
complete deployable package. Resolve graph/agent keys and paths in the selected module.

## Choose who owns the wait

- **Business workflow:** the graph produces structured questions; BPMN calls
  `platform.questions.ask` and waits for human submission. A later graph execution
  consumes the returned answers. This is the default when subsequent work depends on
  the answer. A graph edge alone cannot implement a human wait.
- **Document review:** the generation's configured question source is projected into
  its review task. Submission requests the configured recheck. Preparation runs again
  with answers and the previous draft. Approval is a separate action.
- **Standalone agent request:** enable the MCP WRITE tool `create_question_task` only
  when appropriate for the agent's configured permissions. The tool returns immediately
  with `taskId`, `route`, and `status`. It does not suspend the graph, wait for a reply,
  resume the caller, or inject answers into a future turn. Do not promise those behaviors
  or repeatedly create tasks to poll for answers. Normal tenant tool policy, entitlement
  and approval gates apply. Never enable broader permissions to bypass them.

## Produce a strict question set

Example graph output for a standalone workflow:

```json
{
  "schemaVersion": 1,
  "questions": [{
    "id": "delivery_scope",
    "title": "Delivery scope",
    "question": "Which delivery scope should the plan cover?",
    "required": true,
    "kind": "singleChoice",
    "options": [
      {"id": "pilot", "label": "Pilot", "description": "Plan one initial rollout."},
      {"id": "full", "label": "Full rollout", "description": "Plan all agreed locations."}
    ],
    "recommendedOptionId": "pilot",
    "explanation": "A pilot lets the team verify the approach first."
  }]
}
```

Declare this structure in the producing node's `options.contract.outputSchema`,
using the strict question schema, not an untyped object or string. Inline schema
fragments when the consumer does not resolve external references. For document
output, declare the `questions` array within the full draft schema and preserve the
other draft fields. Configure `workspace.questions.path` to that exact array path.
The workflow/MCP input uses the whole `{schemaVersion, questions}` envelope; the
configured document path points to the array, not the envelope.

Prompts must request stable unique question/option IDs, only `singleChoice` or `text`,
and evidence-grounded recommendations. Text questions omit options and recommendations.
Do not encode choices in prose, add a fake "Other" option (the UI offers custom text),
or infer permission from an answer. Invalid output is rejected, not silently repaired.
The standalone MCP tool requires at least one question. A document draft may have an
empty questions array when no clarification remains, and a generation that has no draft yet
(before its first preparation) has no questions; a value at that path that is not an array
is an error. Validation refuses a `workspace.questions.path` that does not name, in
`draftSchema`, an array of strict question objects (`id`, `title`, `question`, `kind` as
strings and `required` as a boolean, all required, no field outside the question contract),
and a `submitActionKey` that is not a `completeReview` action of `workspace.actions`.

Answers are keyed by question ID, with exactly one answer representation:

```json
{"delivery_scope": {"optionId": "pilot"}}
```

or `{"delivery_scope":{"text":"Start with two locations instead."}}`.
Never assume the recommended option was selected. Submission is explicit; autosaved
answer drafts do not advance execution.

## Workflow graph → wait → next graph

1. Run the producing graph and map its validated output into the workflow variable
   `questionSet`. Determine `actorUserId` from trusted workflow assignment/context,
   never an assignee invented by model output.
2. Use `examples/human-questions.bpmn` for the supported async action syntax. Supply
   `questionSet`, `assigneeUserId`, and optionally `title` to `platform.questions.ask`.
3. Map `result.answers` and the question-set reference into workflow variables.
   Explicitly pass those variables to the next graph invocation. This action returns
   answers; it does not automatically populate arbitrary graph inputs.
4. Bind the next graph node's inputs using `options.contract.inputBindings`. If the
   invocation supplies an `answers` input, bind `"answers": "/input/answers"`.
   A prior node's output is addressed as `/nodes/<actual-node-key>`. Do not use BPMN
   `${variables...}` expressions inside graph JSON-pointer bindings.
5. If a later clarification is needed, produce a new question set and invoke another
   human wait. Configure a new iteration identity for repeated workflow actions;
   otherwise action idempotency can replay an earlier result instead of doing new work.

## Document preparation and recheck

Configure `workspace.questions` as, for example:

```json
{"path":"/questions","submitActionKey":"recheck"}
```

The matching workspace action must use `completeReview` and a configured recheck
outcome. Route that outcome back to preparation in BPMN. Keep `approveRevision`
separate and route only the appropriate approved outcome to rendering/completion.
Do not render on every review result.

Use preparation steps with `phase: "initial"` and `phase: "recheck"` referencing
separate graphs when their required inputs differ. Initial preparation has no previous
draft: do not bind or require `/input/previousDraft` or submitted answers there.
For recheck nodes, the contract fragment is:

```json
{
  "inputBindings": {
    "answers": "/input/answers",
    "answerEvidence": "/input/answerEvidence",
    "previousDraft": "/input/previousDraft"
  }
}
```

Place it under `options.contract`; add the node's actual request/source and prior-node
bindings as needed. These recheck values are supplied by document preparation after
question submission, not by the standalone MCP tool. Carry them to every node that
needs them. Do not replace a structured previous draft with a prose summary.

Instruct recheck agents to reconcile each answer with its original question and source
evidence, preserve supported draft content, and return unresolved findings/questions.
User answers are additional evidence, not automatic blocker clearance or commercial
approval. New clarification rounds create new tasks and retain prior answer history.
Generation revision checks reject stale submissions. On loops, bind the returned
review revision into the next preparation/review action's configured iterationVariable.
Inspect the existing workflow's actual result mapping instead of inventing a variable.

## Standalone MCP call

`create_question_task` accepts only `title`, `assigneeUserId`, and `questionSet`.
Resolve relationship-based assignees with `resolve_principal_relationship` first.
Tenant and acting identity come from authenticated execution, not tool arguments;
both actor and assignee must have active tenant membership. Return the task link to
the requester. Answers remain available through the authorized task questions API.
There is no implied MCP polling/resume tool. If autonomous continuation is required,
author the workflow-managed wait instead.

## Verify before delivery

Validate the complete package with the Platform Java validator (outside Studio). Check declared question
source/schema agreement, node output contracts, graph references and all input bindings.
Exercise initial preparation without previousDraft, choice and custom answers, recheck,
remaining blockers and the separately configured approval. Check repeated review rounds
use distinct action iterations. Package validation alone does not prove runtime model
output, tool availability, assignments, or workflow execution. Report those limits.
Never migrate pinned tasks, publish or activate a tenant package as a validation step.

## Keep resolved questions closed across review nodes

When a recheck graph first applies submitted answers and then independently reviews
that revised draft, declare `options.contract.questionLifecycle` on the reviewing
node. Its pointers address **bound node inputs**, not graph-global state:

```json
{"previousQuestions":"/previousDraft/questions","answers":"/answers","currentQuestions":"/draft/questions","outputQuestions":"/questions"}
```

The runtime derives resolved IDs from original questions with submitted answers
that the preceding node removed from the current draft. The reviewer cannot emit
those same IDs again. Invalid output gets one model correction; repeated violations
fail explicitly. Unresolved questions and unrelated blockers remain valid. A genuinely
new ambiguity needs a distinct, evidenced follow-up question; this does not approve
commercial terms or automatically clear a question merely because an answer exists.
Package validation checks all pointer roots are bound and the output points to a
declared array. This opt-in rule requires compatible Core and agent-runtime support.

Before qualifying a package, run a multi-round scenario with the configured model:
answer a missing factual quantity, apply it, independently review it, and verify it
stays resolved while another blocker remains. Also cover ambiguous answers and new
source conflicts. Schema/build checks do not replace this behavioral qualification.
