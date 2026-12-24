---
title: "Apps"
description: "An app is a small web page shipped in the package and opened inside the workspace, for visualisations the built-in dashboards do not draw."
---

**Concept key:** `apps`. **Source:** a directory selected by `definitions.apps`; bundle files live under `apps/<name>/` in the module directory.

An app is a small web page shipped in the package and opened inside the workspace, for visualisations the built-in dashboards do not draw. It runs in a sandbox with no network access and reads data only through the named dataset queries its `permissions` list; every request runs as the person viewing it. Use a dashboard or view when the platform already shows what you need: a dashboard charts a dataset query's numbers (totals, per month, per group) without an app, see [Metrics over a dataset](dashboards.md#metrics-over-a-dataset). Choose an app for interaction, custom layouts or row-level detail that must follow each viewer's dataset grant.

Declare `"apps": "src/apps"` in a module's `definitions`, put one JSON object per app in
`src/apps/`, and put the files under `apps/<name>/` in the module directory.

**Example file:** `src/apps/example.json`.

**Complete example package:** [dashboard-package](../../examples/dashboard-package/package-manifest.json)
has an app, `monthly_intake`, over a dataset's named query: its files under
`modules/base/apps/monthly_intake/` are a working skeleton to copy.

**Example schema:** [apps-apps.schema.json](../../contracts/schema/definitions/apps-apps.schema.json).

```json
{
  "key": "bi.revenue",
  "name": "revenue",
  "title": "Revenue",
  "description": "Billed revenue by month and client",
  "apiVersion": 1,
  "entry": "index.html",
  "files": ["index.html", "app.js", "app.css", "mozaik-app-sdk.js"],
  "surfaces": ["page"],
  "permissions": {
    "datasets": [{ "dataset": "bi.gold", "queries": ["revenue_by_month", "top_clients"] }],
    "storage": true,
    "downloads": true,
    "links": ["https://outlook.office.com"],
    "services": ["office.prepare-letter"],
    "tasks": ["office.review"],
    "taskUpdates": ["office.review"]
  }
}
```

