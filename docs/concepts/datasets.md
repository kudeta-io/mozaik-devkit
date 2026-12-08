---
title: "Datasets"
description: "A dataset is a set of typed tables for business-intelligence reporting over tabular data that is too large or too flat to model as records, such as the facts and dimensions of a star schema exported from another system."
---

**Concept key:** `datasets`. **Source:** a directory selected by `definitions.datasets`.

A dataset is a set of typed tables for business-intelligence reporting over tabular data that is too large or too flat to model as records, such as the facts and dimensions of a star schema exported from another system. The package defines the tables; rows are pushed afterwards with `mozaik dataset import`, a feed or agent tools, and read with read-only SQL.

A dataset has a namespaced package `key` and a runtime `name`, which is the schema qualifier in SQL (`gold.fact_slip`). Each table lists the columns that identify a row, typed columns, and optionally which columns are indexed or full-text searched. Mark the columns that queries filter or join on with `index`; a table can index up to two integer, two decimal and two text columns.

Declare `"datasets": "src/datasets"` in a module's `definitions` and put one JSON object per
dataset in `src/datasets/`.

**Example file:** `src/datasets/example.json`.

**Complete example package:** [dashboard-package](../../examples/dashboard-package/package-manifest.json)
has a dataset with a named query that an app runs.

**Example schema:** [datasets-datasets.schema.json](../../contracts/schema/definitions/datasets-datasets.schema.json).

```json
{
  "key": "bi.gold",
  "name": "gold",
  "tables": [
    {
      "name": "fact_slip",
      "key": [
        "charge_recid"
      ],
      "columns": [
        {
          "name": "charge_recid",
          "type": "LONG"
        },
        {
          "name": "client_key",
          "type": "STRING",
          "index": true
        },
        {
          "name": "bill_total",
          "type": "DECIMAL"
        }
      ]
    }
  ]
}
```

**Keep the boundary clear.** Use records, entities and views for work that people open, edit, assign or approve: dataset rows are read-only reporting data, replaced or upserted by imports, and access applies to a whole dataset, never to individual rows. A dataset is not a place for documents, credentials or workflow state.

Full contract: [datasets schema](../../contracts/schema/modules/datasets.schema.json).

## Identity and name

`key` is the package identity and follows the module namespace, like every other definition.
`name` is what the dataset is called at runtime: the schema qualifier in SQL (`gold.fact_slip`) and
in the CLI, apps and agent tools. It uses lowercase letters, digits and underscores, starts with a letter,
and must be unique across the package; a package with two datasets of the same name cannot be
activated.

## Tables and columns

- `key` lists the 1 to 8 columns that identify a row. An UPSERT import replaces the row with the
  same key.
- Column types are `STRING`, `INT`, `LONG`, `DECIMAL`, `DOUBLE`, `BOOLEAN`, `DATE` and
  `TIMESTAMP`. Use `DECIMAL` for money so that `ROUND(x, 2)` and sums are exact. Dates are
  `YYYY-MM-DD`, timestamps ISO-8601, and an empty CSV cell is null.
- Mark columns that queries filter or join on with `"index": true`: at most two integer-like
  (`INT`, `LONG`), two decimal (`DECIMAL`, `DOUBLE`) and two text columns per table. `DATE`,
  `TIMESTAMP` and `BOOLEAN` columns cannot be indexed, so filter by an integer date key
  (`20261122`) when a table is large.
- `search` names `STRING` columns indexed for full-text search.
- Limits: 20 datasets per module, 50 tables per dataset, 200 columns per table.

## Named queries

A dataset can declare reviewed, parameterised queries that other parts of the product, such as
[apps](apps.md), run by name instead of sending SQL:

```json
"queries": [
  {
    "name": "revenue_by_month",
    "sql": "SELECT to_char(d.full_date, 'YYYY-MM') AS month, SUM(s.bill_total) AS revenue FROM gold.fact_slip s JOIN gold.dim_date d ON d.date_key = s.date_key WHERE d.year_number = :year GROUP BY 1 ORDER BY 1",
    "params": [{ "name": "year", "type": "INT", "required": true }],
    "rowLimit": 1000
  }
]
```

The SQL follows the same rules as `mozaik dataset sql` and is checked when the package is activated:
unknown tables, forbidden functions and undeclared `:parameters` fail activation. A caller supplies
only the declared parameters, which are converted to their declared type (`DATE` as `YYYY-MM-DD`);
a parameter with a `defaultValue` may be omitted. Run one with
`mozaik dataset query <dataset> <query> --param name=value [--rows n]`. Reading a named query needs read access to every dataset it touches.

### Writing the SQL

