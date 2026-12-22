---
title: "Views"
description: "A view saves a query and display choices for a business record scope."
---

**Concept key:** `views`. **Source:** a directory selected by `definitions.views`.

A view saves a query and display choices for a business record scope. Use it for open review tasks, supplier invoices or active service-request cases: a named, reusable list that space menus, dashboards and people can open. Do not use it to copy data, restrict access or model an assignment queue.

Choose the scope first: FILE, DOSSIER, CASE, TASK, PROCESS or ENTITY. Only FILE and DOSSIER can be combined. Then declare filters, sorting, grouping and visibility using field IDs of that scope. The example is a space-scoped document view filtered by a document-type key.

**Example file:** `src/views/example.json`.

**Example schema:** [views-views.schema.json](../../contracts/schema/definitions/views-views.schema.json).

```json
{
  "key": "office.letters",
  "label": "Letters",
  "objectScopes": [
    "FILE"
  ],
  "visibility": "SPACE",
  "spaceKeys": [
    "office.correspondence"
  ],
  "filters": [
    {
      "field": "doc_type",
      "op": "in",
      "value": [
        "office.letter"
      ]
    }
  ],
  "sort": [
    {
      "field": "updated_at",
      "dir": "desc"
    }
  ]
}
```

**Complete example packages:** [dashboard-package](../../examples/dashboard-package/package-manifest.json), [purchase-request-package](../../examples/purchase-request-package/package-manifest.json).

**Keep the boundary clear.** A view is not a copied dataset or a grant of access: every reader sees only the records they may read. Do not apply document fields to task/process views, assume an agent view scope exists, or use an interactive launch view as a dashboard metric source.

Full contract: [views schema](../../contracts/schema/modules/views.schema.json).

## Fields

- `key`, `label`, `description`: identity and names.
- `objectScopes`: the record scope; use one scope per operational view (FILE and DOSSIER may be combined).
- `visibility`: `PRIVATE`, `SPACE` or `TENANT`. `spaceKeys` associates the view with configured spaces.
- `text`: a free-text search; `filters` (`field`, `op`, `value`, and `valueTo` for ranges); `sort` (`field`, `dir`); `groupBy` (`field`, optional `bucket`); `facets`; `visibleColumns`.
- `display.icon`: a key from the [icon catalog](../../catalogs/icons.json) (for example `clipboard-check`, `file-warning`, `chart-column`) for the view's shortcut and catalog entry; omit it or use null for the record-type icon. Unknown keys fall back to that icon.
- `display.iconColor`: a theme token: `primary`, `accent`, `info`, `success`, `warning` or `danger`; omit it for the inherited color. It does not express workflow status.
- `display.explorer`: columns (labels, widths from 60 to 1200 pixels, alignment), facets, group labels and `filterMatch`. `columns`, `facets` and `groups` are objects keyed by field ID, not arrays: `"columns": {"name": {"label": "Title", "width": 320}, "status": {"alignment": "center"}}`.
- `launch.inputs`: values the view asks for when it opens, for example the client whose documents to list (below).

## Filter operators

| `op` | `value` |
|---|---|
| `eq` | one value, or a relative date (below) |
| `in`, `not_in` | a list of 1 to 200 strings, numbers or booleans |
| `contains`, `prefix` | one text value |
| `gte`, `lte`, `before`, `after` | one value (`before`/`after` exclude it) |
| `range`, `range_exclusive` | `value` and `valueTo` |
| `empty` | none or `true`: the field has no value; `false`: the field has a value |

A date or date-time field also takes a relative date, resolved each time the view runs in the
tenant's time zone (UTC when none is set). There are two forms:

- **Offset** `{"kind": "relativeDate", "offset": "-P3D"}`: now shifted by a signed ISO-8601 period or
  duration, at most 10 years either way. A period (`-P3D`, `P90D`, `P2W`, `-P1M`, `P1Y`) is a
  calendar day and behaves exactly like an explicit `yyyy-MM-dd` value: `before` means before that
  day starts, `after` after it ends, `range` includes both end days. A duration with a time part
  (`-PT72H`, `PT30M`) is an exact instant and needs a date-time field. Use it with `eq`, `gte`,
  `lte`, `before`, `after`, or as either bound of `range` / `range_exclusive` (the other bound may
  be a fixed date).
- **Preset** `{"kind": "relativeDate", "preset": "THIS_MONTH"}`, with `eq` only: `TODAY`,
  `YESTERDAY`, `LAST_7_DAYS`, `LAST_30_DAYS`, `THIS_MONTH`, `NEXT_30_DAYS` (day windows include
  today).

| Request | Filter |
|---|---|
| Approvals waiting more than three days (TASK view) | `{"field": "created_at", "op": "before", "value": {"kind": "relativeDate", "offset": "-P3D"}}` |
| Created more than 72 hours ago, to the minute | `{"field": "created_at", "op": "before", "value": {"kind": "relativeDate", "offset": "-PT72H"}}` |
| Certificates expiring in the next 90 days | `{"field": "expiresAt", "op": "range", "value": {"kind": "relativeDate", "offset": "P0D"}, "valueTo": {"kind": "relativeDate", "offset": "P90D"}}` |
| Invoices overdue by more than 30 days | `{"field": "dueDate", "op": "before", "value": {"kind": "relativeDate", "offset": "-P30D"}}` |
| Due this month | `{"field": "dueAt", "op": "eq", "value": {"kind": "relativeDate", "preset": "THIS_MONTH"}}` |

