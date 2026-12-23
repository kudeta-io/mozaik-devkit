---
title: "Agent graphs"
description: "An agent graph connects AI specialists and typed intermediate results."
---

**Concept key:** `agentGraphs`. **Source:** a directory selected by `definitions.agentGraphs`.

An agent graph connects AI specialists and typed intermediate results. Use it for a writer/reviewer pipeline, an evidence-gathering sequence, parallel independent checks or a bounded decision process. Do not use it as a business workflow: a graph is not BPMN, and work that must wait for people over days, carry deadlines or survive as a case belongs in [task definitions](task-definitions.md), [BPMN definitions](bpmn-definitions.md) or [case types](case-types.md).

Nodes refer to declared agents; edges and an entry node define execution. Explicit `options.contract` input bindings and output schemas make data flow reviewable. The example returns a small business result without enabling tools. Graph limits bound traversal.

**Example file:** `src/agent-graphs/example.json`.

**Example schema:** [agentGraphs-agentGraphs.schema.json](../../contracts/schema/definitions/agentGraphs-agentGraphs.schema.json).

```json
{
  "key": "office.draft-letter",
  "name": "Draft a letter",
  "pattern": "PIPELINE",
  "entryNode": "write",
  "nodes": [
    {
      "key": "write",
      "type": "AGENT",
      "agentKey": "office.letter-writer",
      "toolMode": "READ_ONLY",
      "options": {
        "contract": {
          "maxToolCalls": 0,
          "outputSchema": {
            "type": "object",
            "additionalProperties": false,
            "required": [
              "body"
            ],
            "properties": {
              "body": {
                "type": "string"
              }
            }
          }
        }
      }
    }
  ],
  "edges": [
    {
      "from": "__start__",
      "to": "write"
    },
    {
      "from": "write",
      "to": "__end__"
    }
  ],
  "limits": {
    "maxSteps": 3,
    "maxIterations": 1,
    "maxConsecutiveNodeVisits": 1
  }
}
```

**Complete example packages:** [structured-drafting-package](../../examples/structured-drafting-package/package-manifest.json), and [agent-patterns-package](../../examples/agent-patterns-package/package-manifest.json) with one graph per pattern below.

## Fields

