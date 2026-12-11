---
title: "Authoring environments"
description: "What each place you author from can do: Claude Code with the mozaik CLI, offline, or the web Studio."
---

Configurations are authored from one of three places. Use only the tools the current one
actually offers; a tool that is not listed is not available, and a check it cannot run is
reported as not run, never as passed.

## Claude Code (the CLI and the admin MCP)

`mozaik kit install` puts these skills in `.claude/skills`, this kit under
`.mozaik-authoring/<digest>` and a managed block in `CLAUDE.md`. Once `mozaik tenant login
--api-url <tenant API>` has chosen a tenant (it asks when the user has several), it also adds
the `mozaik` server: that tenant's admin MCP endpoint, signed in
as the user through the tenant's own sign-in (`/mcp` → Authenticate; PKCE, no stored secret).
The tools act with that user's tenant role, so their permissions apply unchanged.

- Edit package files with native tools and run `mozaik validate` before and after.
  It checks structure and schemas locally, then, once a tenant is connected, has the
  tenant validate the package; only the tenant's verdict counts. `--local` skips it.
- `mozaik status` says in seconds whether this checkout is the ACTIVE version, a
  STORED one or CHANGED, and lists the files changed since the active version. Use it
  instead of comparing definitions one by one through the MCP tools.
- `mozaik push` uploads the checkout as a new inactive version and prints its
  configuration id. The CLI commands use the CLI's own sign-in (`mozaik tenant login`,
  once). Do not send packages as base64 through `validate_package` or
  `push_configuration` from a checkout.
- Use `list_configurations` / `get_configuration` to confirm the tenant and active
  revision before any mutation. The tenant is the `X-Tenant-Id` in `.mcp.json`;
  if the user names another tenant, stop and ask them to reconfigure.
- Follow the [Admin cycle](admin-cycle.md) for review and activation after
  `mozaik push`. Pushing never activates. Activation, starting cases and completing
  tasks happen only on the user's explicit request for this tenant.
- From a checkout, `mozaik seed --dry-run` shows the people and groups the pushed
  version seeds that the tenant lacks, and the dataset tables and
  [document sets](document-imports.md) the project's `seed` in `mozaik.json` would load or
  replace; `mozaik seed` asks before applying them, so
  suggest the user runs it, and pass `--yes` only when they ask you to seed.
- From a checkout, `mozaik review` shows what activating the pushed version would
  change. `mozaik activate` asks the user to type the version label in their terminal;
  suggest they run it themselves, and pass `--yes` only when they ask you to activate.
- A tool that is not listed is not available; report it, do not invent a fallback.
  A sign-in that is required or expired is a limitation to report, not a failure
  to work around with tokens or credentials.

## Offline

`mozaik validate --local` checks structure and schemas against the schemas the kit carries
(`contracts/`), and the files outside the modules the tenant would refuse. Without a tenant,
references, composition, readiness, authorization and activation stay unverified: say so.
Processes are among them: only the tenant checks a BPMN file against the supported subset and
the BPMN 2.0 schema (`bpmn.unsupported`, `bpmn.schema.invalid`), so run `mozaik validate`
after editing one.
Never copy credentials into the configuration.

## The web Studio

The web Studio gives its assistant a private draft copy of the configuration and its own tools.

- Read/edit the private package with native file tools. Files and the assistant
  share it; unsaved editor buffers block new agent turns and save/review operations.
- Run `mozaik-validate` at the package root in **Build** mode. This is the installed
  Platform Java validator, not a browser-only schema checker. **Plan** cannot run
  shell commands or edit package definitions; switch to Build for implementation
  or ask the user to use Studio's Validate control.
- `authoring_environment_read` reports installed kit/runtime identities, whether
  they match, exposed authoring tools and test-environment availability.
- `authoring_contract_read` returns the backend's `get_authoring_contract` result;
  use its supported concept selector and JSON Pointer for bounded schemas.
- `workflow_actions_read` and `agent_tools_read` return registered deployed catalogs.
  Actions currently expose schema reference IDs, not their schema bodies. Some
  agent output schemas are open objects. Neither proves fields for concrete typed
  bindings; obtain an authoritative schema or report the missing contract. Their
  presence is platform support, not a grant to execute every operation.
- Local files establish what this draft configures. `configuration_read`,
  `integration_readiness_read`, `runtime_status_read` and `activation_plan_read`
  establish specific server facts. Readiness is not an end-to-end provider test.
- `api_catalog_read` lists this read-only bridge's tools. Use `context_read` and
  scoped diagnostic tools for actual tenant records.
- **Save draft** uploads working changes. **Validate** runs local semantic validation
  and obtains a live review of the saved revision. **Activate** is an explicit,
  authorized UI operation; the read-only MCP cannot activate or save.
- Only when `mozaik_test` tools are advertised can the user-authorized bounded Test
  loop run. If absent, report behavioral verification NOT_RUN/UNAVAILABLE and offer
  concrete manual steps. Never silently use Production as a test environment.

The Studio's tools do not include arbitrary backend requests, credentials or
unrestricted production mutations. Native file tools and the UI are the
fallbacks; a missing live capability remains a limitation.

## Three distinct facts

1. **Supported**: the deployed registry advertises the operation and contract.
2. **Configured**: this package/agent selects the definition, connection or tool.
3. **Available now**: required permissions, identities, credentials and dependencies
   are satisfied for this actor and revision. An actual provider call may still fail.

Compare the kit and runtime contract identities. Different bundle digests with
`sameSchemas: true` can be a documentation-only update: report both identities,
but do not block authoring or downgrade the new kit solely for that difference.
`sameSchemas: false` requires checking the affected deployed contracts; unknown
schema equality is not compatibility proof. Use deployed contracts for runtime
claims and request an authorized refresh when needed. Never interpret a newer
local schema as proof that an older running server implements it.

Contract reads are compact by default. Use `authoring_contract_read` with
`concept: "schedules", pointer: "/schema"` for only that schema. Use `/kit`,
`/concepts` or `/contracts` for a specific metadata section; `/contracts/files`
selects the deployed file hashes. These pointers describe tool arguments, not
literal shell commands. An unsupported concept must not be invented.

## Version identity

The authoring kit ships with the platform contracts and has no independent release
counter. The build generates its `version` from the contracts artifact version and
its `platformRevision` from the same platform Git revision. Default checkout builds
use `<release>+<revision>`; release builds can supply an explicit artifact version.
The deployed platform's contracts descriptor is authoritative for the kit it ships.
Package and module API versions describe file-format compatibility and remain
independent of release numbers.

The bundle's content digest includes this generated identity and all contract and
guidance resources. Local edits can therefore change the digest without changing
the platform release. Compare digests and schemas, not version ordering alone.

Tool names below are capabilities, not commands to invent. Inspect the actually
advertised tools first. Workspace instructions choose the current profile; when a
tool is absent, use its documented fallback and state what remains unverified.
