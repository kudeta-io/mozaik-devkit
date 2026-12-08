---
title: "Converting a web artifact into an app"
description: "A Claude artifact, an exported HTML page or a prototype often becomes a Mozaik app."
---

A Claude artifact, an exported HTML page or a prototype often becomes a Mozaik app. The screens and
most of the code carry over. Storage, connectors and model calls do not: the page has to get its data
from datasets, and the shared, editable parts have to move into the platform. Read [Apps](../concepts/apps.md)
and [Datasets](../concepts/datasets.md) first.

Every converted app talks to Mozaik through the
[Mozaik app SDK](../concepts/apps.md#the-mozaik-app-sdk-mozaik-app-sdkjs) (the kit's `runtime/sdk/mozaik-app-sdk.js`):
copy it into the bundle first. It replaces `window.claude`, `fetch` and `localStorage`. The
`monthly_intake` app of the [dashboard-package](../../examples/dashboard-package/package-manifest.json)
example shows the connection, the loading, empty and error states, a query with a parameter, an
SVG chart, a remembered filter and a CSV export in a short `app.js`.

## 1. Inventory what the page uses

Before writing anything, list every outside capability the page relies on, per screen. Search the
source for:

| Look for | What it is |
|---|---|
| `window.claude.use("db")`, `window.storage` | storage shared by everyone who opens the artifact |
| `window.claude.use("user")` | who is viewing |
| `window.claude.use("mcp")`, `callTool(` | connectors: mail, a data warehouse, other tools |
| `window.claude.use("sample")`, `complete(` | calls to a model (summaries, classification, suggestions) |
| `window.claude.use("downloads")`, `new Blob`, `download=` | files handed to the user |
| `localStorage`, `sessionStorage` | per-browser view state (current tab, filters, zoom) |
| `fetch(`, `XMLHttpRequest`, `WebSocket` | network calls |
| `<script src=`, `<link href=`, `@import`, `https://` | fonts and libraries from CDNs |
| `<script>`, `<style>`, `style="`, ` on…="` | inline code and styles |
| `window.open`, `target="_blank"`, `confirm(`, `alert(`, `<form`, `navigator.clipboard` | browser features the app frame blocks; links and files have SDK replacements |

The data an artifact stored is not in its HTML file: the file holds the code and, at most, sample
values. Note which collections exist and what their records contain, because they become tables
or entities.

## 2. Decide where each capability goes

| In the artifact | In Mozaik |
|---|---|
| Business data read through a connector or SQL (`query_gold`, warehouse tools) | Named queries on a dataset ([step 3](#3-turn-free-sql-into-named-queries)). Check the package's datasets first: the data is often already there. |
| Shared collections people only read | Dataset tables filled by an import, or by a feed when they come from a database or API of the office ([step 4](#4-bring-the-data-over)) |
| Shared collections people create, edit, assign or approve | [Entities](../concepts/catalogs.md) with [saved views](../concepts/views.md), [tasks](../concepts/task-definitions.md) and [workflows](../concepts/bpmn-definitions.md). The app does not write records itself: it starts the [service](../concepts/services.md) that does the work and completes the tasks people act on. |
| Buttons that start work ("create request", "launch onboarding") | `services.start(key, input)` with the service key in `"permissions": {"services": [...]}`; the viewer confirms each start. Keep the `requestId` it returns to retry safely. |
| Worklists, approvals and "mark as done" | `tasks.list(definition)` and `tasks.complete(taskId, outcome)` with the task definition in `"permissions": {"tasks": [...]}`. Offer only the task's own `outcomes`, and reload on `conflict`. A case's tasks are completed in the case: link to them with `host.navigate("/tasks/" + id)`. An app cannot read the cases themselves (start data, business data, stage): columns that need them stay empty or move to a CASE view. |
| Editing a task in place (title, priority, due date, owner) | `tasks.update(taskId, changes, task.revision)` with the definition in both `permissions.tasks` and `permissions.taskUpdates`. Map priorities to `severity`. Keep the returned task: its `revision` is the one the next change needs. On `conflict`, reload and show the viewer the current task; never resend the change blindly. A BPMN user task's due date belongs to its workflow, so an editable due date needs tasks made with `platform.task.create`. |
| Per-person view state (`localStorage`) | The Mozaik app SDK's `storage.get/set`, with `"permissions": {"storage": true}` |
| Who is viewing ("me", "my tasks") | `context.viewer` (`id`, `displayName`) from the Mozaik app SDK. Queries already run with the viewer's access. |
| Mail and other connector actions (search, read, send, label) | Not from an app. Incoming mail is [email intake](../concepts/sources.md); actions belong in a workflow or an [agent](../concepts/agents.md) with a provider the package declares. |
| Model calls | Not from an app. An [agent](../concepts/agents.md) produces the summary or score and stores it where the app reads it. |
| Downloads and exports (CSV, JSON, PDF, images, XLSX) | `host.download(name, content)` with `"permissions": {"downloads": true}`; the viewer confirms each file. Build the file in `app.js` (a bundled library such as jsPDF works). |
| Links to other sites (Outlook, other tools) | `host.openExternal(url)` with each origin listed in `"permissions": {"links": [...]}`; the viewer confirms each address. |
| CDN fonts and libraries | Copied into the bundle and listed in `files` (2 MB per file, 5 MB in total) |
| Inline scripts, styles and `style=` attributes | Moved to `app.js` and `app.css` ([the page's environment](../concepts/apps.md#the-pages-environment)) |

Present this mapping to the user before building when a large part has no equivalent: a read-only
app is a different product from an editable board. Report each missing capability as a platform
gap, and never imitate it in the page, for example with fake sample data or buttons that do
nothing.

## 3. Turn free SQL into named queries

An app never sends SQL, but the queries an artifact sends usually keep their shape and only change
values. Each one becomes a [named query](../concepts/datasets.md#named-queries):

1. Find each piece of SQL the page builds, including the parts it adds conditionally.
2. Keep the shape and replace every value the page splices in (search text, dates, ids, a client)
   with a typed `:parameter`. Optional filters become `required: false` parameters
   (`CAST(:p AS text) IS NULL OR ...`).
3. Translate the dialect: `TOP n` becomes `LIMIT` or `rowLimit`, `ISNULL` becomes `coalesce`,
   `+` on strings becomes `||`, `GETDATE()` becomes `now()`, `CONVERT` becomes `CAST`. Qualify
   every table with its dataset (`gold.dim_client`).
4. Declare the query on the dataset that holds the tables, grant it in the app's
   `permissions.datasets`, and call it with `datasets.query(dataset, name, params)`.
5. Replace connector search tools (for example a free-text search over descriptions) with an
   `ILIKE` named query: apps cannot reach full-text `search` columns.

Example, from a client search the artifact sent to its warehouse connector:

```js
// before
const sql = `SELECT TOP 15 client_key, company_name, town FROM gold.dim_client
             WHERE UPPER(company_name) LIKE '%${term}%' ORDER BY company_name`;
mcp.callTool(FABRIC, "query_gold", { sql });
```

```json
{
  "name": "search_clients",
  "sql": "SELECT client_key, company_name, town FROM gold.dim_client WHERE company_name ILIKE '%' || :term || '%' OR town ILIKE '%' || :term || '%' ORDER BY company_name",
  "params": [{ "name": "term", "type": "STRING" }],
  "rowLimit": 15
}
```

```js
// after
const { rows } = await mozaik.datasets.query("gold", "search_clients", { term });
```

Only a query whose tables, columns or sort order the user chooses at run time cannot be ported.
Declare one query per variant instead, or report the gap.

## 4. Bring the data over

Activation creates the dataset tables empty. Loading rows is a separate step after activation, by
someone with dataset write access, with the CLI:

```
mozaik dataset import pilotage tasks tasks.csv            # replaces the table, after confirming
mozaik dataset import pilotage tasks tasks.json --mode upsert
```

A file is CSV with a header row (`--delimiter ";"` for semicolons) or JSON, an array of objects
keyed by column. The CLI sends it in batches, shows what the table holds and asks before replacing
it, and a rerun of the same file is recognised and not applied twice. Rejected rows are listed with
their line and reason; nothing changes when any row is rejected (`--max-rejected N` to allow some).

When the data comes from a system the office runs (a database or an API the artifact reached
through a connector), declare a [feed](../concepts/datasets.md#feeds-filling-a-table-from-your-systems)
on the dataset instead of a one-off import: the platform then keeps the table current. Check it
with `mozaik dataset feed run <dataset> <feed> --dry-run` once the connection's secret is set (`mozaik secret set <key>`; the person types it, never the agent).

Data stored in a Claude artifact has to be exported from the artifact first, for example as JSON
per collection. Import only when the user asks, since it changes tenant data; otherwise state the
step in your report. Do not invent sample rows to make the app look filled.

## 5. Verify and report

- `mozaik validate` and the tenant review check the package, the app declaration and each query's
  tables, functions and parameters. They do not run the queries or the page.
- The local check also reads the bundle. It fails when a listed file or the Mozaik app SDK is
  missing, and it prints a `warning:` with the line for each pattern the sandbox breaks. The tenant
  accepts these, but they do not work: fix every warning in the app you converted.
- A named query only fails on PostgreSQL errors when it is called, and the app is only visible after
  activation. Until then, list the screens and each new query as unverified.
- Before writing a query into the package, try its SQL against the tables the tenant already has:
  `mozaik dataset sql "SELECT … LIMIT 20" --param term=acme` runs it read-only with your access and
  prints PostgreSQL's reason when it fails. After activation, `mozaik dataset query <dataset> <name>`
  runs the named query as an app would. `mozaik dataset list` shows each table's rows and status.
- The check finds patterns, not every case. Read the page against
  [the page's environment](../concepts/apps.md#the-pages-environment) yourself as well, for example
  `setAttribute("style", …)`, dialogs (`alert`, `confirm`), form `submit` handlers and downloads.
- Report the mapping from step 2: what carried over, what moved elsewhere in the package, and what
  is a gap.
- After activation, check the page itself as [Checking an app](../concepts/apps.md#checking-an-app)
  describes. An app nobody has opened is unverified, whatever its queries return.