- `pattern`: `PIPELINE`, `SUPERVISOR`, `HANDOFF`, `PARALLEL_FAN_OUT` or `HIERARCHICAL`.
- `entryNode`, `edges`: where execution starts and how it moves; `__start__` and `__end__` are the implicit ends.
- `nodes[].type`: `AGENT` (runs `agentKey`), `ROUTER` (chooses the next edge), `TOOL` (one deterministic tool call), `AGGREGATOR` (joins parallel branches), `SUBGRAPH` (runs another graph by `graphKey`) or `WAIT` (pauses for a person's typed answer).
- `nodes[].toolMode`: `AGENT_ENABLED_TOOLS` (the agent's own rules), `INTERSECTION` (with `enabledToolsOverride`) or `READ_ONLY`. A node can only narrow the agent's tools.
- `nodes[].options.contract`: `inputBindings`, `inputSchema`, `outputSchema` for the node's typed data flow.
- `state`, `options.contextSchema`, `options.contextReducers`: shared context (see [Context and bindings](#context-and-bindings)).
- `options.inputSchema`, `options.outputSchema`: the graph's own input form and result labels, required when an agent runs it as a conversation.
- `options.documentOutput`: links a document created by the graph to the run's result.
- `limits`: `maxSteps` (all scheduled node work, including branches and child graphs, at most 1000), `maxIterations` and `maxConsecutiveNodeVisits`.

**Keep the boundary clear.** An edge label does not implement logic or a durable human wait. Use configured document questions or a workflow-owned question task when a person must answer before business work continues. Do not embed platform outcome schemas in business output. Graphs run only while the tenant's [AI configuration](ai-configuration.md) keeps `langGraph` enabled.

An `AGENT` node uses its agent's `model`, else the tenant's `defaultAgentModel`. A graph with an `AGENT` node cannot skip it: on a tenant without its own AI key (no `credentialRef`, or a secret it names that has no value) the run is refused before it starts with `AI_TENANT_CREDENTIAL_MISSING`, and a model call refused for that reason while it runs fails the run with the same code, and without any model with `AGENT_AI_CONFIGURATION_INVALID`. A document generation's preparation therefore needs the key.

Full contract: [agentGraphs schema](../../contracts/schema/modules/agent-graphs.schema.json).

## Choosing a pattern

Each row is a graph of [agent-patterns-package](../../examples/agent-patterns-package/package-manifest.json), ready to copy.

| Need | Graph | Built with |
| --- | --- | --- |
| Steps that build on each other | `chain` | bindings to earlier `/nodes` |
| The right specialist for each request | `routing` | `RULE_EXPRESSION` on the triage result, `otherwise` for the rest |
| Several independent opinions | `voting` | parallel `ROUTER`, `sum` and `append` reducers, a rule that counts |
| The first good answer from several sources | `first-answer` | parallel `ROUTER` with `joinOn: "first"` and `acceptWhen` |
| A job whose parts are known only at run time | `planner-workers` | `map` over the planner's list, `onItemError` |
| Improve until good enough | `writer-critic` | `contextCompare` on the score, `maxVisits` |
| Decide the next step from the work so far | `supervisor` | `LLM_STRUCTURED_DECISION` with bound context |
| Colleagues who pass a request on | `handoff` | rules on a `to` field, `maxVisits` |
| Teams with their own steps | `teams` | `SUBGRAPH` nodes in parallel |
| Arguments for and against | `debate` | a fixed loop with `maxVisits`, then a judge |
| Look at the results, then plan again | `plan-and-check` | `map` inside a loop |
| Carry on when an agent fails | `fallback` | `onError` |
| A person says yes or asks for changes | `approval` | `WAIT` inside a loop |

Let rules count, compare and choose where they can: a model that counts votes makes mistakes.

## Routing

Branch on typed input, context or explicit decisions. Edge-condition strings are labels, not business logic the platform recognizes. A `ROUTER` node's `options.decisionStrategy` is `NONE`, `STATIC` (with an explicit `options.decision`), `RULE_EXPRESSION` (for example `contextEquals`), `LLM_STRUCTURED_DECISION` or `DEFAULT_EDGE_ORDER`. Use `STATIC` or a rule for deterministic production routing; `DEFAULT_EDGE_ORDER` selects the first authored edge regardless of its label and is a development fallback. Prefer structured context conditions over keyword classification of a user's prose.

`RULE_EXPRESSION` takes the first of `options.rules` whose `when` holds. All clauses of one `when` must hold:

| Clause | Holds when |
| --- | --- |
| `contextEquals` | every named context field has the given value |
| `contextCompare` | `field` passes each of `gt`, `gte`, `lt`, `lte` (numbers only), `in` and `not`; a list of such objects must all pass. A field that is missing never passes |
| `requestContains`, `requestEquals` | the run's request text matches |
| `otherwise: true` | always; put it in the last rule, because a value no rule covers fails the run |

```json
{"decisionStrategy": "RULE_EXPRESSION", "rules": [
  {"when": {"contextCompare": {"field": "score", "gte": 8}}, "decision": {"nextNode": "publish"}},
  {"when": {"otherwise": true}, "decision": {"nextNode": "write"}}
]}
```

`LLM_STRUCTURED_DECISION` needs an `agentKey` for its model. The model follows the node's `promptOverride` (else the agent's prompt). An `AGENT` node's decision sees that node's own output; a `ROUTER` sees only what its `contract.inputBindings` select, for example `{"done": "/context/done"}`.

## Parallel graphs and shared context

`PARALLEL_FAN_OUT` router branches run concurrently. Author a common `AGGREGATOR` join that runs once after every branch reaches it. `options.joinNode` on the router names that join explicitly; when omitted, validation requires one unambiguous nearest common aggregator. Every branch path must reach the join, and sibling branches cannot share nodes before it. Nested forks are supported when each has its own valid join.

This is a graph definition fragment; the referenced agents and their prompts, models and permissions belong in the package too.

```json
{
  "key": "checks.parallel",
  "name": "Independent checks",
  "pattern": "PARALLEL_FAN_OUT",
  "entryNode": "split",
  "state": {"total": 0},
  "options": {
    "contextSchema": {
      "type": "object",
      "required": ["total"],
      "properties": {"total": {"type": "number"}},
      "additionalProperties": false
    },
    "contextReducers": {"total": "sum"}
  },
  "nodes": [
    {"key": "split", "type": "ROUTER", "options": {"decisionStrategy": "NONE", "joinNode": "join"}},
    {
      "key": "left", "type": "AGENT", "agentKey": "checks.left",
      "options": {
        "contract": {
          "inputBindings": {"amount": "/input/left"},
          "outputSchema": {"type": "object", "required": ["amount"], "properties": {"amount": {"type": "number"}}}
        },
        "contextUpdates": {"total": "/output/amount"}
      }
    },
    {
      "key": "right", "type": "AGENT", "agentKey": "checks.right",
      "options": {
        "contract": {
          "inputBindings": {"amount": "/input/right"},
          "outputSchema": {"type": "object", "required": ["amount"], "properties": {"amount": {"type": "number"}}}
        },
        "contextUpdates": {"total": "/output/amount"}
      }
    },
    {
      "key": "join", "type": "AGGREGATOR",
      "options": {"contract": {
        "inputBindings": {"total": "/context/total"},
        "outputSchema": {"type": "object", "required": ["total"], "properties": {"total": {"type": "number"}}}
      }}
    }
  ],
  "edges": [
    {"from": "split", "to": "left"}, {"from": "split", "to": "right"},
    {"from": "left", "to": "join"}, {"from": "right", "to": "join"},
    {"from": "join", "to": "__end__"}
  ]
}
```

### Context and bindings

`state` defines the initial shared context. `options.contextSchema` validates it at initialization, after each update, and at each join. Invocation `input` is separate and is never rewritten by context updates. Only local JSON Schema references are allowed.

A node's `contract.inputBindings` can select `/input/...`, earlier `/nodes/<key>/...` outputs and `/context/...`. Omitting bindings passes the whole invocation input, not the shared context. A node's output is at `/nodes/<key>` itself, so write `/nodes/triage/topic`, not `/nodes/triage/output/topic`. Validation rejects a binding to an unknown node, or to a field missing from that node's closed `outputSchema`.

`options.contextUpdates` assigns top-level context fields from pointers into `/input`, `/nodes`, `/context` or the node's own `/output`. The assignments apply together after output validation; a missing pointer or schema violation fails the node. A routing decision's `contextPatch` also applies before the next node starts, and routing is evaluated after the node completes, so `RULE_EXPRESSION` with `contextEquals` can use its updates.

### Branch isolation and joining

Branches receive independent copies of the state at their fork. They see earlier outputs but not a sibling's unfinished output. After the join, all completed branch outputs are available under `/nodes/<node-key>`.

`options.contextReducers` chooses the merge behavior for each top-level field:

| Rule | Behavior |
| --- | --- |
| `equal` (default) | A single changed value or identical concurrent values are accepted. Different concurrent values fail. |
| `sum` | Add each branch's numeric change relative to the fork value. Booleans are rejected. |
| `append` | Each branch must preserve the original list prefix. New entries are appended in authored branch-edge order, regardless of completion order. |
| `merge` | Combine object updates recursively. Different values for the same property fail; removing original properties is not supported. |

A join without a contract returns a map from branch-entry node keys to their terminal outputs. A join with a contract projects its output from `inputBindings` and validates `outputSchema`; it does not call a model. For AI synthesis, place an `AGENT` after the aggregator with explicit bindings.

A failed branch fails the run and cancels in-flight siblings, unless the failure is [handled](#failures-and-loops). Tool effects already committed stay recorded; they are not rolled back or repeated automatically.

## Child graphs

A `SUBGRAPH` node runs an enabled graph from the same configuration. All reachable child definitions are pinned when the parent run starts. Cycles, depth beyond 16, more than 64 distinct definitions or more than 256 expanded nodes are rejected.

Use the call node's `contract.inputBindings` to select parent input, earlier outputs or context; omitting it passes the parent invocation input. Each child starts with its own authored `state`; it does not inherit parent context, node outputs or the request text.

```json
{
  "key": "check",
  "type": "SUBGRAPH",
  "graphKey": "checks.child",
  "toolMode": "READ_ONLY",
  "options": {
    "contract": {
      "inputBindings": {"record": "/input/record"},
      "inputSchema": {"type": "object"},
      "outputBindings": {"score": "/output/value"},
      "outputSchema": {
        "type": "object",
        "required": ["score"],
        "properties": {"score": {"type": "number"}},
        "additionalProperties": false
      }
    }
  }
}
```

`outputBindings` applies only to `SUBGRAPH` contracts. It projects `/output`, `/nodes` or `/context` from the completed child; omitting it exports the child's terminal output. The result becomes `/nodes/check` in the parent, and the call's `contextUpdates` can copy it into parent context. Child tool access is the intersection of its own policy and every ancestor's restrictions; a child cannot widen a parent's read-only selection. Parent budgets include child work, and each child's own limits apply as well.

### Map a list to child graphs

Add `options.map` to a `SUBGRAPH` node to run the same child graph for each item of a runtime list. Input data cannot select another graph or expand its permissions.

```json
{
  "key": "checks",
  "type": "SUBGRAPH",
  "graphKey": "checks.one_record",
  "options": {
    "map": {
      "items": "/input/records",
      "itemKey": "/id",
      "inputBindings": {"record": "/item", "recordId": "/itemKey"},
      "maxConcurrency": 4,
      "maxItems": 100
    },
    "contract": {
      "inputSchema": {"type": "object", "required": ["record", "recordId"]},
      "outputSchema": {"type": "object", "required": ["score"]}
    }
  }
}
```

- `items` selects a list from `/input`, `/nodes` or `/context`; `itemKey` selects a unique nonempty string (at most 128 characters) within each item. All items are checked before any child starts; an empty list succeeds without running the child.
- `map.inputBindings` builds the child input from `/item`, `/itemKey`, `/itemIndex` (zero-based) and selected parent values. Do not also set `contract.inputBindings`.
- `maxConcurrency` defaults to 4 (1 to 32); `maxItems` defaults to 100 (1 to 256). Each child's nodes count towards `limits.maxSteps`, so raise it to fit the expected list: 200 items with three agents each need more than 600. One run also ends after 15 minutes, so a long list needs a higher `maxConcurrency`.
- The node returns `{"items": [{"key": "record-1", "output": {"score": 7}}]}` in input order. Parent `contextUpdates` apply once, after the last child. One failure stops the map, unless `onItemError` is `continue`.

## The first good answer

`options.joinOn: "first"` on a parallel `ROUTER` continues as soon as one branch gives a good answer. The other branches are stopped, with every agent, child graph and question to a person they had started.

- `options.acceptWhen` says what a good answer is. It is written like a rule's `when` and reads the branch's own context. Without it, any branch that does not fail is good.
- The join gets only the winning branch: its outputs, and its context changes. Let every branch write its answer to the same context field with `contextUpdates`, and bind the join to that field. There is no need to know which branch won.
- When no answer is good, the join still runs, with the first branch in authored order that did not fail. Check the context after the join when "no good answer" needs its own path. The graph fails only when every branch fails.
- Every `AGENT`, `TOOL` and `SUBGRAPH` node in the branches needs `"toolMode": "READ_ONLY"`, so that a stopped branch leaves nothing half done. Package validation refuses anything else.
- A model call that is stopped may still be charged by the provider.

## Failures and loops

By default any failure ends the run. A graph can say otherwise in four places:

- `options.onError` on an `AGENT`, `TOOL` or `SUBGRAPH` node names the node that takes over. It needs an edge to that node with `"condition": "error"`, which is never an ordinary choice. The reason is at `/nodes/<key>/error`. The failed node's `contextUpdates` do not apply. A result that lacks a field `contextUpdates` reads, such as the first hit of an empty list, counts as a failure too.
- `options.onBranchError: "continue"` on a parallel `ROUTER` lets the join run with the branches that succeeded. A failed branch keeps none of its context changes; a join without a contract shows it as `{"error": "..."}`. If every branch fails, the router's graph fails.
- `map.onItemError: "continue"` keeps the other items. A failed one is `{"key": "...", "error": "..."}` in the result list. If every item fails, the node fails.
- `options.maxVisits` with `options.onMaxVisits` leaves a loop: once the node has run that often, the named node follows, whatever the node decided. It cannot exceed `limits.maxConsecutiveNodeVisits`, which counts all visits of a node and fails the run.

A child graph that fails or exceeds its own `limits` counts as a failure of its `SUBGRAPH` node, so `onError` there handles everything inside. The run's own limits always end the run. So do a missing AI key, a tool call that waits for approval or was rejected, and a refused permission: no fallback hides these. A `TOOL` that failed may already have had an effect; use `onError` there only when continuing is safe.

## Tool nodes

A `TOOL` node makes one deterministic tool call without asking a model to choose the tool or its arguments. Set `agentKey` to an enabled agent whose rules grant the tool, and `options.toolName` to one exact tool name. Agent policy, ancestor and node restrictions, object permissions and approval requirements still apply.

```json
{
  "key": "read_folder",
  "type": "TOOL",
  "agentKey": "workspace.reader",
  "toolMode": "READ_ONLY",
  "options": {
    "toolName": "get_folder",
    "contract": {
      "inputBindings": {"folderId": "/input/folderId"},
      "inputSchema": {
        "type": "object",
        "required": ["folderId"],
        "properties": {"folderId": {"type": "string"}},
        "additionalProperties": false
      },
      "outputSchema": {"type": "object", "required": ["id", "name"]}
    }
  }
}
```

All three contract fields are required, and no others are accepted; an empty `inputBindings` sends an empty object. The tool's output must be an object matching `outputSchema`; it becomes `/nodes/read_folder`. An executed effect is not rolled back if its output fails the schema. A call that waits for approval or is rejected stops the run; so does a failed one without `onError`. No call is retried automatically.

## Human waits

A `WAIT` node pauses the graph for a typed answer from the run's owner. It creates no task and calls no model.

```json
{
  "key": "approval",
  "type": "WAIT",
  "options": {
    "wait": {"prompt": "Approve the prepared result?"},
    "contract": {
      "inputBindings": {"prepared": "/nodes/prepare/result"},
      "outputSchema": {
        "type": "object",
        "required": ["approved"],
        "properties": {"approved": {"type": "boolean"}},
        "additionalProperties": false
      }
    }
  }
}
```

Other branches finish their active work before the run pauses. The owner sees the prompt, the projected input and a form for `outputSchema`; the answer is validated and becomes `/nodes/approval`, and the run continues without repeating completed nodes. Several pending waits are answered individually. Routing after a `WAIT` must be deterministic. A `WAIT` is a pause inside one run, not a business approval: use a [task definition](task-definitions.md) when the decision must be recorded, assigned or audited as business work.

## Compact results for review nodes

A suggestion or validation node that receives an existing business artifact can use `contract.resultFromInput` (a pointer into the bound inputs) and list only the fields it may change in `contract.resultUpdatePaths`; an empty list makes the artifact immutable. The runtime asks the model for a compact patch, rebuilds the full result and validates it against the original `outputSchema`. Bind only the input fields the node needs. Optional document additions proposed by agents are configured on the [document generation](document-generations.md) workspace, not in the graph.

## Connects to

- [Agents](agents.md) — `AGENT` and `TOOL` nodes run declared agents by `agentKey`; an agent's `options.conversationGraphKey` runs a graph per conversation turn.
- [AI configuration](ai-configuration.md) — graphs need `langGraph` enabled.
- [Document generations](document-generations.md) — preparation steps and review/editor/feedback graphs reference graphs by `graphKey`.
- [Tool policy](tool-policy.md) — node tool modes narrow the agent's tools within the tenant policy.
- [Task definitions](task-definitions.md) — use tasks, not `WAIT` nodes, for assigned and audited human decisions.
