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

- **Subjects** have a `type` and a `key`: `user` (an [organization](organization-seeds.md) person key), `tenantRole` (a membership role such as `OWNER`, `TENANT_ADMIN`, `ORG_MANAGER` or `USER`), `role` (a [business role](business-roles.md) key such as `office.accountant`, matching every member assigned that role directly or through a group; a membership role key such as `USER` is also matched against the member's tenant role. A namespaced key the package does not declare as a business role fails `mozaik validate` with `authorization.subject.businessRole.unknown`), `team`, `group` or `department` (an organization unit key, matching the unit's type; members of a unit nested in it count too), `agent`, `chatbot`, `workflow`, `schedule`, `integration`, `system`, or `alias` (a subject alias, expanded when the configuration is composed).
- **Resources** have a `type` (`document`, `dataset`, `app`, `space`, `navigationItem`, `folder`, `dossier`, `view`, `dashboard`, `list`, `kvStore`, `decision`, `schedule`, `action`, `agent`, `chatbot`, `integration`, `secretDefinition`, `taskDefinition`, `workflowDefinition`, `tenantConfigModule`, `metadataField`, `documentType`, `taxonomyNode`, `retention`, `audit`, `privacy`) and either a `key` or `"scope": "tenant"` for every resource of that type. `appliesToChildren` extends a grant on a container, such as a folder, to the resources below it. Name a `dataset` or an `app` by its definition key (`bi.gold`); composition turns it into the runtime name, which is also accepted. A `dataset`, `app`, `metadataField`, `documentType` or `taxonomyNode` key that matches no definition in the package fails `mozaik validate` with `authorization.resource.unknown`. `metadataField`, `documentType` and `taxonomyNode` limit parts of a document: see [Metadata fields and classification](#metadata-fields-and-classification). `space` (a space key) and `navigationItem` (`<spaceKey>/<itemId>`, an item of that space's menu) decide who sees a space or a menu item: see [Access lists on spaces, menu items and apps](#access-lists-on-spaces-menu-items-and-apps); a key that matches no space or item of the package fails `mozaik validate` with `authorization.resource.unknown`. `retention` decides who manages [retention](retention.md#who-manages-retention); it takes only `"scope": "tenant"`. `audit` with the action `read` decides who reads and exports the audit log; it takes only `"scope": "tenant"` too, and nobody may until a grant says so, tenant administrators included. `privacy` decides who works on privacy requests (`update`) and who approves an erasure (`approve`); it is tenant-wide and closed by default in the same way.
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

Write the complete set (who uploads, who reads which documents) or leave documents out of the
policy. An `app` is governed the same way per key: once a grant names an app, only its subjects may
open it. Dashboards are always deny-by-default.

### Access that follows the classification and metadata

A `condition` on a `document` grant makes access follow what the document is. It can read
`resource.typeKey` (document type), `resource.metadata.<field key>`, `resource.taxonomyNodeKeys`
(a list: use `contains` with one node key), `resource.status` and `resource.path`, and compare with `eq`, `neq`, `in`, `notIn`, `contains`,
`startsWith`, `exists`, `gt`, `gte`, `lt`, `lte` and `between`; combine conditions with `all`,
`any` and `not`. A document without the value (no type yet, field empty) matches `notIn` and `neq`,
never `in` or `eq`. Access changes as soon as the document is classified or the value is saved.

```json
{
  "grants": [
    {
      "id": "members-work-with-ordinary-documents",
      "effect": "ALLOW",
      "subjects": [{ "type": "tenantRole", "key": "USER" }],
      "resources": [{ "type": "document", "scope": "tenant" }],
      "actions": ["read", "search", "download", "create", "write"],
      "condition": { "field": "resource.typeKey", "op": "notIn", "value": ["kyc_profile"] }
    },
    {
      "id": "compliance-works-with-kyc-documents",
      "effect": "ALLOW",
      "subjects": [{ "type": "group", "key": "office.compliance" }],
      "resources": [{ "type": "document", "scope": "tenant" }],
      "actions": ["read", "search", "download", "create", "write", "delete"],
      "condition": { "field": "resource.typeKey", "op": "eq", "value": "kyc_profile" }
    }
  ]
}
```

### Metadata fields and classification

Three resource types limit a part of the documents a member can already open. They never give access
to a document, and they do not switch documents to the policy. Changing metadata, the type or the
taxonomy always needs write access to the document first.

| Resource | Key | Actions | Decides who may |
|---|---|---|---|
| `metadataField` | a [term](terms.md) key | `read`, `write` | see the field's value; change it |
| `documentType` | a [document type](document-types.md) key | `write` | classify a document as this type, or take the type away |
| `taxonomyNode` | a [taxonomy](taxonomy.md) node key | `write` | add the node to a document, or remove it |

Each field, type and node stays open to everyone until a grant names it, separately for each action:

- An `ALLOW` grant leaves the action to its subjects: everyone else loses it.
- A `DENY` grant takes the action from its subjects only, and wins over an `ALLOW`.
- `"scope": "tenant"` names every field, type or node.
- Changing a field needs reading it: a hidden field can never be changed.
- `OWNER` and `TENANT_ADMIN` are never limited.

```json
{
  "grants": [
    {
      "id": "compliance-sees-the-risk-rating",
      "effect": "ALLOW",
      "subjects": [{ "type": "group", "key": "office.compliance" }],
      "resources": [{ "type": "metadataField", "key": "aml_risk_rating" }],
      "actions": ["read", "write"]
    },
    {
      "id": "compliance-decides-what-is-a-kyc-profile",
      "effect": "ALLOW",
      "subjects": [{ "type": "group", "key": "office.compliance" }],
      "resources": [{ "type": "documentType", "key": "kyc_profile" }],
      "actions": ["write"]
    }
  ]
}
```

A member without `read` on a field does not find it in the document's details, lists, filters,
groupings, search results or the assistant's answers about metadata, and searching for its value finds nothing
through the metadata. With `read` but not `write` the field is shown read-only. Saving the other
fields keeps the protected values, and a required field somebody may not change never blocks them.

Know the limits. The value may still stand in the document itself: hide the document when its content
is confidential. Dashboards show what they are built to show to everyone who may open them. Dossier
metadata is not covered. Automatic processing (AI extraction and classification, workflows, imports)
is not limited by the rights of the person who uploaded the document, while a person's own approval
of a suggestion and an agent's classification are. The conditions of these grants can use `actor.` and `tenant.` fields, not
the document's (`authorization.condition.resource.unsupported`), and an action other than those in
the table is refused with `authorization.action.unsupported`.

## Access lists on spaces, menu items and apps

A space, any item of its navigation and an app can carry an inline `access` list of subjects
(`user`, `team`, `group`, `department`, `role`, `tenantRole`, `alias`) instead of a grant in a
policy file: see [Spaces](spaces.md#who-sees-a-space-and-its-menu) and [Apps](apps.md). Composition
compiles each list into one grant of this policy, so one evaluator decides both:

```json
{
  "id": "inline-access:navigationItem:finance/reports",
  "effect": "ALLOW",
  "subjects": [{ "type": "group", "key": "office.management" }],
  "resources": [{ "type": "navigationItem", "key": "finance/reports" }],
  "actions": ["read"]
}
```

- A space becomes `space:<key>`, a menu item `navigationItem:<spaceKey>/<itemId>` and an app
  `app:<key>`. Aliases are expanded as in policy files. A package without an authorization module
  gets one from its lists.
- Grant ids starting with `inline-access:` are reserved for these grants; a policy file that uses
  one fails `mozaik validate` with `authorization.grant.id.reserved`. A list's subjects are checked
  like a grant's: only member subject types, declared business roles and known aliases.
- Once a list or a grant names a space, menu item or app, only the allowed subjects see it; a
  `DENY` grant still wins, so a policy file can take one person or unit out of a list. Without
  either, nothing changes. `OWNER` and `TENANT_ADMIN` always see every space, menu item and app;
  `ORG_MANAGER` follows the lists.
- Activation fails with `access.organizationKey.unknown`, listing the keys, when a list names a
  person, team, group or department the tenant lacks and the package does not seed.
- Hiding a space or a menu item protects nothing behind it: the target keeps its own grant
  (`app`, `dashboard`, `dataset`, view visibility, documents).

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

**Keep the boundary clear.** A visible space, a menu entry, an agent assignment or a knowledge base does not grant access; only grants and the platform's own ownership rules do. Restricting who sees a space or a menu entry does not protect what it opens either. Do not invent subject types, resource types or action names, and do not assume an administrator automatically receives a policy-protected dashboard grant: name the roles explicitly. Test a policy as a user who should and one who should not have access.

Full contract: [authorization schema](../../contracts/schema/modules/authorization.schema.json).

## Connects to

- [Organization seeds](organization-seeds.md) — `team`, `group` and `department` subjects name organization unit keys, `user` subjects person keys.
- [Spaces](spaces.md) and [Apps](apps.md) — inline `access` lists compile to `space`, `navigationItem` and `app` grants.
- [Business roles](business-roles.md) — `role` subjects name business role keys; holders are assigned on the tenant.
- [Dashboards](dashboards.md), [Views](views.md), [Agents](agents.md), [Task definitions](task-definitions.md) and [BPMN definitions](bpmn-definitions.md) — resources of type `dashboard`, `view`, `agent`, `taskDefinition` and `workflowDefinition` name these definitions by key.
- [Decisions](decisions.md), [Lists](lists.md), [Key-value stores](key-value-stores.md), [Schedules](schedules.md), [Chatbots](chatbots.md), [Integrations](integrations.md) and [Secrets](secrets.md) — further resource types (`decision`, `list`, `kvStore`, `schedule`, `chatbot`, `integration`, `secretDefinition`).
- [Module packages](module-packages.md) — tenant-wide: a standalone module cannot contain it.
