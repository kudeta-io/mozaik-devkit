---
title: "Services"
description: "A service describes an outcome users can start: prepare a letter, submit a request or launch a process."
---

**Concept key:** `services`. **Source:** a directory selected by `definitions.services`. Older packages may select the same directory as `definitions.offerings`, a deprecated alias; new packages use `services`.

A service describes an outcome users can start: prepare a letter, submit a request or launch a process. Use it to present meaningful work in Start work rather than exposing technical workflow names. Do not use it to model the work itself: that is the case type or BPMN process it starts.

Services carry a title, description, steps, participants, space placement and an execution binding. The example starts a configured case type.

**Example file:** `src/services/example.json`.

**Example schema:** [services-services.schema.json](../../contracts/schema/definitions/services-services.schema.json).

**Complete example package:** [purchase-request-package](../../examples/purchase-request-package/package-manifest.json).

```json
{
  "key": "office.prepare-letter",
  "title": "Prepare a letter",
  "description": "Draft, review and approve correspondence.",
  "category": "Correspondence",
  "icon": "file-pen",
  "spaceKeys": [
    "office.correspondence"
  ],
  "execution": {
    "kind": "CASE",
    "caseTypeKey": "office.letter-case"
  }
}
```

## Fields

- `execution`: what a start creates. `CASE` with `caseTypeKey` starts a configured case type; `GENERAL_CASE` starts a general case; `PROCESS` with `definitionKey` (a BPMN definition's `processKey`) starts a process, optionally with `inputSchema`, `initialInput` and `inputBindings`.
- `spaceKeys`: the spaces whose Start work catalog lists the service. Leave it out for a service everyone may start from anywhere. A service limited to spaces is only listed and started within one of them: through the MCP, `list_spaces` gives the space ids, `list_services` without a space names them in `spaceServices`, and `get_service` and `start_service` need that `spaceId`.
- `allowedRoles`: tenant membership roles that may see and start it; omitted or empty means every member.
- `category`, `icon`, `order`, `enabled`: catalog grouping, icon, position and availability. `icon` is one of `file-pen`, `users`, `file-text`, `check-circle`, `folder`, `briefcase`, `house`, `shield-check`. This closed list is the services' own: spaces, views, document types and every other `icon` take a key from the [icon catalog](../../catalogs/icons.json) instead, where several of these names differ (`circle-check`, `folder-open`, `briefcase-business`; `file-pen`, `check-circle`, `folder` and `briefcase` are not there).
- `steps`, `participants`, `prerequisites`, `durationLabel`: descriptive text shown before starting. Each step is an object, `{"title": "Compliance check", "description": "..."}` (`description` optional); `participants` and `prerequisites` are lists of strings.
- `aiMode`, `aiDescription`: whether and how the service is AI-assisted, as shown to users.
- `agentAssistance`: an `agentKey` and an `objective`; for a `CASE` service the person starting it can ask that agent to assist the new case with that objective.

**Keep the boundary clear.** The service is a launch description, not the case or process itself. Opening its details does not start work, `durationLabel` is not an SLA, and accepting a start request does not prove the target completed. Placement in a space or a menu does not grant access.

Full contract: [services schema](../../contracts/schema/modules/services.schema.json). More detail: [Business Capabilities](../how-to/business-capabilities.md).

## Connects to

- [Case types](case-types.md) — `execution.caseTypeKey` names the case type a `CASE` service starts.
- [BPMN definitions](bpmn-definitions.md) — `execution.definitionKey` names the process a `PROCESS` service starts.
- [Spaces](spaces.md) — `spaceKeys` places the service in a space; space menus and the New menu reference it by `serviceKey`.
- [Agents](agents.md) — `agentAssistance.agentKey` names the assisting agent.
- [Apps](apps.md) — an app's `permissions.services` lists the services it may start.
