---
title: "Validation, evidence and delivery"
description: "What each check proves, how to run it with the mozaik CLI or in the web Studio, and how to report it."
---

Each check proves something different. Run the ones your
[authoring environment](authoring-environments.md) offers, and report each separately.

| Layer | What a pass establishes | What it does not establish |
| --- | --- | --- |
| Structural | Files parse and match the selected schemas | Correct references, live deployment support or business correctness |
| Semantic | The tenant accepts composition, references and implemented package rules | Every runtime/provider behavior or safe migration |
| Environment readiness | The named live checks accept identities, credentials/references and prerequisites | Successful external calls or the intended business outcome |
| Behavioral | The explicitly run scenario produced its asserted result | Untested variants, other tenants or blanket production qualification |
| Activation compatibility | The stored version passes the live activation review against the active one | Reversal of past external effects or implicit user approval |

Report PASSED, FAILED, NOT_RUN, UNAVAILABLE or STALE for each relevant layer. Keep
local and live results separate. Preserve raw validator codes, paths and messages;
use the schema and source file to identify the offending JSON pointer. When a
validator does not return an exact pointer or correction, say so instead of inventing
one.

## With the mozaik CLI

| Layer | Command |
| --- | --- |
| Structural | `mozaik validate --local`, or the first half of `mozaik validate` |
| Semantic | `mozaik validate` with a tenant connected: the tenant validates the configuration |
| Environment readiness and activation compatibility | `mozaik push`, then `mozaik review` for the stored version |
| Behavioral | A test case run through the [Admin cycle](admin-cycle.md), only when the user asks for it |

1. Run `mozaik validate` before and after each change. Fix what it reports and run it again.
2. `mozaik push` stores a new inactive version. Pushing is not activating.
3. `mozaik review` shows what activating it would change and what blocks it. A later push
   makes that review stale. Each `changes:` line is one concept (dashboards, dashboard
   metrics, case types, forms, organization units, ...) with its definitions added (`+`),
   removed (`-`) and changed (`~`), and names them; `--json` lists every key. An app counts
   as changed when its bundle files change, not only its descriptor.
4. `mozaik activate` is the user's decision. It reviews again and asks them to confirm.

The `validation_read` MCP tool adds a layered summary and suggested next steps to the
tenant's findings without replacing them.

## In the web Studio

1. Inspect local files and run `mozaik-validate` in Build mode before/after edits.
2. Review the diff. **Save draft** uploads changes to this private server draft;
   this is not activation. Revision conflicts require reconciliation, not overwrite.
3. **Validate** saves changes, validates the package and obtains a live activation
   review. Later edits make that review stale. Read findings through the UI or
   `validation_read`. A missing provider or unrun scenario stays unverified.
4. Run only the user-authorized behavioral checks in an available Test environment.
5. **Activate** or the configured Production promotion control is separate and
   needs the applicable authorization and current reviewed revision/hash/base.

Plan mode may inspect existing findings but cannot run the shell validator or edit
configuration. Saving files in the editor, saving a draft and activating it are
three different operations.

## Checklist

- Read the selected module manifests to locate sources and resources.
- Report each layer's outcome separately; a check you could not run is NOT_RUN or
  UNAVAILABLE, never PASSED.
- Never claim acceptance from a passing test, or activation from local edits.
- For schedules, read [Tenant schedules](../concepts/schedules.md). Check trigger
  requirements, time and cron parsing, action availability, input and execution
  identity. Structural validation cannot prove firing; report manual dispatch and
  automatic occurrence evidence separately.