`now+90d`, a bare `P90D` string and other object shapes are not relative dates. The same values work
in Explorer queries (`explorer_query`; the query's shape is in [the admin cycle](../how-to/admin-cycle.md#discover-records-before-requesting-identifiers)). `mozaik validate` rejects another operator, a preset or
offset it does not know, an offset beyond 10 years, a reversed range of two offsets or a value of
the wrong shape (`views.filter.invalid`); whether the value suits the field's type (a date field for
a relative date, a date-time field for a duration) is checked when the view runs.

## Launch inputs

A view can ask for a value before it shows results: "choose the client", then that client's
documents. Each entry of `launch.inputs` adds a filter on its `termKey` with the value the user
enters or picks, on top of the view's own filters. One view then serves every client instead of one
view per client. The picked value stays visible above the results, with a button to change it.

```json
{
  "key": "office.client-documents",
  "label": "Documents of one client",
  "objectScopes": ["FILE"],
  "visibility": "TENANT",
  "launch": {
    "inputs": [
      {
        "key": "client",
        "label": "Choose the client",
        "kind": "metadata-term",
        "termKey": "entity_id",
        "widget": "entity-picker",
        "entityTypeKey": "office.client",
        "required": true
      }
    ]
  },
  "sort": [{ "field": "updated_at", "dir": "desc" }]
}
```

| Field | Meaning |
| --- | --- |
| `key` | Required. Names the input in the view's address (`launch_<key>`); letters, digits, `.`, `_`, `-`. |
| `label` | The prompt the user sees, for example "Choose the client". |
| `termKey` | Required. The field filtered on: `entity_id` for the documents linked to a picked record, or a metadata term or built-in field of the view's scope (a term must be `filterable`). |
| `widget` | `text` (the default): a text box; `entity-picker`: a list of records of `entityTypeKey` to choose from. |
| `entityTypeKey` | The [entity type](entity-types.md) the picker lists. Required with `entity-picker`. |
| `required` | `true`: the view shows nothing until the value is given. Otherwise it opens with all records. |
| `multi` | `true`: several values, matched as `in`. |
| `kind` | Always `metadata-term`, the default. |

A text input suits a value people know by heart, such as a reference number:
`{"key": "reference", "label": "Reference", "termKey": "office.reference", "widget": "text"}`.
`mozaik validate` rejects an unknown field, an entity picker without `entityTypeKey`, another
`kind` or `widget`; whether `termKey` exists in the scope is checked when the view runs. The older
form `{"mode": "entity-picker", "entityTypeKey": …, "label": …, "required": …}` still works and
means one entity picker on `entity_id`; write `inputs` instead.

A launch input narrows what the reader may already see; it grants no access. Do not use a view with
a required launch input as a [dashboard metric](dashboards.md) source: nobody answers its prompt
there. Tenant authors can also add, change and remove launch inputs in the view editor of the
tenant app (Selection tab).

## Fields of a scope

Field IDs differ by scope; the tenant's view editor and the MCP tool `explorer_fields` list the fields of each scope with their filter, grouping and sorting capabilities. Do not reuse document fields in a task, process or entity view.

| Scope | Built-in field IDs |
| --- | --- |
| FILE, DOSSIER | `name` (the title; there is no `title` field), `doc_type`, `dossier_type`, `status`, `object_type`, `source_provider`, `document_features`, `taxonomy_node_ids`, `created_at`, `updated_at`; filter only: `entity_id`, `entity_label`, `owner`, `department`. Columns only: `calculated_name`, `processing`, `size_bytes`, `mime_type`, `current_version_no` (FILE); `reference`, `linked_cases` (DOSSIER) |
| FILE metadata | the term key exactly as declared, namespace included (`invoices.total-amount`). A term is usable only where it allows it: set `filterable`, `sortable` or `groupable` to `true` on the [term](terms.md), all three default to `false` |
| TASK | `name`, `status`, `created_at`, `updated_at`, `due_at`, `assignee_user_id`, `display_id`, `case_id`, `related_object_type`, `related_object_id`, `related_case_type`, `type`, `task_definition_key`, `category`, `severity`, `agent_status`, `assignee_type`, `effective_assignee_user_id`, `assignee_agent_key`, `assignee_group_key`, `assignee_queue_key`, `sla_status`, `warning_at`, `escalation_at` |
| CASE | `name`, `status`, `created_at`, `updated_at`, `due_at`, `assignee_user_id`, `display_number`, `case_type`, `business_stage`, `business_stage_label`, `sent_at`, `response_due_at`, `follow_up_status`, `last_reminder_at`, `recipient`, `priority`, `owner_user_id`, `outcome`, `sla_status`, `sla_due_at`, `sla_warning_at`, `sla_label` |

