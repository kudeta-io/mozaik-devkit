---
title: "Schedules"
description: "A schedule periodically dispatches a registered workflow action."
---

**Concept key:** `schedules`. **Source:** a directory selected by `definitions.schedules`.

A schedule periodically dispatches a registered workflow action. Use it to check case service levels, start a recurring case (or one case per matching record), process or agent run, reload a dataset feed, or send a team a digest of open work. Do not use it to remind people of each late task: task deadlines do that.

Triggers are DAILY, Quartz CRON or elapsed INTERVAL. The example dispatches the product’s tenant-scoped service-level check every five minutes. Case/process/agent launch actions instead require an explicit active run-as user. Policies describe the supported missed-run and concurrency behavior.

**Example file:** `src/schedules/example.json`.

**Example schema:** [schedules-schedules.schema.json](../../contracts/schema/definitions/schedules-schedules.schema.json).

```json
{
  "id": "office.check-service-levels",
  "label": "Check service levels",
  "enabled": true,
  "trigger": {
    "type": "INTERVAL",
    "duration": "PT5M"
  },
  "action": {
    "actionKey": "platform.case.checkServiceLevels",
    "input": {}
  },
  "policy": {
    "misfireHandling": "SKIP",
    "concurrency": "ALLOW_PARALLEL"
  }
}
```

**Complete example package:** [scheduled-maintenance-package](../../examples/scheduled-maintenance-package/package-manifest.json).

**Keep the boundary clear.** A successful dispatch is not successful completion of its target. Interval scheduling is not a business calendar, Quartz is not five-field Unix cron, and missed occurrences are not automatically replayed. Keep case SLA budgets on the case type.

Full contract: [schedules schema](../../contracts/schema/modules/schedules.schema.json).

## Tenant schedules

Use schedules for recurring tenant work, including starting cases, processes or
agents and checking case service levels. The tenant owns the trigger and action;
each occurrence is dispatched through Mozaik's durable workflow-action queue.

### Files and schemas

Add `"schedules": "src/schedules"` to the selected module's `manifest.json`
`definitions` map. Put one schedule object in each JSON file in that directory.
Do not add a `schedules` array wrapper to an individual source file. IDs must be
unique in the composed tenant configuration.

Set `id`, `label`, `enabled`, `trigger`, `action` and the supported policy values
explicitly. `description` is optional. Schedule IDs are references, independent
of filenames. Schedules belong to configuration versions: editing or saving files does
not install a timer. Validate, push and activate the intended version
(`mozaik validate`, `mozaik push`, `mozaik review`, `mozaik activate`).

### Triggers and policies

| Type | Required trigger fields | Meaning |
| --- | --- | --- |
| `INTERVAL` | `duration`, for example `PT5M` | Positive ISO-8601 elapsed duration, at least one millisecond. First automatic run is one interval after registration. |
| `DAILY` | `time`, for example `08:30` | Local `HH:mm` time, preferably with explicit `timezone: Europe/Zurich`. |
| `CRON` | `expression`, for example `0 0/5 * * * ?` | Quartz six- or seven-field syntax, including seconds; not Unix five-field cron. |

`timezone` defaults to `UTC`; use an IANA zone for local civil time. It does not
align an interval to wall-clock boundaries. Local schedules follow Quartz's
handling of daylight-saving transitions. The tenant's validation checks actual time
zones, cron expressions and durations. The legacy `every` field is an alias for
interval `duration`; use `duration` in new definitions. When both are present,
`duration` wins.

Only `misfireHandling: SKIP` and `concurrency: ALLOW_PARALLEL` are supported.
Missed occurrences are skipped, not replayed after downtime. Dispatch for a single
Quartz job is serialized, but the target work is asynchronous: work from different
occurrences may overlap. There is no authored singleton, catch-up, retention or
business-calendar policy. Do not invent fields for these behaviors.

### Actions and identity

