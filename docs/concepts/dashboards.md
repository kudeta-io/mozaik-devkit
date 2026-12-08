---
title: "Dashboards"
description: "Dashboards combine metric definitions into an operational view."
---

**Concept key:** `dashboards`. **Source:** a directory selected by `definitions.dashboards`; collections: `metrics`, `dashboards`.

Dashboards combine metric definitions into an operational view. Use them to show open work, incoming volume, overdue items or a weekly service trend without inventing a separate business data model.

Metrics count the records of a saved view (CURRENT counts current matches, WINDOW counts by a declared timestamp within a rolling interval) or take a number from a dataset's named query: a sum, an average, a value per month or per client (see [Metrics over a dataset](#metrics-over-a-dataset)). Dashboard definitions arrange widgets, set space placement and, optionally, reporting periods. The examples count an existing open-task view and display the count. Dashboards are computed when someone opens them; there is no collection schedule to configure.

**Example file:** `src/dashboards/metrics/example.json`.

**Example schema:** [dashboards-metrics.schema.json](../../contracts/schema/definitions/dashboards-metrics.schema.json).

```json
{
  "key": "office.open-work",
  "label": "Open work",
  "viewKey": "office.open-tasks",
  "mode": "CURRENT"
}
```

**Complete example package:** [dashboard-package](../../examples/dashboard-package/package-manifest.json).

**Example file:** `src/dashboards/dashboards/example.json`.

**Example schema:** [dashboards-dashboards.schema.json](../../contracts/schema/definitions/dashboards-dashboards.schema.json).

```json
{
  "key": "office.work-overview",
  "label": "Work overview",
  "spaceKeys": [
    "office.correspondence"
  ],
  "widgets": [
    {
      "key": "open-work",
      "label": "Open tasks",
      "visualization": "NUMBER",
      "metricKeys": [
        "office.open-work"
      ]
    }
  ]
}
```

**Keep the boundary clear.** Aggregates are shared according to dashboard access, not recalculated for each viewer’s record ACL. Publish them deliberately. Record widgets still require source access. A rolling weekly window is not a fixed calendar-week report, and missed historical snapshots are not recreated automatically.

Full contract: [dashboards schema](../../contracts/schema/modules/dashboards.schema.json).

## Operational dashboards

Declare `"dashboards": "src/dashboards"` in a module's `definitions`.
Put individual metric definitions in `src/dashboards/metrics/` and dashboard
definitions in `src/dashboards/dashboards/`. Reference definitions by their keys,
not filenames. The [dashboard-package](../../examples/dashboard-package/package-manifest.json) example is complete.

A metric references one non-interactive, single-scope saved view. `CURRENT`
counts its current matches. `WINDOW` counts matching records whose configured
DATETIME field falls in the half-open interval `[now - windowSeconds, now)`,
shown as hourly bars for windows up to two days and daily bars beyond. Source filters still
apply, including status filters. For “tasks created” use an all-tasks view, not
an open-tasks view that excludes completed records. The timestamp must be a DATETIME
field of the view's scope, as listed in the tenant's view editor. Do not substitute an update
time for a missing completion timestamp. Set the timestamp field with `timestampField`
and the interval with `windowSeconds`, at most 30 days (2 592 000). For "the last 12 months"
use a `CURRENT` metric over a view filtered on `created_at` `gte` `-P12M`, or a dataset query.

