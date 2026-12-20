---
title: "Spaces"
description: "A space gives people a coherent area for related documents, cases, tasks, agents and navigation."
---

**Concept key:** `spaces`. **Source:** a directory selected by `definitions.spaces`.

A space gives people a coherent area for related documents, cases, tasks, agents and navigation. Use one for a mailroom, service desk or correspondence capability instead of exposing every function in one menu. Do not use a space to restrict access: it organizes work, it does not protect it.

The space key is referenced by services, views, dashboards and agent presentation. Its navigation uses explicit group, destination, view, service, dashboard, app, dataset and personal-shortcut nodes. `defaultViewKey` selects a landing view; `enabledDocumentTypeKeys` describes the relevant document types.

**Example file:** `src/spaces/example.json`.

**Example schema:** [spaces-spaces.schema.json](../../contracts/schema/definitions/spaces-spaces.schema.json).

```json
{
  "key": "office.correspondence",
  "label": "Correspondence",
  "icon": "mail",
  "defaultViewKey": "office.letters",
  "enabledDocumentTypeKeys": [
    "office.letter"
  ]
}
```

**Complete example package:** [dashboard-package](../../examples/dashboard-package/package-manifest.json).

**Keep the boundary clear.** Space placement is not access control. Names and menu labels do not filter underlying records by themselves. Use supported navigation nodes and keep the required personal-shortcut area when authoring a custom menu.

Full contract: [spaces schema](../../contracts/schema/modules/spaces.schema.json).

## Space navigation

An optional `navigation` in a space definition establishes that space’s menu.
Omission inherits platform navigation. Activation does not overwrite users’
personal layouts.

Use `version: 1`, ordered `items`, and stable IDs. A `group` has a label, optional
translation key (`labelKey`, which like every translation key starts with `catalog.`, for example `catalog.spaces.office.correspondence.navigation.work`) and icon, and ordered `children`. A `destination` references a registered
`destination` key (`{"id":"my-tasks","kind":"destination","destination":"tasks"}`). A `view` references a configured `viewKey` (`{"id":"open-leases","kind":"view","viewKey":"rentals.open-leases"}`). Groups may contain groups, up to three group levels. IDs and destination/view targets
must remain unique across the entire tree. Arbitrary URLs and personal view IDs are
not package defaults. Any node can set `hidden`.
Exactly one `pins` node designates the insertion point for personal shortcuts.

Registered destinations are `start-work`, `dashboard`, `inbox`, `search`, `views`,
`favorites`, `documents`, `tasks`, `dossiers`, `cases`, `processes`, `entities`,
`catalogs`, `agents`, `epost`, `process-tasks`, `retention` (documents due for review, their
destruction and its register, for members who may approve it) and `privacy` (privacy requests, for
members with the `privacy` right). `favorites` is the user's starred
documents and dossiers, distinct from pinned saved-view shortcuts.

Personal organization is tenant/user/space scoped. Hidden items and positions
never grant permissions or change saved-view queries. Resetting restores the latest
space layout and retains personal pins.

Use business groups to keep related views together, for example Work → Offers →
Drafts / Awaiting client / Follow-up due / Accepted. Grouping does not change view
filters or access. Use stable group IDs and an icon key from the [icon catalog](../../catalogs/icons.json).
Users can move whole groups in their personal menu; removing a group promotes its
children in place and never deletes views.

### Start-work action shortcuts

Use `{"id":"create-offer","kind":"service","serviceKey":"business.create-offer"}` to place an action from the Start work catalog directly in a space menu, including within groups. Reference the authored service key; do not store a URL or execution payload. The menu uses the action's title and icon. Clicking opens its existing input/review page and never creates work by itself. Only actions available to the current user in that space are shown. Disabled or unavailable actions disappear without removing the user's saved menu arrangement. The older `offering` node with `offeringKey` is deprecated; use `service`.

### New menu

`navigation.newMenu` configures the ordered actions under the toolbar’s **New** button.
Omit it for the platform defaults; use `[]` for no actions. Users can customize this
list per space, and reset it to the authored default.

```json
"newMenu": [
  { "kind": "service", "serviceKey": "business.create-offer" },
  { "kind": "builtin", "action": "upload" },
  { "kind": "builtin", "action": "view" }
]
```

Supported built-in actions are `case`, `markdown`, `upload`, and `view`. Service
entries open the existing input form and do not start a case automatically. Unavailable
actions are hidden without erasing saved choices. Module composition namespaces
`serviceKey` references in this list just like left-menu shortcuts. Arbitrary routes
and execution payloads are not accepted.

#### Individual apps and datasets

Use `{"id":"revenue","kind":"app","appKey":"bi.revenue"}` to place a
package-authored app in the menu, and
`{"id":"gold","kind":"dataset","datasetKey":"bi.gold"}` to place one dataset.
Both reference the definition's `key`; no URL is stored. The menu uses the app's title or
the dataset's name. They support the same three levels of groups, order and hidden
state as views. An app or dataset that no space menu places keeps its automatic
entry below the menu; placing it moves it into the layout. Unavailable items
disappear without removing the saved arrangement.

#### Individual dashboards

Use `{"id":"operations-report","kind":"dashboard","dashboardKey":"operations.overview"}`
to place an authored dashboard directly in the menu. The key must reference a
dashboard whose `spaceKeys` includes this space. Its title comes from the
dashboard definition; no URL is stored. Dashboard items support the same three
levels of groups, order and hidden state as views. The generic `dashboard`
destination remains available as the dashboard selector entry point.

Users can add individual dashboards to their personal menu, move them into groups
and hide them. An unavailable dashboard is hidden at runtime without erasing the
saved placement. The complete `dashboard-package` example contains two dashboards
under Reports.

### Continuous task processing

The built-in `process-tasks` destination opens the tenant application's continuous
task-processing launcher. It uses the actor's actual task assignments and
queue memberships; a saved view is not an assignment queue. Author it as
`{"id":"process-tasks","kind":"destination","destination":"process-tasks"}`.
Labels and icons come from the built-in destination catalog.

## Connects to

- [Views](views.md) — `defaultViewKey` and navigation `viewKey` nodes reference saved views; a view's `spaceKeys` places it in the space.
- [Services](services.md) — navigation and New-menu `serviceKey` entries reference services; a service's `spaceKeys` lists it in the space's Start work.
- [Dashboards](dashboards.md) — navigation `dashboardKey` nodes reference dashboards whose `spaceKeys` include the space.
- [Apps](apps.md) — navigation `appKey` nodes place an app.
- [Datasets](datasets.md) — navigation `datasetKey` nodes place a dataset.
- [Document types](document-types.md) — `enabledDocumentTypeKeys` lists the space's document types.
- [Agents](agents.md) — an agent's `presentation.spaceKeys` shows it in the space.
- [Sources](sources.md) — a source definition's `destinationSpaceKey` names a space.
