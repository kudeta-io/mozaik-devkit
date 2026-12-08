---
title: "From a business request to a design"
description: "Turn a broad business request into questions, a solution design the user agrees to, and slices that each validate."
---

People describe what they want in business terms: *"we need reporting on our ERP data"*,
*"automate our supplier invoices"*, *"each client onboarding should be tracked"*. None of these
names a concept. This guide turns such a request into a design the user agrees to, then into
small changes that each pass validation. For the choice between individual concepts, read
[Choose the smallest correct Mozaik design](architecture-decisions.md).

## 1. Size the request

| Size | Looks like | Do |
| --- | --- | --- |
| A change | "Add a due date to invoices", "run the check every 15 minutes" | Edit, validate, report. |
| A feature | "Extract invoice numbers automatically", "a dashboard of open tasks" | Pick the concepts from [Features](../features.md), then edit and validate. |
| A capability | "Reporting on our ERP exports", "client onboarding from signature to open account" | Steps 2 to 5: questions, a design the user approves, then slices. |
| A department | "Make our back office paperless", "everything finance needs" | Agree on a list of capabilities and their order first; then treat each one as a capability. |

Never start writing files for a capability or a department before the user has agreed to the
design. A wrong guess costs them a review of many files they did not want.

## 2. Recognise the patterns