`WINDOW` only looks back from now. For a forward-looking count ("certificates expiring in
the next 90 days", "contracts ending within six months"), use a `CURRENT` metric over a view
whose filter is a relative date range, e.g. `{"field":"expiresAt","op":"range","value":{"kind":"relativeDate","offset":"P0D"},"valueTo":{"kind":"relativeDate","offset":"P90D"}}`
(see [Views](views.md)).

A dashboard is computed when someone opens it, and the result is shared by every
viewer for fifteen minutes; refresh recomputes results older than two minutes.
Nothing is polled in the background. A `WINDOW` metric costs two search queries
(one histogram for its bars, one count for the preceding window), a `CURRENT`
metric one count, a grouped metric one aggregate. Current counts cannot be
recomputed for a past day, so the platform keeps one value a day for each (400
days) to draw their trend.

`refreshSeconds`, `retentionDays`, `bucketSeconds` and
`collectionIntervalSeconds` are deprecated: still accepted so existing packages
stay valid, but ignored. Omit them in new definitions.

Widgets
choose `NUMBER`, `LINE`, `BAR`, `BREAKDOWN` or `RECORDS`. A `NUMBER` or
`RECORDS` widget references one metric; `LINE` and `BAR` support up to four.
`BREAKDOWN` displays up to twelve current-count metrics as labeled horizontal
bars, each opening its metric inspector. It cannot combine window metrics.
`RECORDS` embeds the metric's matching records with Explorer sorting and the
shared record inspector; they start in the source view's own `sort` order. It uses the metric's query and requires source-view
access; shared aggregate access alone never reveals the query or records.
Chart series share their time mode and window. A dashboard has at most 24
widgets and 32 distinct metrics. A metric counts one view, and `groupBy` groups only by a
user-id field (below): a count per building or category needs one view and one metric per
value, and a two-way table (building × category) does not fit. Load such data into a
[dataset](datasets.md) and use a dataset metric with `labelColumn` instead. `spaceKeys`
controls dashboard placement. It does not grant dashboard access.

### Shared results and dashboard ACLs

All authorized viewers of a tenant receive the same computed results. Counts use the published source view over tenant records;
they are not filtered by the current viewer's record ACLs. Publishing a dashboard
and granting access therefore explicitly shares its aggregate information.

Grant `read` on the `dashboard` resource through the tenant's existing
`authorization` module. Use the fully qualified dashboard key after composition.
For example, add this grant to a policy file (with the actual tenant role):

```json
{
  "id": "operations-dashboard-read",
  "effect": "ALLOW",
  "subjects": [{"type": "tenantRole", "key": "TENANT_ADMIN"}],
  "resources": [{"type": "dashboard", "key": "base.operations"}],
  "actions": ["read"]
}
```

The same policy model supports `group`, `team`, `department`, `role` and `tenantRole` subjects (there is no `user` subject: grant one person through a group of their own);
principal subjects use their resolved principal IDs. `tenantRole` uses the tenant
membership role. Explicit `DENY` overrides `ALLOW`. No matching grant means no
access, including for administrators. Space access and active tenant membership
are also required. The catalog, navigation shortcuts, direct reads and refresh
action all enforce this rule. Dashboard `read` includes its shared metrics and
refresh; it does not confer record permissions.

Add these grants to the tenant's authorization policy, preserving existing
resource grants. Dashboard-only grants do not enable the legacy document-policy
layer. Existing non-dashboard policies retain their previous behavior; never
replace an existing document policy with a dashboard-only file.

Source-view permissions are unnecessary for seeing shared metric values. They
remain necessary for exposing source queries and opening record drill-through;
Explorer then applies the viewer's record permissions. A viewer's record count
may therefore be lower than the shared metric.

Current-count charts show the daily
values over the period (24 hours without one); missing history and failed
calculations are not zero. WINDOW compares the preceding equal interval; CURRENT
compares with the last daily value before the period.

Changes to metric semantics or source query start a new history series. Older
values are never silently reinterpreted. No personal layout or arbitrary formula support is implied.

These metrics count indexed, currently matching records. A timestamp window is
not an immutable event ledger: deleted or subsequently reclassified records may
no longer qualify. For auditing historical events, use a dedicated event source.

### Metrics over a dataset

A metric can take its number from a [dataset](datasets.md) instead of counting the
records of a view: revenue by month, hours per project, an average margin. Give it a
`dataset` source and no `viewKey` or `mode`:

```json
{
  "key": "bi.revenue-by-month",
  "label": "Revenue",
  "favorableDirection": "UP",
  "dataset": {
    "key": "bi.sales",
    "query": "revenue-by-month",
    "params": {"year": 2026},
    "valueColumn": "revenue",
    "timeColumn": "month"
  }
}
```

- `key` is the dataset's definition key and `query` the name of one of its
  [named queries](datasets.md#named-queries); `params` sets its declared parameters. A parameter
  declared with `"required": false` (or with a `defaultValue`) may be left out: it gets its default,
  or SQL `NULL`, so one query can serve an all-rows metric (`(CAST(:rep AS text) IS NULL OR sales_rep = :rep)`; the cast gives the database a type for a NULL)
  and a per-rep metric. Validation checks only that the dataset and query exist.
  The aggregation (`SUM`, `AVG`, `COUNT`, `MIN`, `MAX`, grouping by month or by client)
  is written in the query's SQL.
- `valueColumn` is the result column with the number. It may be a decimal; an empty
  cell counts as 0.
- In a `NUMBER` widget the metric shows the first row's value.
- With `timeColumn` (a date, `YYYY-MM` month or date-time column) each row is one
  point: use it in a `LINE` or `BAR` chart (a `NUMBER` widget then shows the last point).
- With `labelColumn` each row is one group: use it alone in a `BREAKDOWN` (the number
  is their total). A breakdown can also list several dataset metrics without one.
  The total is always the **sum** of the rows, and a `presentation` threshold colours the total
  too: a breakdown of averages or of per-group counts compared with a per-group limit ("more
  than 15 open per team") shows a meaningless total in the alarm colour. Show such figures as
  one `NUMBER` widget per group (one metric each, the group fixed by a parameter) instead.
- A dataset metric cannot feed a `RECORDS` widget and has no records to open; reporting
  periods and the comparison with an earlier value do not apply to it (put the time
  range in the query, as a parameter if needed).

The query runs once for the dashboard and its result is shared like any metric, for
fifteen minutes. **Whoever may read the dashboard sees everything it displays:** the
query runs without a check of the viewer's dataset grants, so a dashboard grant
publishes the aggregate. Keep row-level detail in the dataset (or an [app](apps.md))
for the people with a dataset grant. At most 500 rows are read per metric.

`mozaik validate` checks that the dataset and the named query exist and that the
widget suits the columns given (`dashboard.invalid`). A query that does not return the
named columns, or a value that is not a number, leaves the metric unavailable.

### Selectable reporting periods

A dashboard can declare `periods` (up to six) and `defaultPeriodKey`. Each period
has a `key`, `label` and `windowSeconds`; `bucketSeconds` is deprecated and
ignored. For example:

```json
"periods": [
  {"key":"day","label":"Last 24 hours","windowSeconds":86400},
  {"key":"week","label":"Last 7 days","windowSeconds":604800}
],
"defaultPeriodKey": "week"
```

The dashboard page shows these choices; unknown period keys are rejected. Omission selects the authored default; legacy
dashboards retain their fixed windows and show no period selector.

WINDOW metrics use the selected interval, with hourly bars up to two days and
daily bars beyond. CURRENT metrics still
count the current matching records: the selection changes their history span
and comparison baseline, never turns today's backlog into an historical total.
A period is a view parameter: each one is computed when it is first viewed and
then shared. Switching periods cannot bypass source-view access, and periods add
no background work.

### Employee breakdowns

A CURRENT metric may declare `groupBy: {"field":"effective_assignee_user_id",
"members":"ACTIVE_HUMANS","maxGroups":50}`. The count enumerates active human
members of that tenant, includes zero counts, and excludes service identities.
The field must be a filterable user-ID field exposed by the source scope; for
example, tasks expose `effective_assignee_user_id` (direct assignee, otherwise
claimant), while cases expose `owner_user_id`.

The metric total counts only those employees' matching records. A BREAKDOWN widget expands these member rows,
sorted by count descending; each row's drill-down preserves the source filters
and adds that member's ID. Group rows expose no query when source access is denied.
Ungrouped metrics retain their existing behavior. The metric fails explicitly
if active human membership exceeds maxGroups (1–100), rather than hiding people.
One grouped search aggregation gives every member's count and the total.
An optional `memberGroupKey` restricts the employee cohort to active members of
a group of the tenant's organization (including inherited membership). Counts still include all
matching work owned by those employees, regardless of its assigned queue.
Breakdowns with more than twelve rows offer name search and ordering.

Task counts measure allocation volume, not effort, utilization or employee
productivity. Keep unclaimed queues separate from personal workload.

### Cards that select dashboard views

A dashboard may declare `selectionGroups`. Each group is a mutually exclusive
set of options with a `defaultOptionKey`. An option names a NUMBER widget as its
`triggerWidgetKey`, then supplies `updates` for one or more non-NUMBER widgets.
Each update declares the target `widgetKey`, its displayed `label`, and its
`metricKeys`. For example:

```json
"selectionGroups": [{
  "key": "work-focus",
  "defaultOptionKey": "all",
  "options": [
    {"key": "all", "triggerWidgetKey": "all-card", "updates": [
      {"widgetKey": "people", "label": "Open work by employee", "metricKeys": ["work.open"]},
      {"widgetKey": "records", "label": "Open tasks", "metricKeys": ["work.open"]}
    ]},
    {"key": "waiting", "triggerWidgetKey": "waiting-card", "updates": [
      {"widgetKey": "people", "label": "Waiting work by employee", "metricKeys": ["work.waiting"]},
      {"widgetKey": "records", "label": "Waiting tasks", "metricKeys": ["work.waiting"]}
    ]}
  ]
}]
```

Business criteria remain in each metric's source view. The browser selects
predefined metrics; it does not construct arbitrary business filters or change
shared results. Every option's metrics are computed with the dashboard and
subject to the same source-view and record access checks, even when not initially
shown. This makes card changes immediate and keeps totals, rankings and record
queries consistent.

All options in a group must update the same set of widgets. Trigger cards are
unique across groups; different groups cannot update the same target. Every
variant must satisfy its target widget's series and time-semantics rules. Limits:
12 groups, 2–24 options per group, 1–24 updates per option; the per-dashboard
metric limit still applies. Labels and metric references are explicit.

Missing or unknown choices fall back to the authored default. Unconfigured cards
retain their metric-inspector behavior.

A BREAKDOWN widget may declare `recordTargetWidgetKey`, pointing to a RECORDS
widget in the same dashboard. Selecting a breakdown row then scopes that list to
the row's server-authorized query instead of opening metric details. Rows with no
accessible query cannot do this; zero-count rows remain selectable.
Without this property, breakdowns keep their metric-inspector behavior.

RECORDS widgets may declare ordered `columns` using source field IDs. For task
workload lists, `effective_assignee_user_id` displays the assignee or claimant
(direct assignee or person who claimed group work); `assignee_user_id` identifies
only a direct assignment. User labels come from the tenant's workspace directory.

Use persistence-aligned labels: **Assignee** for `assignee_user_id` and
**Claimed by** for `claimed_by_user_id`. The derived
`effective_assignee_user_id` is labeled **Assignee / claimant**: it uses the
direct assignee first, otherwise the claimant. It does not represent a separate
responsibility or accountability role.

### Icons, criticality and trend meaning

A metric may declare `presentation` with a key from the [icon catalog](../../catalogs/icons.json), semantic `tone`
(`NEUTRAL`, `INFO`, `SUCCESS`, `WARNING`, `DANGER`) and a short status `label`.
Optional `thresholds` contain distinct nonnegative `minimum` counts, a tone,
label, and optional replacement icon. The highest matching minimum wins.
The base presentation applies below all thresholds. Missing values receive no
success/criticality classification. Cards and grouped rows evaluate their own
counts, so a zero-count employee can be clear while the company total is critical.

```json
"presentation": {
  "icon": "circle-check", "tone": "SUCCESS", "label": "No breaches",
  "thresholds": [
    {"minimum": 1, "icon": "circle-alert", "tone": "DANGER", "label": "Action needed"}
  ]
},
"favorableDirection": "DOWN"
```

Current criticality is independent of `favorableDirection`, which interprets the
change over time. A declining breach count can have a favourable green trend
while remaining critical. Icons use the shared application icon catalog; unknown
keys retain its fallback. Labels communicate status without relying only on color.

History identity includes measurement semantics and source criteria, not labels,
descriptions, display tones or the deprecated collection settings. Source
criteria or measurement-window changes remain separate series.

## Connects to

- [Views](views.md) — a metric's `viewKey` names the saved view it counts; RECORDS widgets show that view's records.
- [Spaces](spaces.md) — `spaceKeys` places the dashboard; a space's navigation `dashboardKey` node puts it in the menu.
- [Authorization](authorization.md) — `read` on the `dashboard` resource decides who sees the shared results.
- [Organization seeds](organization-seeds.md) — a grouped metric's `memberGroupKey` names a group of the tenant's organization.
- [Task definitions](task-definitions.md) — task workload breakdowns count tasks by assignee or claimant.