`name` is the app's address (`/apps/revenue`) and must be unique in the package. Elsewhere in the
package (a space menu's `appKey`, an `app` grant) refer to the app by its definition `key`;
composition turns it into the name.

Every member sees an app until it is restricted, either by an `access` list in its definition or
by an `app` grant (`read`) in the [authorization](authorization.md) policy; from then on only
owners, tenant administrators and the allowed subjects see and open it. The two are the same rule:
composition turns the list into an `ALLOW read` grant on the app, and a `DENY` grant still wins.

```json
"access": [
  { "type": "role", "key": "bi.controller" },
  { "type": "department", "key": "office.finance" }
]
```

Subjects are `user` (an organization person key), `team`, `group`, `department`, `role` (a
business role), `tenantRole` or `alias`, as in a [space's list](spaces.md#who-sees-a-space-and-its-menu);
activation fails with `access.organizationKey.unknown` when a person or unit key is neither on the
tenant nor seeded by the package. The app's own grant is what counts: a space menu item that places
the app can be hidden from more people, but it never lets anyone open the app, and opening the app
from a space needs no access to that space. The data an app shows is protected separately by its
datasets' `dataset` grants, so grant both. `files` lists
every file, relative to `apps/<name>/`. Allowed types are html, js, mjs, css, json, svg, png, jpg,
webp and woff2, at most 2 MB per file, 5 MB and 100 files in total. Markup and styles cannot refer
to other origins: bundle every script, font and image. `apiVersion` is the host bridge the app was
written against; only `1` exists.

`surfaces` accepts only `page`: an app opens as a full page at `/apps/<name>`. It cannot be placed
inside a dashboard, a view or a record's screen; where a dashboard is needed, use its built-in
widgets.

`icon` names the app's icon in the space menu, the menu organizer, breadcrumbs and the app's page
header. It uses the same icon names as space menu groups; any other name, or none, shows the
standard app icon (`app-window`). The names:

`folder-open`, `users`, `user-round`, `scale`, `landmark`, `building-2`, `house`, `network`,
`shield-check`, `bot`, `calculator`, `receipt`, `wallet`, `briefcase-business`, `file-text`,
`heart-pulse`, `graduation-cap`, `globe-2`, `layers`, `settings`, `chart-no-axes-combined`,
`calendar-days`, `clipboard-list`, `archive`, `book-open`, `car`, `factory`, `handshake`, `leaf`,
`mail`, `package`, `shopping-bag`, `truck`, `wrench`, `lightbulb`, `lock-keyhole`, `files`,
`folder-kanban`, `workflow`, `grid-2x2`, `search`, `list-filter`, `star`, `circle-check`,
`circle-alert`, `clock`, `timer`, `calendar-check`, `flag`, `target`, `chart-column`, `chart-pie`,
`coins`, `credit-card`, `banknote`, `file-check`, `file-search`, `file-warning`, `file-pen-line`,
`file-clock`, `clipboard-check`, `list-todo`, `message-square`, `send`, `phone`, `contact`,
`badge-check`, `key-round`, `server`, `database`, `app-window`, `hard-drive`, `monitor`, `cpu`,
`code`, `git-branch`, `laptop`, `printer`, `headphones`, `wifi`, `map-pin`, `plane`, `ship`,
`train-front`, `warehouse`, `boxes`, `tags`, `circle-help`.

Full contract: [apps schema](../../contracts/schema/modules/apps.schema.json).

## What an app can do

An app runs in a sandboxed frame served from its own origin. It has no cookie, no token and no
network access: requests from the page itself are blocked. It talks to the workspace only through
the bridge that the [Mozaik app SDK](#the-mozaik-app-sdk-mozaik-app-sdkjs) opens, and the workspace runs each request **as the person viewing the app**, so an app can
never see more than that person may. Anything not listed in `permissions` is refused.

- `datasets`: the named queries of a dataset the app may run. Declare them on the dataset
  (`queries`, see the Datasets guide). Name a dataset by its definition key (or its runtime
  name); your app's code calls queries by the runtime name (`datasets.query("gold", …)` for the
  dataset `bi.gold` named `gold`). An app never sends SQL.
- `storage`: small per-user settings, at most 512 KB per person and app.
- `downloads`: the app may offer the viewer a file to save, such as a CSV export.
- `links`: the https origins the app may open in a new tab, such as `https://outlook.office.com`.
  Each entry is an exact origin, without a path; an address on any other origin is refused.
- `services`: the [services](services.md) the app may list and start, by key. The service's own
  input form, roles and spaces still apply.
- `tasks`: the [task definitions](task-definitions.md) whose tasks the app may list, read and
  complete, by key. The viewer's own access to each task still applies, and a task is completed
  only with one of its declared outcomes.
- `taskUpdates`: the task definitions, among `tasks`, whose open tasks the app may also change
  with `tasks.update`. Listing a definition in `tasks` alone never lets an app change its tasks.

A file, a link or a start is never made silently. The workspace shows a bar above the app with the
file's name and size, the full address, or the service and the title of the work, and the viewer
clicks **Save file**, **Open link** or **Start**, or **Cancel**. Completing a task needs no extra
confirmation: the viewer chose the outcome in the app. An app may make at most 20 starts and
completions a minute.

### The Mozaik app SDK (`mozaik-app-sdk.js`)

Every app needs the **Mozaik app SDK**, the single file `mozaik-app-sdk.js`. It is the only way
an app reaches the workspace, and an app without it has no data. The kit ships it as
`runtime/sdk/mozaik-app-sdk.js`. Copy that file unchanged
into `apps/<name>/`, list it in `files`, and load it before your own script:

```html
<script src="mozaik-app-sdk.js"></script>
<script src="app.js"></script>
```

The SDK defines `window.mozaikConnect()`, which resolves to:

- `datasets.query(dataset, name, params, rowLimit)` and `datasets.queries(dataset)`, with the
  dataset's runtime name. A query result
  has `columns`, `rows`, `rowCount`, `truncated` and `elapsedMs`, at most 10,000 rows per call. A
  query that PostgreSQL refuses fails with its reason, for example an unknown function.
- `storage.get(key)` and `storage.set(key, value)`.
- `host.resize(height)` and `host.navigate(path)`, which accepts only `/apps/...`, `/datasets/...`,
  `/tasks/<id>` and `/home`.
- `host.download(name, content, options)`: `content` is text, an `ArrayBuffer` or typed array, or
  base64 with `{ encoding: "base64" }`. The type follows the extension: `csv`, `json`, `txt`, `pdf`,
  `png`, `jpg` or `xlsx`, at most 10 MB.
- `host.openExternal(url)`: an https address on one of the `links` origins.
- `services.list({ space })`, `services.start(key, input, { space, title, requestId })` and
  `services.run(runId)`. `space` is a space key, for services placed in spaces. A start resolves
  to `{ runId, requestId }` once accepted; `services.run` then tells its `status`, and accepting a
  start does not mean the work is done. A start is made once per `requestId`: keep the one you
  got and pass it again to retry without starting twice.
- An app cannot read cases: not their list, start input, business data or stage. A page that
  must show case data (an onboarding overview with start dates) is a CASE [view](views.md) in a
  space, or an app built from the tasks of those cases, each task carrying what it needs in its
  title or form.
- `tasks.list(definition, { view, limit })`, `tasks.get(taskId)` and
  `tasks.complete(taskId, outcome, { comment, input, formRevision })`. `view` is `mine` (assigned
  to or claimed by the viewer, the default), `available` (waiting in the viewer's groups and
  queues), `all` or `finished`. The first three list open tasks only; `finished` lists the
  completed, rejected and cancelled ones the viewer may see, last changed first, so a page that
  reports on past work reads both `all` and `finished`. A task carries its `outcomes`, `completable` and `form`. A task with a `form`
  is completed with the viewer's `input` and the `form.revision` it was read with; the input is
  validated against the form. A task a case or another engine owns has `completable: false`: its
  own screen applies the case's rules, so open it with `host.navigate("/tasks/" + task.id)`.
  Completing a task that is no longer open, or whose form changed meanwhile, rejects with
  `error.code === "conflict"`: reload it and let the viewer decide again.
- `tasks.update(taskId, changes, revision)` changes an open task of a definition in
  `taskUpdates`. `changes` holds any of `title`, `description`, `severity` (`info`, `success`,
  `warning`, `danger`), `dueAt` (an ISO date-time, or null) and `assignee` (`"me"`,
  `{ user: id }`, `{ group: key }` or `{ queue: key }`). `revision` is the task's `revision` as
  read; the result carries the new one. A task changed meanwhile, or no longer open, rejects with
  `conflict`: read it again and show the viewer the current task, never resend the change blindly
  (that would overwrite a colleague's edit). Reassigning needs the viewer's own right to reassign the
  task (`forbidden` otherwise), a due date cannot change on a workflow's user task or a task
  with an SLA (only on tasks made with `platform.task.create` or by hand), and a case's
  tasks change in the case. The task's history records each change, made by the viewer.
- `context`: the `locale`, the `theme` (`light` or `dark`) and the `viewer`, `{ id, displayName }`.
  Use the viewer for "my items" filters and greetings; queries already run with the viewer's
  access, so the id is not a security check.
- `onContextChange(listener)`: calls `listener(context)` when the context changes while the app
  is open, such as when the viewer switches the workspace theme or language, and updates
  `context`. It returns a function that removes the listener. An app that styles itself from the
  theme follows it this way instead of keeping the one it opened with:

  ```js
  document.documentElement.dataset.theme = mozaik.context.theme;
  mozaik.onContextChange((context) => {
    document.documentElement.dataset.theme = context.theme;
  });
  ```

  The workspace sends the change as a `mozaik:context` message without an id; an app with an
  older copy of the SDK ignores it and keeps its first theme until it is opened again.

Every call rejects with an `error.code` that apps can rely on: `invalid_request`, `unsupported`,
`forbidden`, `not_found`, `conflict`, `rate_limited`, `too_large`, `cancelled` or `failed`. The
message is for people and can change. The types are in the kit's
`runtime/sdk/mozaik-app-sdk.d.ts` and the messages in
[mozaik-app-bridge.schema.json](../../contracts/runtime/sdk/mozaik-app-bridge.schema.json).
Within `apiVersion` 1 the SDK only grows: ignore result fields you do not know, and a method
added later answers `unsupported` on an older workspace.

The workspace also tells the viewer when an app fails: a failed call (except a `cancelled` one)
shows a short notice naming the app, and the SDK reports an uncaught error or an unhandled
rejection in the app, which shows the same notice. Repeats of one message count on one notice.
The call still rejects in the app. An app that shows its own errors connects with
`mozaikConnect({ handlesErrors: true })`: the workspace then stays quiet about failed calls,
and only reports those the app leaves unhandled. An app bundled with an older copy of the SDK
gets the notice for failed calls, but reports uncaught errors only once its copy is refreshed.

`host.download`, `host.openExternal` and `services.start` resolve once the viewer accepts, and
reject with `error.code === "cancelled"` when they decline. Call them from a click handler, so the
viewer expects the bar:

```js
button.addEventListener("click", async () => {
  const csv = rows.map(r => r.join(";")).join("\n");
  try {
    await mozaik.host.download("tasks.csv", "\uFEFF" + csv);
  } catch (error) {
    if (error.code !== "cancelled") showError(error.message);
  }
});
```

## The page's environment

An app file is served with a strict Content-Security-Policy and runs in a frame sandboxed with
`allow-scripts` only. Pages written for an ordinary browser tab, such as a Claude artifact, usually
need changes:

- **Scripts and styles come from files in the bundle.** Inline `<script>` and `<style>` blocks,
  `on…=` handler attributes, `eval` and `new Function` do not run. Put the code in `app.js` and the
  styles in `app.css`, and attach handlers with `addEventListener`.
- **No `style="…"` attributes.** Markup inserted with `innerHTML` keeps its `style` attributes,
  but the browser ignores them. Use classes, set `element.style.left = …` after inserting the
  markup, or use SVG attributes (`x`, `width`, `fill`), which are not styles.
- **Nothing from other origins.** Fonts, CDN scripts (jsPDF, html2canvas, chart libraries) and
  images must be copied into the bundle and listed in `files`. `data:` and `blob:` images work.
- **No browser storage, popups, dialogs, downloads, forms or clipboard.** The frame has an opaque
  origin, so `localStorage` and `sessionStorage` throw; use `storage.get/set`. `window.open`,
  `target="_blank"` links, `alert`, `confirm` and `prompt` are blocked, and so is downloading a
  file directly: use `host.openExternal` and `host.download`. A form is never submitted: handle the
  button's `click` instead of the form's `submit`. `navigator.clipboard` is not available.
- **No network.** `fetch`, `XMLHttpRequest` and WebSockets are refused (`connect-src 'none'`); all
  data comes through `datasets.query`.

## What an app cannot do

The bridge has no other methods than those listed above. An app therefore cannot:

- **write data directly.** It can start the services, complete the tasks and change the tasks it
  is granted, and nothing else: it cannot change dataset rows or records, a task's status or
  workflow variables, delegate tasks, change a case's tasks, or start a workflow without a service. `storage` is per person, so it cannot hold state that colleagues
  share. When people edit the data, model it as [entities](entity-types.md) and
  [saved views](views.md), and let the app start the service or complete the task that does it.
- **call connectors, mail, agents or models.** Do that work in a workflow or an
  [agent](agents.md) whose results are stored where the app can read them.
- **open sites, hand over files or start work without asking.** Every external address, file and
  start goes through the viewer's confirmation, and only to the origins, types and services
  listed above.

Report each of these as a platform gap when a request needs it; do not simulate it in the page.
To turn an existing single-page tool into an app, follow [Converting a web artifact into an
app](../how-to/converting-artifacts.md).

## Checking an app

An app is only known to work once someone has seen it draw real data in the workspace. Check it
in this order, and report what you could not check.

1. **The local check.** `mozaik validate` fails when a file listed in `files` or the Mozaik app
   SDK is missing, and prints a `warning:` with the line for each pattern the sandbox breaks
   (inline scripts and styles, `style="…"`, `on…=` handlers, `localStorage`, `fetch`,
   `window.open`, `target="_blank"`, direct downloads) and for each call the `permissions` do not
   grant: `datasets.query`, `services.start` and `tasks.list` with a key written as a string, or
   as a constant declared in the same file (`const DATASET = "intake"`), and `storage`,
   `host.download`, `host.openExternal`, `tasks.update` without their permission. The tenant
   accepts a bundle with warnings, but it will not work as written: fix every one. The check
   reads patterns, not the program: it does not run the page, resolve keys computed at run time,
   or run the queries.
2. **The queries.** The tenant check reads each named query's tables, functions and parameters,
   but PostgreSQL errors only appear when it runs. After activation run each one as the app will:
   `mozaik dataset query <dataset> <query> --param name=value`.
3. **The page.** Activate the package and open the app in the workspace at `/apps/<name>`, or
   from the space menu that places it. It draws its data, its empty state when the dataset has no
   rows yet, or its error.

Typical failures and what they mean:

- **A blank frame.** No script of the app ran, or it ran and showed nothing: the SDK is not
  loaded (`mozaik-app-sdk.js` missing from `files` or loaded after `app.js`), `mozaikConnect()`
  is never called, or a script error stopped the page. `mozaikConnect()` rejects after 10 seconds
  when the page is not opened inside the workspace.
- **`forbidden`.** A call the `permissions` do not list: a query not granted, `storage` or
  `downloads` not set, a service or task definition not listed. The viewer may also lack the
  dataset's `read` grant.
- **`failed` with PostgreSQL's reason.** The query ran and PostgreSQL refused it, for example
  an unknown function, a type mismatch or an untyped null parameter. Fix the SQL in the dataset
  and activate again.
- **Content-Security-Policy errors in the browser console.** Inline code, inline styles or a
  script, font or image from another origin. They are the patterns the local check warns about.

Always render an error state that shows `error.code` and `error.message`, as the example app does,
so a failure is visible to the viewer instead of a blank page. Show a loading state until the
first answer and an empty state when a query returns no rows; never pass a value read from an
empty result (such as the last of no years) as a query parameter, which the workspace refuses.

If you can drive a browser, open the app and look at it, and at the console. If you cannot, ask
the user to open `/apps/<name>` and tell you what they see. Never report an app as verified from
the local check or its queries alone: say which screens nobody has seen yet.

## What activation does

Activating the package replaces the tenant's apps with the ones in it: an app removed from the
package disappears. Apps hold no tenant data. Who sees the app follows its `access` list and its
`app` grants (every member when neither names it); what the app shows is decided by the viewer's access to the
datasets it queries.

**Keep the boundary clear.** An app is presentation over data the viewer may already read. It is
not a place for business rules, data storage shared between people, or integrations; model those
as datasets, entities, services and workflows, and let the app read and start them.

## Connects to

- [Datasets](datasets.md) — `permissions.datasets` names a dataset by its definition key (or its runtime name) and the named `queries` the app may run.
- [Services](services.md) — `permissions.services` lists the services the app may start.
- [Task definitions](task-definitions.md) — `permissions.tasks` and `taskUpdates` list the task definitions whose tasks the app may read, complete and change.
- [Spaces](spaces.md) — a space's navigation `appKey` node places the app in a menu.
- [Dashboards](dashboards.md) — use a dashboard instead when built-in widgets show what you need.
