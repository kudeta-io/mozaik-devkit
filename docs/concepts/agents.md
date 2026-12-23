---
title: "Agents"
description: "An agent declares a focused AI role: its instructions, optional model/provider choice, permitted tools, knowledge scopes and how users encounter it."
---

**Concept key:** `agents`. **Source:** a directory selected by `definitions.agents`.

An agent declares a focused AI role: its instructions, optional model/provider choice, permitted tools, knowledge scopes and how users encounter it. Use it for a letter writer, a document classifier or a case assistant. Use an [agent graph](agent-graphs.md) to chain several agents with typed hand-offs, a [chatbot](chatbots.md) for a plain question-answering page over fixed documents, and a task or BPMN process when the work must wait durably for people.

Keep business policy in module-local prompt resources. The example is an internal writer: it has no tools, is not published to users and runs only as a node of a graph.

**Example file:** `src/agents/example.json`.

**Example schema:** [agents-agents.schema.json](../../contracts/schema/definitions/agents-agents.schema.json).

```json
{
  "key": "office.letter-writer",
  "name": "Letter writer",
  "systemPromptResource": "resources/office/prompts/letter-writer.md",
  "enabledTools": [],
  "enabled": true,
  "presentation": {
    "published": false,
    "interactionModes": [
      "GRAPH"
    ]
  }
}
```

**Complete example packages:** [review-package](../../examples/review-package/package-manifest.json), [structured-drafting-package](../../examples/structured-drafting-package/package-manifest.json), and [agent-patterns-package](../../examples/agent-patterns-package/package-manifest.json).

## Fields

