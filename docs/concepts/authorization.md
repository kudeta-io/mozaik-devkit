---
title: "Authorization"
description: "Authorization declares access-level vocabulary, subject aliases and policy-file selections."
---

**Concept key:** `authorization`. **Source:** a singleton file selected by `definitions.authorization`.

Authorization declares access-level vocabulary, subject aliases and the policy files that grant or deny actions on resources. Use it to express who may read, administer or act on supported resource types, such as a dashboard only managers may open or a dataset a team may query, independently of menu placement.

It is **tenant-wide**: it belongs to the configuration, and a standalone module cannot contain it. The module that selects it must not declare a `definitionNamespace` (the tenant refuses it with `namespace.module.unsupported`): keep it in a module without one, such as an `access` module, and name other modules' namespaced keys (groups, dashboards, datasets) in full. Existing runtime ownership, membership and identity checks remain in force alongside authored policy.

The package manifest still gives that module a `namespace` (every module entry needs one); only
the module's own `manifest.json` leaves out `definitionNamespace`:

```json
{ "namespace": "access", "key": "access", "path": "modules/access" }
```

```json
{
  "apiVersion": "mozaik.kudeta.io/tenant-configuration-module/v1",
  "kind": "TenantConfigurationModule",
  "metadata": { "key": "access", "name": "Access" },
  "definitions": { "authorization": "src/authorization/index.json" }
}
```

## The index file

The singleton (for example `src/authorization/index.json`, selected with `"authorization": "src/authorization/index.json"`) lists the policy files and optionally an access-levels file and a subject-aliases file. Paths are relative to the index file.

**Example file:** `src/authorization/index.json`.

**Complete example package:** [dashboard-package](../../examples/dashboard-package/package-manifest.json): its `access` module keeps the authorization index in a module of its own.

**Example schema:** [authorization.schema.json](../../contracts/schema/modules/authorization.schema.json).

```json
{
  "apiVersion": "mozaik.kudeta.io/authorization/v1",
  "kind": "AuthorizationModule",
  "accessLevels": "access-levels.json",
  "subjectAliases": "subject-aliases.json",
  "policyFiles": [
    "policies/office-access.json"
  ]
}
```

### Task operator override

`tasks.operatorOverride` (default `true`) decides whether tenant operators (`OWNER`,
`TENANT_ADMIN`, `ORG_MANAGER`) may act on a task that is not theirs, generic or case: complete
it, claim a group or queue task they are not in, or assign it to themselves. Each such action is
audited as an override and never bypasses approval, requester exclusion or four-eyes. Set it to
`false` when only a task's own people may decide it: operators then act like any member and may
still reassign the task to someone else (see [Task definitions](task-definitions.md)). The index
still needs its policy files; one with `"grants": []` is enough.

```json
{
  "apiVersion": "mozaik.kudeta.io/authorization/v1",
  "kind": "AuthorizationModule",
  "policyFiles": [
    "policies/office-access.json"
  ],
  "tasks": {
    "operatorOverride": false
  }
}
```

## Policy files

A policy file holds `grants`. Each grant has an `effect` (`ALLOW` or `DENY`), one or more `subjects`, one or more `resources`, and either explicit `actions` or an `accessLevel`. An optional `id` names the grant and an optional `condition` restricts it.