Queries are PostgreSQL, restricted to what reads dataset tables:

- One `SELECT` (`WITH`, `UNION`, joins, subqueries and window functions are fine). Qualify tables
  with the dataset name (`gold.dim_client`); nothing else can be named.
- Cut results with `LIMIT` or the query's `rowLimit`, never `TOP n` or `FETCH FIRST`.
- Functions come from a fixed list: aggregates and window functions (`count`, `sum`, `avg`,
  `string_agg`, `row_number`, `lag`, ...), and scalars for numbers, text and dates (`round`,
  `coalesce`, `upper`, `lower`, `concat`, `split_part`, `to_char`, `to_date`, `date_trunc`,
  `date_part`, `make_date`, `age`, `now`, `generate_series`, ...). `CAST` works for scalar types;
  array casts and `CONVERT` do not. `LIKE`, `ILIKE` and `~*` are operators and work.
- Values come only from `:name` parameters, each one declared with a type. Never build SQL from a
  user's input.

Common shapes:

```sql
-- text search on a few columns
WHERE company_name ILIKE '%' || :term || '%' OR town ILIKE '%' || :term || '%'
-- optional filter: declare the parameter with "required": false and give it a type in SQL,
-- or PostgreSQL cannot tell what a null parameter is
WHERE (CAST(:town AS text) IS NULL OR town = :town)
-- period: DATE parameters, or an integer date key on large tables
WHERE f.date_key BETWEEN :from_key AND :to_key
```

A parameter is required unless it declares `"required": false` or a `defaultValue`. It holds one
value: for a short list of choices, use several optional parameters. A query whose tables, columns
or sort order change with the input cannot be a named query; declare one query per variant.

Full-text `search` columns are read through the agents' `dataset_search` tool, not through SQL, so an app cannot use them; search with `ILIKE` in a
named query instead.

The activation check parses the SQL and checks tables, functions and parameters. It does not run
the query, so PostgreSQL errors, such as a `TOP n` or an untyped null parameter, only appear when
the query is first called. List each new query as unverified until it has run on the tenant.

## What activation does

Activating the package creates or updates the tables so that rows can be imported; it never loads
or deletes rows. Adding a column or a table is free. Changing a key or a column type marks the
table for a full reload: only a REPLACE import is accepted until it has been reloaded. Removing a
dataset from the package leaves its tables and rows in place.

