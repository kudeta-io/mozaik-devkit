---
title: "Tool policy"
description: "Tool policy controls which registered tools are available and whether they require approval."
---

**Concept key:** `toolPolicy`. **Source:** a directory selected by `definitions.toolPolicy`.

Tool policy controls which registered tools are available to the tenant's agents and whether they require approval. Use it to permit safe retrieval while keeping document changes, task creation or external actions behind explicit approval. Do not use it to shape one agent's toolset: that is the agent's own `enabledTools`.

Each entry names one exact tool, by its qualified name (`documents.read`) or its older executable name (`read_document`); patterns are not accepted here. Remote MCP tools are named `mcp.<connection>.<alias>` and must exist in the configuration's MCP connections. A named tool that does not exist blocks the activation plan (`tool.unknown`), and activation fails with `TOOL_POLICY_TOOL_MISSING`; it is never dropped silently.

Once the configuration declares any entry, the policy acts as the tenant's allowlist for built-in tools: a built-in tool that is not listed as enabled is unavailable to every agent, including a tool a later platform release adds, and a tool removed from the policy is disabled at the next activation. A tenant whose configuration has no tool policy gets every built-in tool. Agent allowlists can narrow this policy but cannot create a missing tool or override a tenant denial. To give a tool to some agents only, list it in those agents' `enabledTools`; a policy entry has no per-agent field. The example makes document reading available; the acting identity and knowledge scope still determine which documents can be read.

**Example file:** `src/tool-policy/example.json`.

**Example schema:** [toolPolicy-tools.schema.json](../../contracts/schema/definitions/toolPolicy-tools.schema.json).

```json
{
  "name": "documents.read",
  "enabled": true,
  "requiresApproval": false
}
```

## Fields

- `name`: the exact tool name.
- `enabled`: whether agents may use the tool (default `true`).
- `requiresApproval`: whether each call waits for a person's approval (default `false`).
- `description`: a note for reviewers.

**Keep the boundary clear.** This is tenant-wide policy and does not belong in a standalone module; the configuration owns it. Approval requirements, permissions and read/write classifications are platform safeguards; prompt language cannot disable them. If agents use optional [shared skills](shared-skills.md), do not disable `load_skill` and `read_skill_resource` here.

Full contract: [toolPolicy schema](../../contracts/schema/modules/tool-policy.schema.json).

## Connects to

- [Agents](agents.md) — an agent's `enabledTools` can only narrow what this policy enables.
- [Agent graphs](agent-graphs.md) — graph nodes narrow further with `toolMode`; they cannot restore a tool the policy disables.
- [Integrations](integrations.md) — `mcp.<connection>.<alias>` entries name tools declared on an MCP connection.
- [Shared skills](shared-skills.md) — optional skills load through the `load_skill` and `read_skill_resource` tools.