Most capabilities are one of the [solution patterns](../features.md#solution-patterns), or a
combination of two or three: reporting on data from other systems, watching the work, incoming
documents becoming work, following a matter, requests and approvals, producing documents, answers
from documents, keeping records, connecting systems, agents that analyse, a workspace for a team.
Each pattern lists the features it combines and the questions to settle first.

Check what the tenant already has before proposing anything new: `mozaik status`, the selected
modules and their spaces, document types, records and processes. Extending what exists is almost
always better than a parallel structure.

## 3. Ask only what changes the design

Ask the pattern's "decide first" questions that the request leaves open, at most five at a time,
in the user's vocabulary. A question earns its place only if a different answer leads to a
different design. For everything else, choose a sensible default and say so as an assumption.

Good: *"Does the data have to refresh by itself, or is a monthly export you upload enough to
start?"* Not useful: *"Which column types do you want?"*; read them from a sample file instead.
Ask for sample data, a sample document or a screenshot of today's report: one real file answers
many questions.

## 4. Propose the design

Write the design in business language first and concepts second. Keep it to one screen:

- **Outcome:** what people will be able to do or see, and who.
- **How it works:** the patterns, in the order the work flows, and what people do versus what
  the platform or an agent does.
- **What gets built:** per pattern, the features and the main definitions (with the keys you
  intend to use), and what is reused from the existing configuration.
- **Data and access:** where data comes from, who may see it, which secrets an administrator sets.
- **Limits:** what the platform does not do here (from the features' limits and the concept
  pages), and the workaround if there is one.
- **Slices:** the order of delivery (step 5).
- **Assumptions and open questions.**

Name a platform gap plainly. Do not design around a capability you could not find in the
concept pages or the [catalogs](../features.md); a missing action or tool is a gap to report,
not one to imitate with prompts or scripts.

Gaps earlier builds ran into, so you can name them early instead of rediscovering them:

- A decision or condition cannot check whether the requester belongs to a group. Ask it
  in the form and keep `approval.excludes: ["requester"]` (see
  [BPMN definitions](../concepts/bpmn-definitions.md#assigning-a-user-task-from-process-data)).
- Process timers are literal; deadlines computed from a date the user enters need a case
  ([case types](../concepts/case-types.md), `inputDateBindings`).
- Catalog record search matches exact values only, and catalog members are not in ENTITY
  views: there is no "warranty ends in the next 90 days" list over catalog records.
- Metadata fields cannot be calculated (no "end date minus three months").
- `export_diagnostics` covers cases, tasks, generations and graph runs, not a plain
  process: a failed service task there is seen only as a process that does not move on.
  Start processes from a case when you need that evidence. Cancel finished test cases
  with `cancel_case` (they stay on the tenant, cancelled) and list them in your report.
- Organization seeds cannot make anyone an administrator, and there is no grant for
  writing entities or catalog records: a tenant administrator promotes the editors.
- You cannot act as another member. A tenant administrator can complete tasks assigned to
  other people and to groups they are not in, so your test proves the routing (who the task
  goes to). To check that others are kept out, `check_record_access` (kind, id, `userId`)
  answers whether a given member can read a case, task, process, entity record or document,
  and why not. A step that excludes the requester or an earlier
  step's person (four-eyes) refuses you even though `get_task_context` says `canAct: true`:
  say the approval itself needs two real logins.
- Plain entity records are created only by seeds or people in the app; the admin tools read
  them with `explorer_query` scope ENTITY.
- A schedule's `runAsUserId` needs a member's user id: `mozaik members <e-mail>` prints it.
  Ask which member the schedule runs as; validation does not check that the id is a member.
- Case service levels count elapsed time; only task deadlines follow a business calendar.
- Working time counts only forward: a task's `sla` runs from its creation or assignment, and
  `dateBindings` offsets are calendar periods. "Due 5 working days before the deadline" cannot be
  computed; say so and agree on an approximation. A task's due date cannot come from a process
  variable either.
- A digest (`platform.notification.digest`) lists the open items of a view or search, not dataset
  rows, and no workflow action runs a dataset query: "e-mail me the large open orders from the
  ERP" becomes a notification that links to an app or dashboard showing them.
- Dataset rows are not filtered per viewer. For "each sales rep sees their own figures", give
  each rep (or team) a dashboard whose metrics pass the rep as a fixed query parameter and grant
  it to that rep's group only: a dashboard grant shows its figures without a dataset grant
  ([dashboards](../concepts/dashboards.md)). It costs one dashboard and one group per rep.
- Datasets are loaded by import (`mozaik dataset import`, or in the app) or by a JDBC or HTTP feed;
  there is no file-drop, SFTP or mailbox feed.
- After a case's process ends, the case keeps `IN_PROGRESS`; build "open" and "done" lists on
  case data you write at the decision (`platform.case.updateData`).
- Case business data holds no dates. A list by one business date (contract end, next review)
  uses the case's `response_due_at`, filled from a case task
  ([case types](../concepts/case-types.md), `responseDueAtVariable`); a second date per case
  cannot be listed.
- Access cannot follow a person named on the record: there is no rule "the relationship
  manager named on the case sees it and its documents", and the case owner is whoever started
  it. Routing tasks to that person works; restricting who sees the case does not. Say so
  plainly when the request asks for it.
- No workflow action reads or updates an entity record, and a form's entity selector stores
  only the record id: a process cannot read the selected unit's building or the tenant's
  address. Ask for the values the process needs in the form, or keep the lookup in a decision.
- Nothing renders a document from a template and case data without an agent: a generated
  letter needs an AI provider, and there is no workflow action to send a letter by ePost (a
  person sends it from the ePost workspace).
- Another system cannot open a case: an inbound API starts a process or correlates a message,
  and only a schedule starts cases (`platform.case.start`, `startForEach`). A complaint or order
  pushed by a website is a process; if it needs a case file, say a schedule picks it up.
- There is no fan-out over people: "one read-and-understood task per member of departments X
  and Y" has no action (`startForEach` starts cases from records, on a schedule). Assign one task
  to the group, or keep a register of the people as entity records.
- Views and dashboards cannot group or count by case data or process variables (dashboard
  `groupBy` takes only user fields): "complaints per category" needs one view and metric per
  value, or a dataset. There is no "last month" date preset (`THIS_MONTH`, `LAST_30_DAYS`).
- Removing an entity seed from a package is refused at activation
  (`runtime.removal.unsupported`), although review allows it, and a changed value on a seed
  already applied is kept as the tenant has it: keep demo seeds out of a package meant for
  production from the start.
- Entity seed values must match their type exactly (a `DECIMAL` is a string such as `"82.5"`):
  a wrong one stops the activation halfway and leaves the tenant in maintenance
  ([entity seeds](../concepts/entity-seeds.md)). `mozaik validate` checks them; never activate
  past a local error.

## 5. Build in slices

Each slice is small, passes `mozaik validate`, and gives the user something they can see once it
is activated. Order slices so that the riskiest assumption is tested first, usually the data or
the documents, not the screens. Keep pushing and activating for the user to decide.

## Worked example: reporting on exported data

*"We are an IT services company. Our ERP and our ticketing tool can export CSV files. We want to
see revenue and margin per client and contract every month, the hours and workload of each
employee, and later have it refresh by itself. Some views are for management only."*

**Patterns:** reporting on data from other systems, plus a workspace for the management team.

**Questions worth asking:** which exports exist (a sample of each); how revenue and margin are
calculated today; which figures each audience sees, and which are management only; how often the
numbers must be current, and whether the ERP database or an API can be reached for a feed later.

**Design, in short:**

- A [dataset](../concepts/datasets.md) per audience (access applies to a whole dataset): for
  example `ops` (tickets, hours) for team leads and `finance` (invoices, contracts, costs) for
  management, each with fact and dimension tables derived from the sample exports. Money is
  `DECIMAL`; the columns that queries filter or join on are indexed.
- Named queries for each figure (`revenue_by_client_month`, `hours_by_employee`), checked at
  activation and tried with `mozaik dataset query` once data is loaded.
- A [dashboard](../concepts/dashboards.md) per audience for the standard figures: a dataset
  metric shows a named query's result as a number, a line or bar chart, or a breakdown.
  [Apps](../concepts/apps.md) draw what dashboards do not (tables with filters, downloads, other
  chart types). Each app lists the named queries it may run; a chart library is copied into the
  bundle, because apps have no network access. A Claude artifact the user
  already likes can be [converted](converting-artifacts.md).
- A management [space](../concepts/spaces.md) that places the apps and datasets in its menu.
- Read access per audience: tenant administrators can query every dataset; other members need
  the `read` action on the `dataset` resource. Check [Authorization](../concepts/authorization.md)
  for whether the policy accepts that resource in your platform version, and say so in the design
  if it does not.
- Later, a feed per table from a `JDBC` or `HTTP` [integration](../concepts/integrations.md), run by
  a [schedule](../concepts/schedules.md); the database password is a secret the administrator sets.
- Optionally, an [agent](../concepts/agents.md) granted the dataset tools, so managers can ask
  questions about the figures in plain language.

**Slices:**

1. The dataset tables and two named queries; the user imports the sample files with
   `mozaik dataset import` and checks the figures with `mozaik dataset query`.
2. The first app, showing one figure the user knows by heart, so they can trust it.
3. The remaining apps, the space and the access rules.
4. Feeds and their schedules, replacing the manual imports.
5. The data assistant, if wanted.

**Limits to state:** dataset rows are read-only reporting data (people do not edit them in
Mozaik); access is per dataset, not per row, and depends on the dataset grant above; feeds reach only hosts an operator has allowed; apps
cannot call external services or models themselves.

## Worked example: incoming invoices

*"Supplier invoices arrive in a shared mailbox. Get them recognised, check them against the
supplier list, have anything over 10,000 approved by the CFO, and tell us what is overdue."*

**Patterns:** incoming documents become work, requests and approvals, watching the work.

**Design, in short:** a Gmail [source](../concepts/sources.md) into an
[intake profile](../concepts/intake-profiles.md) on the Deep pipeline; a supplier-invoice
[document type](../concepts/document-types.md) with its [terms](../concepts/terms.md); suppliers
as a [catalog](../concepts/catalogs.md); a [decision](../concepts/decisions.md) for the approval
threshold; an approval [task](../concepts/task-definitions.md); a view of overdue invoices and a
[dashboard](../concepts/dashboards.md) counting them. **Slices:** document type and manual upload
first, then AI recognition with the tenant's own key, then the mailbox, then routing and approval,
then the dashboard. **Limits:** recognition needs the tenant's AI provider key; the mailbox
authorization is set on the tenant after activation; payment is outside the platform.
