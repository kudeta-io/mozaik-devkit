# Example packages

Each folder is a complete configuration: `package-manifest.json` and its modules. Every
example passes `mozaik validate`, the local check and the tenant's validation. They show the
structure of one feature, not a business-ready tenant: replace the keys, labels, mailboxes and
models with your own. Copy a module into your configuration, add it to `package-manifest.json`,
and run `mozaik validate`.

| Example | Shows | Concepts |
| --- | --- | --- |
| [dashboard-package](dashboard-package/) | A space with a task view, three dashboards over task metrics, and an app that charts a dataset's named query per month, with a remembered year and a CSV export | spaces, views, dashboards, datasets, apps |
| [gmail-intake-package](gmail-intake-package/) | Two Gmail mailboxes whose attachments arrive as correspondence, each tagged with its channel and mailbox address | sources, document types, terms |
| [review-package](review-package/) | A BPMN process with a human review task, and an agent that summarizes the request for the reviewer without approving it | BPMN definitions, task definitions, agents |
| [scheduled-maintenance-package](scheduled-maintenance-package/) | A service-level check of open cases every five minutes, through the `platform.case.checkServiceLevels` action | schedules |
| [structured-drafting-package](structured-drafting-package/) | Two agent graphs that create and rewrite a draft (title, Markdown, answer) with typed output | agents, agent graphs |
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