TASK `status` is one of `DRAFT`, `OPEN`, `CLAIMED`, `IN_PROGRESS`, `WAITING` (these four are open work), `COMPLETED`, `REJECTED`, `CANCELLED`, `EXPIRED`, `FAILED`. CASE `status` is one of `OPEN`, `IN_PROGRESS`, `WAITING`, `RESOLVED`, `CLOSED`, `CANCELLED`. List one case type with `{"field": "case_type", "op": "in", "value": ["office.letter-case"]}`.

Validation checks only `attribute:` and `caseData:` IDs (below). Any other mistyped ID, including a term key, validates and gives an empty or failing view at run time, so copy IDs from this table or from `explorer_fields`. Entity fields include configured attributes as `attribute:<valueType>:<key>` (for example `attribute:NUMBER:capacity`), which keeps attributes with different types distinct. Entity views exclude catalog members, as does the Entities directory. CASE views expose indexed case data as `caseData:<case-type-key>:<TEXT|NUMBER|BOOLEAN>:<field-key>` (see [case types](case-types.md)).

Filters, `sort`, `groupBy` and `facets` all take these IDs, for example devices by warranty end:

```json
"sort": [{ "field": "attribute:DATE:warranty-end", "dir": "asc" }]
```

Typed fields sort by type: DATE and DATETIME attributes as dates, NUMBER and DECIMAL attributes and NUMBER case data as numbers, the rest as text (missing values last). `attribute:` IDs belong only in an ENTITY view and `caseData:` IDs only in a CASE view; `mozaik validate` reports one in another scope (`views.field.scope`), one no entity type or case type of the package declares (`views.field.unknown`, a `caseData:` field must be in the case type's `businessData.indexedFields`) and a structured (JSON, OBJECT, ARRAY) attribute (`views.field.unsupported`).

Views can also supply [dashboard metrics](dashboards.md). Dashboard visibility never expands access to the source view or its records. Test a saved view and its menu destination as a user with the intended permissions, including an empty result and a restricted record. Personal menu pins are user preferences and do not change package navigation.

Configured CASE business lifecycles expose `business_stage`,
`business_stage_label`, `sent_at`, `recipient`, `response_due_at`,
`last_reminder_at` and `follow_up_status`. Filter stage keys (not translated
labels); use `follow_up_status = DUE` for real pending follow-up tasks. Keep
commercial response deadlines separate from internal generation SLAs.

TASK views expose `sla_status` (`ON_TRACK`, `WARNING`, `BREACHED`, `ESCALATED`) for late work, for example `{"field": "sla_status", "op": "eq", "value": "BREACHED"}`.

TASK views also expose `task_definition_key`, the key of the [task definition](task-definitions.md) a task was created from, to list one kind of task, for example `{"field": "task_definition_key", "op": "eq", "value": "office.review-invoice"}`; as a column or facet it shows the definition's label. Values a task carries as input or receives on completion are not view fields: show them on the task itself, not as columns.

### Classification branches in document search

Use the taxonomy hierarchy to separate kinds of documents, for example business
documents from reference material; these are authored nodes, not platform
document categories. Configure `documentTypes.defaultTaxonomyNodeKeys` for
generated documents.

A FILE view can filter `taxonomy_node_ids` with `eq`, `in` or `not_in` using
stable taxonomy keys or node IDs. A selection includes descendants according to
the active taxonomy. Historical assignments with the same node key remain
searchable after activation. Taxonomy facets present that hierarchy as
expandable branches, and selecting a branch filters rows and facet counts on the
server.

Grouping by `taxonomy_node_ids` opens one column per level: the top categories
first, then the subcategories of the opened one until the branch ends. The next
`groupBy` entry follows the last level of that branch. A category counts every
document in its branch once; documents filed directly on a category that also has
subcategories are listed as "Directly in" that category.

For example, author a `business-documents` root and a separate
`technical-resources` root, then expose two saved views and point ordinary menu
search at the business view. The unrestricted search still searches all
accessible records. This is navigation and search configuration, not an access
rule: classification nodes do not grant or deny access to their documents. Do
not claim that a hidden search result is protected.

## Connects to

- [Spaces](spaces.md) — `spaceKeys` places the view in spaces; a space's `defaultViewKey` and navigation `view` nodes reference the view by key.
- [Dashboards](dashboards.md) — a metric's `viewKey` counts the view's records.
- [Document types](document-types.md) — FILE filters such as `doc_type` use document type keys.
- [Taxonomy](taxonomy.md) — `taxonomy_node_ids` filters and facets use taxonomy keys.
- [Task definitions](task-definitions.md) — TASK views list tasks, including late work by `sla_status`.
- [Entity types](entity-types.md) — ENTITY views filter on entity-type attributes.
- [Knowledge bases](knowledge-bases.md) — a knowledge base can use a saved view as its retrieval scope.
- [Chatbots](chatbots.md) — a chatbot can take its sources from saved views.
