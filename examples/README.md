# Example packages

Each folder is a complete configuration: `package-manifest.json` and its modules. Every
example passes `mozaik validate`, the local check and the tenant's validation. They show the
structure of one feature, not a business-ready tenant: replace the keys, labels, mailboxes and
models with your own. Copy a module into your configuration, add it to `package-manifest.json`,
and run `mozaik validate`.

| Example | Shows | Concepts |
| --- | --- | --- |
| [dashboard-package](dashboard-package/) | A space with a task view, three dashboards over task metrics, and an app that charts a dataset's named query per month, with a remembered year and a CSV export; an `access` module grants administrators read on the dashboards | spaces, views, dashboards, datasets, apps, authorization |
| [gmail-intake-package](gmail-intake-package/) | Two Gmail mailboxes whose attachments arrive as correspondence, each tagged with its channel and mailbox address | sources, document types, terms |
| [review-package](review-package/) | A BPMN process with a human review task, and an agent that summarizes the request for the reviewer without approving it | BPMN definitions, task definitions, agents |
| [scheduled-maintenance-package](scheduled-maintenance-package/) | A service-level check of open cases every five minutes, through the `platform.case.checkServiceLevels` action | schedules |
| [agent-patterns-package](agent-patterns-package/) | Fifteen agent graphs for the known ways agents work together: chain, routing, voting, first good answer, planner with workers, writer and critic, supervisor, handoff, teams, debate, planning again, fallback and approval by a person | agent graphs, agents |
| [structured-drafting-package](structured-drafting-package/) | Two agent graphs that create and rewrite a draft (title, Markdown, answer) with typed output | agents, agent graphs |
| [invoice-routing-package](invoice-routing-package/) | Supplier invoices classified and extracted by the standard pipeline, then routed by a DMN table on currency and total: above CHF 5000 to partner approval, otherwise to booking, a missing total back to review | intake profiles, decisions, task definitions, terms |
| [purchase-request-package](purchase-request-package/) | A service that starts a purchase-request case: the start form feeds a CMMN plan, an approver's outcome drives a BPMN gateway, the requester gets the order task, and the decision is saved as searchable case data | services, case types, BPMN definitions, task definitions, views |
| [human-questions.bpmn](human-questions.bpmn) | The BPMN syntax of a service task that asks a person structured questions and waits for the answers | BPMN definitions, [human questions](../docs/how-to/human-questions.md) |

## Structured drafting

Start `drafting.create` as an agent graph run with this input:

```json
{
  "userRequest": "Prepare an inspection note from these facts.",
  "sourceDocuments": [{ "id": "source-1", "text": "Inspection completed on 12 October." }]
}
```

The result is an object with `title`, `markdown` and `answer`: proposed content, not a stored
document. The graph does not fetch files; the caller passes source text it is allowed to read.
`drafting.rewrite` also takes `currentDraft` with those three fields. Other fields of the draft,
such as `id` or `revision`, are kept unchanged: the graph's result declares that only `title`,
`markdown` and `answer` may change, and a run that tries to change anything else, or returns
malformed output, fails instead of falling back to raw model text.

The writer agent names `REPLACE_WITH_CONFIGURED_MODEL`: set a model your tenant's AI provider
offers (see [AI configuration](../docs/concepts/ai-configuration.md)). The example supplies no
provider or key; every model call uses the tenant's own provider key.

## Agent patterns

Every graph starts as an agent graph run with the fields of its `options.inputSchema`, for example
`patterns.writer-critic` with `{"topic": "Why backups matter"}`. `patterns.answer-one` and
`patterns.team` are child graphs of others. All steps use one agent, `patterns.worker`, with a
prompt per step; set its model first. [Agent graphs](../docs/concepts/agent-graphs.md#choosing-a-pattern)
says which pattern fits which need.

## Invoice routing

The intake profile `invoices.invoice-intake` runs the standard `fast` pipeline, version 1.1.0,
and routes with two DMN tables ([how to write them](../docs/concepts/decisions.md#writing-the-dmn-file)).
It is not the default profile: select it for a source, or set `isDefault` when no other profile
is the default. Before activating it, a tenant administrator creates the queues
`intake-review`, `partner-approvals` and `invoice-booking` with their members; the package
cannot create them, and validation cannot see them. Each invoice gets one task: approval or
booking. A booking after the approval needs a custom intake process; see the limits of
[document routing](../docs/features.md#route-documents-to-the-right-people-with-rules).