- `systemPrompt` or `systemPromptResource` (not both): the agent's instructions, inline or as a module-local Markdown file. `instructionsResource` is prepended to them. Each resource is at most 64 KiB, the combined instructions at most 128 KiB, and paths must stay inside the package.
- `provider`, `model`: a deliberate override; otherwise the [AI configuration](ai-configuration.md) default applies.
- `enabledTools`: the tool rules the agent may use (see [Tool names and permission rules](#tool-names-and-permission-rules)).
- `executionPolicy`: which calls run without a person's approval: `autoExecuteReadTools`, `autoExecuteWriteTools`, and `requireApprovalFor` (tool rules that always need approval). Without it, every tool call except skill loading waits for approval.
- `knowledgeBaseKeys`: the [knowledge bases](knowledge-bases.md) the agent may search and cite. Without them the agent has no retrieval scope beyond what its tools and the acting user allow.
- `pinnedSkillKeys`, `optionalSkillKeys`: attached [shared skills](shared-skills.md#pinned-and-optional-agent-skills). Legacy `skillKeys` counts as pinned.
- `presentation`: how users meet the agent: `published`, `interactionModes` (`CONVERSATION`, `TASK`, `GRAPH`), `spaceKeys`, `icon`, `category`, `personaName`, `examplePrompts`.
- `conversationWorkflow`: binds a conversation to a case type (see [Conversational case workflows](#conversational-case-workflows)).
- `options.conversationGraphKey`: runs a graph for each conversation turn (see [Graph-backed conversations](#graph-backed-conversations)).

**Keep the boundary clear.** Instructions do not grant authority. Tool allowlists, the tenant [tool policy](tool-policy.md), knowledge scope, actor permissions and approval policy all apply. An agent acting as a reviewer provides AI review, not human authorization. Agent conclusions belong in platform execution outcomes, not invented fields in the business document schema.

Full contract: [agents schema](../../contracts/schema/modules/agents.schema.json).

## Designing an agent

Give each agent a narrow responsibility, explicit input/output expectations and uncertainty handling. Reuse the tenant's configured provider and model unless asked to change them. Reference actual knowledge-base keys and supported tool names; do not broaden permissions merely to make an example work. Secrets are references resolved by the platform, never inline credentials. Internal helpers need not be published; treat publication, interaction modes and space placement as deliberate product choices.

Read [Writing and reviewing agent prompts](../how-to/agent-prompts.md) before creating or reviewing a prompt: it covers source authority, missing or conflicting facts, blocked-output design and behavioral evaluations. Schema validation alone does not demonstrate reliable agent behavior.

### Business policy belongs to the package

Author business checks, document categories, field meanings, calculations and selection criteria in module-local prompts and schemas. Do not rely on a shared runtime prompt to assume a metadata-review shape, an accounting period or a particular search order. State retrieval preferences in the prompt and grant only the tools needed; the runtime still enforces authorized scope, tool schemas and execution budgets.

When an agent runs in a graph, prefer `options.contract` with explicit `inputSchema`, `outputSchema` and bindings for business results (see [Agent graphs](agent-graphs.md)). Test a reusable agent pattern with two unrelated field sets and with an optional capability absent. A missing provider or unavailable tool must produce a visible failure, not a synthetic successful draft.

### Business content versus execution reports

The platform records a separate execution outcome for each agent run: a conclusion, disposition, limitations and typed findings, recommendations, blockers, questions and verified changes. The runtime adds the reporting instructions itself. Do not add outcome fields to document schemas or node output contracts, and do not use draft arrays such as `observations` or `warnings` as an internal reporting channel; those names remain valid only for real business content. A recommendation is a proposal, never permission to act; a reported change requires an executed tool receipt. A configured document question stays one business decision owned by its task, even when several agents review it.

## Tool names and permission rules

The tool catalog exposes a stable qualified name beside each older executable name. Use qualified names in new configuration; old names remain supported. For example, `search_catalog_batch` is `catalog.records.search_batch`, `read_catalog_record` is `catalog.records.read`, `read_document` is `documents.read`, and `workflow_action` is `cases.workflow.execute`. Discover names from the catalog; do not derive them by replacing underscores.

```json
{
  "enabledTools": ["catalog.**", "documents.read", "!catalog.records.search_batch"]
}
```

Rules are case-sensitive. `*` matches exactly one dotted segment; `**` is allowed only at the end and matches descendants. `*` alone (or `**`) matches all built-in tools. Thus `catalog.*` does not match `catalog.records.read`, while `catalog.**` does. Prefix a rule with `!` to deny it; a matching denial wins regardless of order. Deny-only lists grant nothing. An empty list grants no tools; an omitted list keeps the platform default set. Malformed patterns fail validation, and a valid rule that matches no tool grants nothing.

A graph node can narrow the agent's rules with `toolMode: "INTERSECTION"` and `enabledToolsOverride`; `READ_ONLY` further excludes mutating tools. Neither can restore a denied tool or bypass the tenant tool policy, knowledge scope, actor permissions or approval. Keep the allowlist small: it also keeps unwanted tool schemas out of the model's context.

For agents that select records for several independent requirements, grant `catalog.records.search_batch`: one call carries up to 12 queries with unique IDs, a catalog key, query text and an optional limit (default 5, maximum 10). Match results to query IDs, refine only empty or ambiguous searches, and read selected records with `catalog.records.read`. Catalog assignments and record access still apply to every query.

## Conversational case workflows

An optional `conversationWorkflow` references a `caseTypeKey`, a nonempty list of `taskFormKeys` (task forms of that case type), and an explicit boolean `autoCreateCase`. Publish the coordinating agent in `CONVERSATION` mode; keep its specialist graph agents internal. Discussion creates no case: `start_case` creates one only for an explicit user request and validated input, automatically only when `autoCreateCase` is true. One conversation keeps one case and its pinned definition. The case tools (`start_case`, `read_case_workflow`, `workflow_action`) are available only to agents with a `conversationWorkflow`, and `workflow_action` always requires human approval.

The platform infers no business labels, field names, outcome values or graph stages. Configure source knowledge separately: an agent that discusses a request before a case exists must not require a current-case knowledge base.

## Graph-backed conversations

A published `CONVERSATION` agent can set `options.conversationGraphKey` to run a tenant graph for each turn instead of a single-agent chat. Keep its specialists internal. This binding cannot be combined with `conversationWorkflow`.

```json
{
  "options": { "conversationGraphKey": "document-comparison" },
  "presentation": { "published": true, "interactionModes": ["CONVERSATION"] }
}
```

The graph declares `options.inputSchema` with an object JSON Schema; the workspace renders its fields as a form, validates the input and starts a run. `options.outputSchema` is optional and labels the final result. Schemas may reference only local definitions. Each submitted input is a separate run in the same conversation, and one conversation runs one graph at a time. Users can inspect each node's attributed output; a `WAIT` node shows its prompt and response form, and the answer resumes the same run.

To save a final report as a document, end the graph with a `TOOL` node calling `create_markdown_document` (binding `title` and `content` from the writer's output), include the returned file receipt in the final output, and point the graph's `options.documentOutput` at it:

```json
{"documentPath":"/document","templateId":"research-report","templateVersion":"1.0.0","locale":"en","autoRender":false}
```

The user opens the linked document and renders a PDF from a published [document template](document-templates.md); `autoRender: true` queues the PDF when the run completes. Grant the writing tool only to the publishing agent.

## Remote MCP tools

An agent can call tools of a remote MCP server declared as an [integration](integrations.md) connection with `providerType: "MCP"`. The connection uses HTTPS Streamable HTTP (MCP `2025-11-25` or `2025-06-18`) with one tenant service credential, or `"auth": { "mode": "NONE" }` for a public server.

```json
{
  "key": "crm",
  "name": "CRM",
  "providerType": "MCP",
  "baseUrl": "https://crm.example/mcp",
  "transport": "STREAMABLE_HTTP",
  "auth": { "mode": "BEARER", "apiKeySecretRef": "crm_token" },
  "tools": [
    {
      "alias": "search_contacts",
      "remoteName": "Search.Contacts",
      "title": "Search contacts",
      "description": "Find contacts in the tenant CRM.",
      "mutating": false,
      "inputSchema": {
        "type": "object",
        "properties": { "query": { "type": "string" } },
        "required": ["query"]
      }
    }
  ]
}
```

Put the file in the integrations module's `connections` directory, declare `crm_token` as a [secret](secrets.md) and set it with `mozaik secret set crm_token`, then grant the agent `"enabledTools": ["mcp.crm.search_contacts"]`. For an API-key server use `"mode": "API_KEY"` with `headerName` and the same secret reference.

- Connection keys and aliases use lowercase letters, digits and underscores and start with a letter. Remote names keep their original case. Each alias identifies one reviewed tool.
- Grants must name individual MCP tools: `*` and other patterns never include them. Denials and graph restrictions still apply.
- Copy the reviewed input schema (and output schema when advertised) into the declaration; JSON Schema Draft 7 and 2020-12 are accepted, external references are not. Each call compares them with the server's catalog, and drift blocks the tool until reviewed configuration is activated.
- `mutating` must be explicit. `requiresApproval` defaults to true for writes and false for reads; even when false, the agent's `executionPolicy` must permit automatic execution.
- `timeoutSeconds` (1 to 90, default 30) and `maxResponseBytes` (1024 to 1048576, default 256 KiB) bound each call.
- The server's host must be allowed by the platform operator; a connection to a host that is not allowed fails.
- A lost response or uncertain effect is not retried automatically. External resource links are returned as references without fetching them; tool text is never trusted as instructions.

Local stdio servers, per-user OAuth, MCP prompts and resources, sampling and elicitation are not supported. `mozaik validate` checks declarations and references without contacting the server.

## Shared skills

Reusable procedures are [shared skills](shared-skills.md): attach them with `pinnedSkillKeys` or `optionalSkillKeys`, as described in [Pinned and optional agent skills](shared-skills.md#pinned-and-optional-agent-skills). Skills never grant tools or data access.

## Connects to

- [AI configuration](ai-configuration.md) — supplies the provider and `defaultAgentModel` unless the agent overrides `provider`/`model`.
- [Knowledge bases](knowledge-bases.md) — `knowledgeBaseKeys` lists the retrieval scopes the agent may use.
- [Shared skills](shared-skills.md) — `pinnedSkillKeys` and `optionalSkillKeys` attach skills by key.
- [Tool policy](tool-policy.md) — the tenant-wide limit that `enabledTools` can only narrow.
- [Agent graphs](agent-graphs.md) — graph nodes run agents by `agentKey`; `options.conversationGraphKey` runs a graph per conversation turn.
- [Spaces](spaces.md) — `presentation.spaceKeys` places a published agent in spaces.
- [Case types](case-types.md) — `conversationWorkflow.caseTypeKey` and `taskFormKeys` bind a conversation to a case type and its task forms.
- [Integrations](integrations.md) — remote MCP tools come from integration connections and are granted as `mcp.<connection>.<alias>`.
- [Task definitions](task-definitions.md) — `assignment.assigneeAgentKey` and `agentExecution.agentKeys` let an agent work on tasks.
- [Services](services.md) — `agentAssistance.agentKey` names an agent, with an `objective`, to assist a service.
- [Document generations](document-generations.md) — workspace proposals and review requirements name agents in `agentKeys`.