Rows are pushed afterwards with `mozaik dataset import <dataset> <table> <file>` (CSV with a header
row, or JSON; `--mode replace|upsert`), a [feed](#feeds-filling-a-table-from-your-systems) or
the `dataset_import_*` agent tools. An import of more than 100,000 rows is committed in the
background; `mozaik dataset import` waits until it is committed and reports why it could not be.
`mozaik dataset list` shows each table's rows, status and last import. Rows are queried with
`mozaik dataset sql`, `mozaik dataset query` or the `dataset_query` agent tool. A query PostgreSQL
refuses fails with its reason, such as an unknown function or a type mismatch.

### Who may query and import

Tenant administrators can always import and query, and only they change definitions and run feeds.
Other members need a grant on the `dataset` resource (see [Authorization](authorization.md)),
which applies to a whole dataset and never to individual rows:

- `read` lets them query its tables.
- `import` lets them load its tables: `mozaik dataset import`, **Import CSV** on the table in the
  workspace (a file of up to 20 MB, one header row), the import endpoints and the
  `dataset_import_*` agent tools. It also shows
  them the tables' columns, row counts and recent imports, but not their rows; grant `read` as
  well when the same people read the reports.

Grant them through a group, team or department rather than making people tenant administrators,
for example management reads finance and the finance team pushes its ERP exports:

```json
{
  "grants": [
    {
      "id": "management-reads-finance",
      "effect": "ALLOW",
      "subjects": [{ "type": "group", "key": "bi.management" }],
      "resources": [{ "type": "dataset", "key": "bi.finance" }],
      "actions": ["read"]
    },
    {
      "id": "finance-imports-finance",
      "effect": "ALLOW",
      "subjects": [{ "type": "team", "key": "finance" }],
      "resources": [{ "type": "dataset", "key": "bi.finance" }],
      "actions": ["read", "import"]
    }
  ]
}
```

Whoever may import into a dataset may also continue, commit or abort an import of it that someone
else started, so a team shares its imports. Each import records who started it (`startedBy` in its
status), and the tenant audit log records when it was started, committed and aborted, with its
dataset, table, mode and counts. A scheduled job that imports on its own runs as a member of the
granted team, not as an administrator. There is no service account or non-interactive sign-in:
the job runs `mozaik dataset import` with the session a member opened with `mozaik tenant login`
on that machine, which the CLI renews while the sign-in lasts; when it has expired, the member
signs in again. Say so in the design, and ask whether a machine with the CLI is acceptable.

**Each audience sees only its own rows** only through separate datasets: a grant applies to a
whole dataset. For "each team sees its own tickets", the loader splits the export into one
dataset per team (the same table definition), each team gets `read` on its own, and a dashboard
or app for a team reads that team's dataset; management reads a dataset with every row.

Everywhere a package refers to a dataset (a space menu's `datasetKey`, a grant, a dashboard metric,
an app's `permissions.datasets`), name it by its definition `key` (or its runtime `name`);
composition turns it into the runtime `name`. An app's code calls queries by the runtime `name`.

## Feeds: filling a table from your systems

When the rows live in a database or an API the office already runs, declare a feed instead of
importing files by hand. The platform then pulls the rows on a schedule, or when an administrator
asks, through the same atomic import as `mozaik dataset import`.

```json
{
  "key": "base.pilotage",
  "name": "pilotage",
  "tables": [ ... ],
  "feeds": [
    {
      "key": "tasks_from_erp",
      "table": "tasks",
      "mode": "UPSERT",
      "connectionKey": "base.erp-db",
      "sql": "SELECT id, subject, status, due FROM dbo.tasks WHERE updated_at > :since",
      "params": { "since": "${lastSuccessAt:-1970-01-01T00:00:00Z}" },
      "mapping": { "task_id": "id", "title": "subject", "due_date": "due" }
    }
  ]
}
```

- **The connection** is an [integration](integrations.md) connection of the package. A database is `providerType`
  `JDBC` with a `jdbc:postgresql://host[:port]/database` or `jdbc:sqlserver://host[:port];databaseName=...`
  address and `auth: { "mode": "PASSWORD", "username": "...", "passwordSecretRef": "..." }`; the
  password is a placeholder secret an administrator sets on the tenant
  (`mozaik secret set <key>`). An API is `providerType`
  `HTTP` with a `baseUrl`, and the feed has `http: { "path", "query", "items", "next" }` instead of
  `sql` (`items` and `next` are JSON pointers into each answer).
- **The SQL** is one SELECT in the source database's own dialect (`TOP n` is fine on SQL Server).
  `:name` parameters come from `params`; an ISO instant binds as a timestamp. The query runs in a
  read-only connection, but give the feed an account that can only read.
- **`mapping`** names, per column, the source column or JSON property it comes from; a column not
  listed reads the field with its own name. Values become the column's type the way imported text
  does, and rows the import rejects count against `maxRejected` (default 0).
- **`${lastSuccessAt}`** is the start of the last committed run. With `mode: "UPSERT"` it makes an
  incremental feed; a REPLACE feed reloads the whole table each time.
- **Scheduling** is a tenant [schedule](schedules.md#running-a-dataset-feed) with the
  action `platform.dataset.runFeed` and input `{ "dataset": "pilotage", "feed":
  "tasks_from_erp" }`: nightly at a set time (`DAILY`), on a Quartz `CRON`, or every so
  often (`INTERVAL`), at most every 5 minutes. The schedule's run history shows each run's
  outcome and counts. Without a schedule the feed runs
  only when an administrator asks.

The source must also be one the platform allows: an operator lists each database host and port,
and each API origin. A feed to a source that is not listed fails with a run that says so.

Run a feed with `mozaik dataset feed run <dataset> <feed>`; add `--dry-run` to see the first 20
mapped rows without changing anything. `mozaik dataset feed list` shows each feed's latest run,
`mozaik dataset feed runs <dataset> <feed>` its history. `mozaik validate` reports a feed whose
connection is missing from the package or of the wrong kind.

## Connects to

- [Integrations](integrations.md) — a feed's `connectionKey` names a `JDBC` or `HTTP` integration connection.
- [Secrets](secrets.md) — the connection's `passwordSecretRef` names a declared secret, set with `mozaik secret set`.
- [Schedules](schedules.md) — the `platform.dataset.runFeed` action runs a feed on a trigger.
- [Dashboards](dashboards.md#metrics-over-a-dataset) — a metric's `dataset` source charts a named query's result (sums, averages, a value per month or per group); a dashboard grant shares it without a dataset grant.
- [Apps](apps.md) — an app's `permissions.datasets` names a dataset by its definition key (or its runtime name) and lists the named queries it may run.
- [Spaces](spaces.md) — a space's navigation `datasetKey` node places the dataset in a menu.
- [Authorization](authorization.md) — the `read` action on the `dataset` resource lets non-administrators query it, the `import` action load it.
