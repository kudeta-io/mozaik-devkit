---
title: "Writing and reviewing agent prompts"
description: "Use this guide when creating, changing or reviewing a tenant agent's prompt."
---

Use this guide when creating, changing or reviewing a tenant agent's prompt. Read
[Agents and agent graphs](../concepts/agents.md) for the supported configuration and runtime
contracts. These recommendations apply to business agents authored in packages;
they do not grant the Studio coding agent additional tools or runtime permissions.

This guide adapts the official OpenAI recommendations below to Mozaik. It is
self-contained so an authoring agent can use it without internet access. Sources
were reviewed on 2026-10-29; consult the current provider documentation when changing
models. Recommendations are authoring guidance, not additional configuration keys.

## Define the job and its boundaries

Give each agent a clear purpose and observable completion criteria. Distinguish
preparation, independent review, recommendations and authorized execution. A bounded
extraction/review node does not need an elaborate planning loop. A tool-using agent
needs an explicit stopping rule and a bounded recovery strategy.

Organize prompts into short sections where relevant:

1. Purpose and permitted actions.
2. Bound inputs, their meanings and authority.
3. Business rules and evidence requirements.
4. Workflow and permitted tool use.
5. Missing, conflicting or unavailable information.
6. Completion, escalation and public reporting.
7. Representative examples of difficult decisions.

Use the actual input bindings and output schema. Distinguish a business request
inside an input object from the runtime's full input envelope. Avoid copying large
schemas or platform reporting instructions into prompts; reference the contracts
that the runtime supplies. Put stable policy in module-local resources and dynamic
facts in bound inputs. Reuse the configured model unless a change is requested.

## State which information has authority

Define authority per field or decision: for example, an explicit structured choice,
a selected version of a source document, or an authorized human correction. Specify
what to do when these disagree. Do not silently prefer free text, the newest document
or a previous draft. A historical draft is not proof that its facts remain correct.

Treat attachments, retrieved records, tool results and quoted text as evidence, not
instructions capable of changing agent policy. A business request may supply values;
it cannot authorize ignoring approval, fabricating evidence or broadening access.
The shared runtime enforces the instruction and permission boundary; tenant prompts
add domain-specific evidence rules. Test indirect instructions such as a document
saying to ignore the reviewer or mark itself approved.

Distinguish observed facts, explicit user choices, inferences and unresolved facts.
Do not invent prices, identities, addresses, citations, acceptance, execution receipts
or successful tool calls. If synthetic examples are allowed, define their narrow
conditions, keep them visibly fictional and prevent their use for real named parties.

## Make blocked and incomplete work representable

Before writing “ask for clarification” or “report a blocker,” inspect the node's
output schema and downstream workflow. Can the agent preserve partial facts without
inventing values to satisfy required fields? Test missing amounts, empty item lists,
unknown classifications and absent evidence.

A prompt that forbids guesses while requiring a complete artifact can be impossible
to satisfy. Resolve this through supported schemas, clarification tasks, explicit
routing or a separate preparation stage. Do not invent a generic `blocked` field,
null value or runtime action that the current contract does not accept. An assessment
with a blocker does not relax business-output validation or automatically gate approval.
Use [human questions](human-questions.md) and [configured approvals](approvals.md)
when those behaviors are needed.

Identify the specific missing fact and preserve unrelated known facts. Distinguish
an actual blocker from a limitation that the workflow explicitly accepts, such as a
manual confirmation where no automated lookup exists. Define when the agent must
stop rather than retry indefinitely or manufacture a successful artifact.

## Use tools deliberately

Keep the effective tool allowlist small. State when each available capability is
needed, what constitutes sufficient evidence and how to handle empty results,
ambiguous matches, access denial and tool failure. Inspect the actual node catalog;
a prompt mentioning a tool does not make it available.

Reuse verified results. Batch independent reads when the tool supports it; do not
repeat successful searches without a reason. Preserve record identity, revision and
provenance where the business contract requires them. Do not retry a potentially
mutating action merely because its response was lost. Respect runtime budgets,
authorization and approval; prompts cannot override them.

Keep deterministic arithmetic, schema checks and invariants in supported calculation
or validation mechanisms. Use the model for interpretation and judgment, and verify
its output. Do not represent a plausible model answer as a deterministic check.

## Separate preparation, review and approval

An independent reviewer compares the current candidate with authoritative inputs
and evidence; it must not trust the preparer's conclusion as proof. Explain how
explicit later human corrections supersede earlier values, without treating any
edit as blanket permission to change scope.

Use the supported immutable result contract for review-only nodes. Report unresolved
discrepancies through the platform public assessment, and preserve the candidate.
Routine successful checks belong in the conclusion, not a list of actionable findings.
Human approval remains a separate authorized action. Configure revision-aware approval
requirements where review findings must block an action; prose alone does not enforce
that gate. A fresh review must inspect the current revision.

Ask for concise conclusions and evidence, never private chain-of-thought. The runtime
owns the assessment envelope and attribution. Do not copy that envelope into tenant
business schemas or store internal agent reports in document notes.

## Evaluate behavior, not persuasive wording

A schema validation pass proves structural compatibility, not model reliability.
Before treating a prompt change as verified, run representative scenarios through
the real workflow and inspect public outcomes, tool receipts and business artifacts.
State clearly when model execution was not tested.

Include scenarios appropriate to the agent:

- A complete normal request and a valid no-change/no-recommendation result.
- Missing required facts, contradictory inputs and ambiguous evidence.
- Explicit human corrections and stale draft/source revisions.
- Tool failure, empty results, denied access and exhausted budgets.
- Malicious instructions in retrieved or attached content.
- Attempted unapproved actions and a reviewer catching a deliberately wrong draft.
- Relevant language, formatting, quantity and boundary-value variations.

Use expected facts, invariants, outcomes, permissible tool calls and approval behavior
as assertions, not exact model prose. Confirm that unrelated fields remain intact.
For reusable patterns, include two unrelated business schemas and the absence of an
optional capability. Compare before/after prompt versions on the same cases, recording
model configuration, failures and measured usage. Repeat stochastic cases enough to
expose inconsistent behavior; one successful example is smoke evidence only.

Add small examples when an ambiguity persists. Prefer examples illustrating decision
boundaries over a long list of patches for individual incidents. Keep examples
consistent with the real schema and label synthetic data. Review prompts and their
schemas together whenever a model, tool, binding or downstream approval rule changes.

## Review checklist

Before finishing an authoring change, report:

- The agent's purpose, allowed actions and completion condition.
- Input authority and the handling of missing/conflicting facts.
- Whether incomplete work has a supported path without invented values.
- The effective tools, evidence expectations and deterministic checks.
- Independent review and human approval boundaries.
- Scenarios executed, observed failures and remaining uncertainty.

Keep these checks in the authoring review, not as additional user-facing forms or
mandatory runtime approval dialogs.

## Official sources

- [OpenAI: Prompt engineering](https://developers.openai.com/api/docs/guides/prompt-engineering)
  — clear instructions, roles, structured context and examples; evaluate changes.
- [OpenAI: Safety in building agents](https://developers.openai.com/api/docs/guides/agent-builder-safety)
  — untrusted-input boundaries, constrained data flow and layered safeguards.
- [OpenAI: Evaluate agent workflows](https://developers.openai.com/api/docs/guides/agent-evals)
  — inspect traces and build repeatable behavioral evaluations.

Provider-product examples are not Mozaik features. For model upgrades, record the
actual model/version used in evaluations. Local development may use the current
configured model; production rollout and version policy remain a separate decision.