- **Subjects** have a `type` and a `key`: `tenantRole` (a membership role such as `OWNER`, `TENANT_ADMIN`, `ORG_MANAGER` or `USER`), `role` (a [business role](business-roles.md) key such as `office.accountant`, matching every member assigned that role directly or through a group; a membership role key such as `USER` is also matched against the member's tenant role. A namespaced key the package does not declare as a business role fails `mozaik validate` with `authorization.subject.businessRole.unknown`), `team`, `group` or `department` (an organization unit key, matching the unit's type; members of a unit nested in it count too), `agent`, `chatbot`, `workflow`, `schedule`, `integration`, `system`, or `alias` (a subject alias, expanded when the configuration is composed).
- **Resources** have a `type` (`document`, `dataset`, `app`, `folder`, `dossier`, `view`, `dashboard`, `list`, `kvStore`, `decision`, `schedule`, `action`, `agent`, `chatbot`, `integration`, `secretDefinition`, `taskDefinition`, `workflowDefinition`, `tenantConfigModule`) and either a `key` or `"scope": "tenant"` for every resource of that type. `appliesToChildren` extends a grant on a container, such as a folder, to the resources below it. Name a `dataset` or an `app` by its definition key (`bi.gold`); composition turns it into the runtime name, which is also accepted. A `dataset` or `app` key that matches no definition in the package fails `mozaik validate` with `authorization.resource.unknown`.
- **Actions** are `read`, `list`, `search`, `create`, `write`, `update`, `delete`, `share`, `admin`, `execute`, `approve`, `configure`, `download`, `upload`, `import`, `rotate`, `pause`, `resume` and `refresh`. `import` applies to a `dataset`: it lets the subjects load its tables (see [Datasets](datasets.md#who-may-query-and-import)).

**Example file:** `src/authorization/policies/office-access.json`.

**Example schema:** [authorization-policy.schema.json](../../contracts/schema/authorization-policy.schema.json).

```json
{
  "grants": [
    {
      "id": "managers-read-reports",
      "effect": "ALLOW",
      "subjects": [
        {
          "type": "alias",
          "key": "managers"
        }
      ],
      "resources": [
        {
          "type": "dashboard",
          "key": "office.overview"
        }
      ],
      "accessLevel": "viewer"
    }
  ]
}
```

### Document grants switch every document to the policy

Without a `document` grant, documents follow the platform's own folder and membership rules. One
grant with a `document` resource changes that for the whole tenant: every document action (`read`,
`search`, `download`, `create`, `write`, `delete`) is then decided by the policy for every member
except `OWNER` and `TENANT_ADMIN`, and whoever no grant allows is refused. Owners and tenant
administrators always keep full document access, upload included; a grant, even a `DENY`, cannot
hide documents from them. `ORG_MANAGER` and other members get only what the policy allows.
Uploading is `create` on `{"type": "document", "scope": "tenant"}`. So a policy that adds one
document rule must also grant the document actions every other role still needs. `mozaik validate`
warns with `authorization.document.policy.exclusive` at the first document grant.

## Access levels and subject aliases

An access level names a reusable set of actions, so grants can say `"accessLevel": "viewer"` instead of repeating the list. A subject alias names a reusable set of subjects.

**Example file:** `src/authorization/access-levels.json`.

**Example schema:** [authorization-access-levels.schema.json](../../contracts/schema/authorization-access-levels.schema.json).

```json
{
  "accessLevels": [
    {
      "key": "viewer",
      "actions": [
        "read",
        "list",
        "search"
      ]
    }
  ]
}
```

**Example file:** `src/authorization/subject-aliases.json`.

**Example schema:** [authorization-subject-aliases.schema.json](../../contracts/schema/authorization-subject-aliases.schema.json).

```json
{
  "aliases": [
    {
      "key": "managers",
      "subjects": [
        {
          "type": "tenantRole",
          "key": "TENANT_ADMIN"
        },
        {
          "type": "team",
          "key": "office.management"
        }
      ]
    }
  ]
}
```

**A grant on `document` switches every document check to the policy.** Without any grant
naming the `document` type, documents follow the platform's own ownership and sharing rules.
As soon as one grant names it (any key or `"scope": "tenant"`), every document action
(`read`, `search`, `upload`, `download`, ...) for every member, administrators included, needs a
matching allow: a single "accounting reads invoices" grant takes upload away from everyone
else (HTTP 403). Write the complete set (who uploads, who reads which documents) or leave
documents out of the policy. An `app` is governed the same way per key: once a grant names
an app, only its subjects may open it. Dashboards are always deny-by-default.

**Keep the boundary clear.** A visible space, a menu entry, an agent assignment or a knowledge base does not grant access; only grants and the platform's own ownership rules do. Do not invent subject types, resource types or action names, and do not assume an administrator automatically receives a policy-protected dashboard grant: name the roles explicitly. Test a policy as a user who should and one who should not have access.

Full contract: [authorization schema](../../contracts/schema/modules/authorization.schema.json).

## Connects to

- [Organization seeds](organization-seeds.md) — `team` and `department` subjects name organization unit keys.
- [Business roles](business-roles.md) — `role` subjects name business role keys; holders are assigned on the tenant.
- [Dashboards](dashboards.md), [Views](views.md), [Agents](agents.md), [Task definitions](task-definitions.md) and [BPMN definitions](bpmn-definitions.md) — resources of type `dashboard`, `view`, `agent`, `taskDefinition` and `workflowDefinition` name these definitions by key.
- [Decisions](decisions.md), [Lists](lists.md), [Key-value stores](key-value-stores.md), [Schedules](schedules.md), [Chatbots](chatbots.md), [Integrations](integrations.md) and [Secrets](secrets.md) — further resource types (`decision`, `list`, `kvStore`, `schedule`, `chatbot`, `integration`, `secretDefinition`).
- [Module packages](module-packages.md) — tenant-wide: a standalone module cannot contain it.