| Built-in action | Identity and input |
| --- | --- |
| `platform.case.start` | Requires `policy.runAsUserId`; input includes `typeKey`, `title` and `input`. |
| `platform.case.startForEach` | Requires `policy.runAsUserId`; starts one case per record a search returns. See [Starting one case per record](#starting-one-case-per-record). |
| `platform.workflow.startProcess` | Requires `policy.runAsUserId`; input `processKey`, optional `businessKey` and `variables` (checked against the process's start form). |
| `platform.agent.run` | Requires `policy.runAsUserId`; input `prompt` (required) and `agentKey` (see the action's `inputSchema` in `catalogs/workflow-actions.json`). Currently refused at run time (`ROUTED_WORKFLOW_CONVERSATION_UNQUALIFIED`): check with a test run before relying on it. |
| `platform.case.checkServiceLevels` | System maintenance; omit `runAsUserId` and use empty input `{}`. |
| `platform.dataset.runFeed` | Runs a dataset feed; omit `runAsUserId`; input is exactly `{"dataset", "feed"}`. See [Running a dataset feed](#running-a-dataset-feed). |
| `platform.notification.send` | Sends one notification (`title`, `body`, optional `targetRoute`) to a person (`userId`) or a group (`recipientGroupKey`), by e-mail too with `emailImmediately`; omit `runAsUserId`. It cannot list items: for a list of open work use the digest, for dataset rows link to an app or dashboard. See the action's `inputSchema` in `catalogs/workflow-actions.json`. |
| `platform.notification.digest` | Sends a digest of a view or query to a person or group; `runAsUserId` is not used (each recipient's list is read as that recipient). See [Sending a digest of open work](#sending-a-digest-of-open-work). |

Launch identities must resolve to active members of the scheduled tenant. They
are fixed by the schedule, not by the invoking administrator or an input field.
`mozaik members TEXT` lists the members whose e-mail or name contains TEXT, with
their user id. Validation checks only that `runAsUserId` is a UUID; a user who is not
an active member makes the schedule fail at its first run, so never leave a placeholder.
Schema acceptance alone does not prove that an action exists or its inputs are valid. Verify the
deployed action contract and permissions before activation. A queued built-in
launch whose pinned configuration is no longer active fails explicitly.

String input values may use `${schedule.id}`, `${schedule.label}`,
`${schedule.scheduledAt}`, `${schedule.startedAt}`, `${schedule.runDate}`,
`${schedule.previousRunAt}`, `${schedule.lastSuccessfulRunAt}` and `${tenant.id}`.
These are substitutions, not an expression language. Missing previous/successful
run values become empty strings. `scheduledAt` identifies the occurrence;
`startedAt` is dispatch time. `runDate` is derived from the occurrence timestamp,
not a separately configured business-day calendar. Last successful run refers
to schedule dispatch success, not completion of a launched case or process.

### Case SLA monitoring example

The complete source is in
[`examples/scheduled-maintenance-package/modules/base/src/schedules/check-service-levels.json`](../../examples/scheduled-maintenance-package/modules/base/src/schedules/check-service-levels.json).
Its module manifest declares the schedules directory.

```json
{
  "id": "check-service-levels",
  "label": "Check case service levels",
  "enabled": true,
  "trigger": { "type": "INTERVAL", "duration": "PT5M" },
  "action": { "actionKey": "platform.case.checkServiceLevels", "input": {} },
  "policy": { "misfireHandling": "SKIP", "concurrency": "ALLOW_PARALLEL" }
}
```

The action derives tenant and configuration from a persisted schedule occurrence;
it rejects tenant/scope overrides. It checks at most 100 eligible cases per run,
oldest checked first, and returns `checkedCases` and `failedCases`. Partial failures
fail the action and use normal action retry handling. A successful repeated
execution of the same occurrence reuses its stored receipt. The scan is not one
atomic transaction across all cases; retries may revisit already refreshed cases.

Define the actual budgets, warnings, steps and completion event in each case type's
`serviceLevels`; the schedule only determines when to evaluate them. Existing
cases retain pinned policies. There is no global **case-SLA scan** timer. Without
this schedule, authorized case workspace reads still refresh SLA timing.

Five-minute checks do not promise detection exactly at a deadline: scheduling,
queueing, batches and indexing add latency. More than 100 eligible cases may need
multiple runs. Size the cadence and capacity for the tenant before promising a
monitoring SLA. This action does not launch agents, send offers or directly send
notifications. Task SLA notification handling is a separate capability: for
"remind people of late work", set task deadlines and escalation (see
[Tasks](task-definitions.md#deadlines-reminders-and-escalation)) rather than a schedule.
To send a team one summary of what is open, use a
[digest](#sending-a-digest-of-open-work).

### Operations and verification

Successful activation registers the active schedules. Unchanged triggers keep their
next occurrence; changed triggers are rescheduled; disabled or removed definitions
lose their automatic runs. Missing triggers are repaired after a restart. Disabling a
schedule does not cancel work already dispatched. A tenant administrator can run a
schedule once on demand, even a disabled one, from the tenant administration.

Each run records the linked action, timestamps, output and errors, and is visible in
the schedule's run history. `attemptCount` counts dispatch attempts, not internal
action retries, and the run status is reconciled asynchronously. For launch actions,
`SUCCEEDED` means dispatch succeeded: inspect the target's history for its business
outcome. For the synchronous SLA action, the successful run reports the completed batch.

Run `mozaik validate` to check structure and, with a tenant connected, the tenant's
semantic validation. When a test run is wanted, use a dedicated test tenant: inspect
the active schedule and its next occurrence, run it once, inspect the run output and
verify the business effect. To claim automatic firing works, observe a real timed
occurrence; a manual run alone proves only the dispatch path. Passing validation is
not evidence of activation.

### Starting one case per record

`platform.case.startForEach` starts one case of a case type for each record a search
returns: a yearly tax return per client, a periodic review per mandate. A schedule that
opens the tax-return case for every active client each January:

```json
{
  "id": "office.tax-returns",
  "label": "Open the yearly tax returns",
  "enabled": true,
  "trigger": { "type": "CRON", "expression": "0 0 6 15 1 ?", "timezone": "Europe/Zurich" },
  "action": {
    "actionKey": "platform.case.startForEach",
    "input": {
      "typeKey": "office.tax-return",
      "title": "Tax return ${schedule.runDate}: ${record.title}",
      "query": {
        "scope": "ENTITY",
        "filters": [
          { "field": "entity_type", "value": "client" },
          { "field": "status", "value": "active" }
        ]
      },
      "recordField": "clientId",
      "input": { "taxYear": "2025" },
      "maxCases": 100
    }
  },
  "policy": { "runAsUserId": "6c1e4f86-4c4c-4f7e-9c55-0b1d2b0b9d10" }
}
```

| Input | Meaning |
| --- | --- |
| `typeKey` | A case type of the package. |
| `title` | Case title; `${record.title}` (the record's title, else its id) and `${record.id}` are replaced per record, and the result is cut to 255 characters. Only `title` is templated: `${record.…}` in `input` arrives as literal text. |
| `query` | The search to run: `scope` names exactly one object type (`ENTITY`, `CASE`, `TASK`, `PROCESS`, `FILE`, `DOSSIER`, `FOLDER`, `LINK`), plus optional `text`, `filters` (`field`, `op`, `value`, `valueTo`) and `sort` (`field`, `dir`), as in `platform.search.query`. |
| `recordField` | Top-level case input property that receives the record id. The case type's `inputSchema` must declare it. |
| `input` | Fixed case input every started case shares. It must not set `recordField`. |
| `maxCases` | Required cap, 1 to 100. |
| `skip` | Which records get no new case. `"open"` (default): a record that already has an open case of this type naming it in `recordField`. `"any"`: a record that ever had a case of this type naming it, open or closed: one case per record, ever. `"none"`: start for every matching record. |
| `skipOpen` | Deprecated, use `skip`. `true` means `"open"`, `false` means `"none"`. Given together with `skip`, both must mean the same. |

- **Identity and visibility.** The search runs as `runAsUserId` and finds only the
  records that user may see; every case is created by that user, inside the tenant.
- **Cap.** When the query matches more than `maxCases` records, the run fails with
  `CASE_FOR_EACH_CAP_EXCEEDED` and starts no case. Narrow the query or raise the cap;
  there is no paging over several runs.
- **All or nothing.** One occurrence starts its cases in one transaction: if one case
  cannot start (its input does not satisfy the case type, the type has no CMMN), the run
  fails and starts none; the error names the cause. Input outside this contract fails
  with `CASE_FOR_EACH_INVALID_INPUT`.
- **No duplicates on retry.** Each record's case is keyed by (occurrence, record). A
  retried occurrence reuses its stored report, and finds a case it already started
  instead of starting another. A later occurrence is a new run and starts new cases;
  `skip: "open"` keeps it from starting a second case while the first one is still open,
  `skip: "any"` from ever starting a second one for the record.
- **Once per record.** For a reminder such as "30 days before expiry", match the whole
  window (expiry within the next 30 days) and set `skip: "any"`: a record that enters
  the window late, or on a day the schedule did not run, still gets its case, and a
  closed reminder is not started again the next day. Do not match an exact day instead.
- **Report.** The run output has `matched`, `startedCount`, `skippedCount`, `started`
  (`recordId`, `caseId`) and `skipped` (`recordId`, `caseId`, `reason`: `OPEN_CASE`,
  `EXISTING_CASE` (with `skip: "any"`), `ALREADY_STARTED` or `OTHER_TYPE`), visible in
  the schedule's run history.
- **Cadence.** Validation refuses a trigger that fires more often than hourly.
- **Only from a schedule.** The action takes its identity from the schedule occurrence;
  a process or an agent cannot call it.

Validation names what is wrong before the schedule fires:
`schedules.caseForEach.typeUnknown` (no such case type in the package),
`schedules.caseForEach.recordFieldUndeclared` (the case type's input does not declare
`recordField`), `schedules.caseForEach.recordFieldConflict` (the fixed input sets it),
`schedules.caseForEach.maxCases` (missing or outside 1 to 100),
`schedules.caseForEach.skipConflict` (`skipOpen` contradicts `skip`),
`schedules.caseForEach.tooFrequent` and `schedules.actor.required`.

### Running a dataset feed

`platform.dataset.runFeed` runs one of the package's
[dataset feeds](datasets.md#feeds-filling-a-table-from-your-systems). A nightly reload:

```json
{
  "id": "bi.crm-clients-nightly",
  "label": "CRM clients, nightly",
  "enabled": true,
  "trigger": { "type": "DAILY", "time": "02:00", "timezone": "Europe/Zurich" },
  "action": {
    "actionKey": "platform.dataset.runFeed",
    "input": { "dataset": "pilotage", "feed": "crm_clients" }
  }
}
```

- Like the SLA check, its authority is the persisted schedule occurrence: no
  `runAsUserId`, and a workflow or agent cannot call it.
- The input names a feed of the package; validation refuses an unknown feed and a
  trigger that fires more often than every 5 minutes (an `INTERVAL` under `PT5M` or a
  cron with a shorter gap), so a schedule cannot load the source system.
- The schedule run lasts as long as the feed run: it ends `SUCCEEDED` with the feed's
  counts (`received`, `inserted`, `updated`, `unchanged`, `deleted`, `rejected`) or
  `FAILED` with the feed's error, and the administration's schedule history shows it.
- An occurrence that finds a run of the feed already waiting or running ends
  `SUCCEEDED` with `skipped: true` instead of queueing a second run.
- An administrator can still run the feed at any time with
  `mozaik dataset feed run`, independently of the schedule.

### Sending a digest of open work

`platform.notification.digest` sends one notification listing open work, for example
"every Monday at 8:00, the approvals waiting more than three days, to operations". Put the
selection in a [view](views.md) (here a TASK view filtering `created_at` `before`
`{"kind": "relativeDate", "offset": "-P3D"}`) and name it:

```json
{
  "id": "ops.weekly-approval-digest",
  "label": "Weekly approval digest",
  "enabled": true,
  "trigger": { "type": "CRON", "expression": "0 0 8 ? * MON", "timezone": "Europe/Zurich" },
  "action": {
    "actionKey": "platform.notification.digest",
    "input": {
      "recipientGroupKey": "ops.approvers",
      "viewKey": "ops.approvals-waiting",
      "title": "Approvals waiting more than three days",
      "intro": "These approvals have waited more than three days:",
      "limit": 10,
      "dedupeKey": "ops.weekly-approval-digest:${schedule.runDate}",
      "emailImmediately": true
    }
  },
  "policy": { "misfireHandling": "SKIP", "concurrency": "ALLOW_PARALLEL" }
}
```

- Recipients: `recipientGroupKey` (a group, team or department: its active members, at most
  200) or `userId`, exactly one.
- Selection: `viewKey`, a single-scope view, or `query` with `scope`, `text`, `filters` and
  `sort` as in a view; exactly one. A view lists in its own `sort` order; `sort` on the
  input overrides it. Not `CASE` or `PROCESS` scope (see below).
- **Each recipient's list is read as that recipient**: the view's sharing and space access
  and the search permissions apply to them, not to a run-as user. A member who may not open
  the view gets nothing; if no recipient may, the action fails (an unknown view fails the
  same way). Members may therefore receive different lists. A TASK view shows a member only
  the tasks they may see (their own, their groups' and queues'), so a team digest of "overdue
  reviews" does not report a colleague's late task: route the escalation to the team instead
  (a task deadline's escalation task to the group) and digest that, or send the digest to a
  tenant administrator. A run with `emptyCount` equal to `recipientCount` usually means this.
- The platform formats the notification: `intro`, then one line per item (its title, cut
  to 120 characters, and a link: absolute in the platform's workspace, or under
  [`email.linkBaseUrl`](notification-policy.md#e-mail-settingsjson) when the tenant set it),
  then "… and N more" when the view holds more than `limit` items (default 10, at most 25).
  Titles cannot add lines and there is no template; a task's line is its task definition's
  `label`, so case data (the flat, the amount) never appears in it. For a different layout use
  a process and `platform.notification.send`.
- A recipient with nothing open gets no notification unless `sendWhenEmpty` is true.
- `title` is required; `priority`, `type` (default `DIGEST`), `targetRoute` (for example the
  view's page) and `emailImmediately` (e-mail through the tenant's SMTP server) work as on
  [`platform.notification.send`](bpmn-definitions.md#notifications-from-a-process).
- `dedupeKey` with `${schedule.runDate}` sends one digest per member per day, even when the
  occurrence is retried, but it also swallows a second `run_schedule_now` the same day (a test
  after a change returns the first notification). `${schedule.scheduledAt}` keys the
  occurrence instead: retries still deduplicate, a manual run sends again; each member's key is `<dedupeKey>:<userId>`. Without it the
  action request is the key.
- A recipient group without members gives `recipientCount: 0` and the run still SUCCEEDS:
  a freshly seeded group is empty until people are added, so check `recipientCount`.
- The run output has counts only: `recipientCount`, `notifiedCount`, `emptyCount`,
  `noAccessCount` and `notifications` (`userId`, `notificationId`, `itemCount`, `total` per
  notified member). The items stay in the recipients' notifications.

The same action works from a BPMN service task. One run searches once per recipient, so a
large group on a short interval is real load: keep digests daily or weekly.

## Authoring checklist

- Author one object per file under the module's declared `schedules` directory.
- Choose a supported trigger and policy; distinguish elapsed intervals from local
  time and Quartz cron. Do not invent singleton, catch-up or calendar policies.
- For built-in launch actions, resolve an active tenant member for `runAsUserId` and
  verify the action's input contract. For `platform.case.startForEach`, make sure that
  user can see the records the query should match, and size `maxCases` above the
  expected number of records; use `skip: "any"` for a once-per-record case such as a
  reminder. For `platform.case.checkServiceLevels`, use
  empty input and no run-as user; keep SLA budgets in case types.
- For `platform.dataset.runFeed`, name a feed the package declares and keep at least
  5 minutes between firings.
- For `platform.notification.digest`, name a single-scope view (or a query) the recipients
  may open, of scope `TASK`, `ENTITY`, `FILE`, `DOSSIER`, `FOLDER` or `LINK`: a `CASE` or
  `PROCESS` view currently fails when the digest runs (`Record access unavailable for CASE`),
  and validation does not catch it. For open cases, digest the open tasks of those cases, a group of at most 200 active members, and a `dedupeKey` per occurrence.
- Distinguish dispatch success from target completion, and a manual run from an
  observed automatic firing. Account for queueing, the 100-case SLA batch and
  indexing before promising a monitoring deadline.

## Connects to

- [Case types](case-types.md) — `platform.case.start` starts a case type (`typeKey`), `platform.case.startForEach` one per matching record; `platform.case.checkServiceLevels` evaluates case-type `serviceLevels`.
- [BPMN definitions](bpmn-definitions.md) — `platform.workflow.startProcess` starts a deployed process.
- [Agents](agents.md) — `platform.agent.run` launches an agent run.
- [Datasets](datasets.md) — `platform.dataset.runFeed` runs a dataset feed.
- [Views](views.md) and [Notification policy](notification-policy.md) — `platform.notification.digest` sends a view's open items to a group, in the app and by e-mail.
- [Task definitions](task-definitions.md) — late-work reminders and escalation belong to task `sla`, not schedules.
- [Business calendars](business-calendars.md) — schedule triggers do not follow business calendars.
