---
title: "Business roles"
description: "Business roles provide stable names for responsibilities in the tenant’s domain, such as case coordinator or technical reviewer."
---

**Concept key:** `businessRoles`. **Source:** a directory selected by `definitions.businessRoles`.

Business roles provide stable names for responsibilities in the tenant’s domain, such as case coordinator or technical reviewer. Use them when configuration needs a business concept that should survive changes in staff assignments. Do not use them for the people and groups themselves: those are the tenant's [organization](organization-seeds.md).

The package declares the role; a tenant administrator assigns it to active members and groups on the tenant, and each change of those assignments is audited. In a module with a `definitionNamespace`, role keys must start with that namespace (`office.` below). This vocabulary is distinct from the organization's units and from platform membership roles.

**Example file:** `src/business-roles/technical-reviewer.json`.

**Example schema:** [businessRoles-roles.schema.json](../../contracts/schema/definitions/businessRoles-roles.schema.json).

```json
{
  "key": "office.technical-reviewer",
  "name": "Technical reviewer",
  "description": "Reviews technical completeness of a service request."
}
```

## What holding a role gives

A member holds a role when a tenant administrator assigns it to them, or to a group they belong to (directly or through another unit). The role then counts wherever the package names it:

- **Authorization policies**: a grant whose subject is `{"type": "role", "key": "office.technical-reviewer"}` applies to every holder (see [Authorization](authorization.md)). `mozaik validate` refuses a `role` subject with a namespaced key the package does not declare (`authorization.subject.businessRole.unknown`).
- **Review lists**: an entity type's `publication.reviewerRoles` and `publisherRoles`, a document generation's `reviewerRoles`, its `workspace.actions[].roles` and `approvalRequirements.override.roles`, and a document seed's `reference.reviewerRoles` accept a holder of a listed business role as well as a member with a listed membership role.

A tenant administrator assigns roles in the workspace or, when testing a package, with the admin MCP tools `list_business_role_assignments` and `set_business_role_assignments`. A change of assignment applies from the member's next request. Only active human members hold business roles: service accounts and agents never do, even in an assigned group, and a role held in one tenant counts in no other.

**Keep the boundary clear.** Declaring a business role grants nothing by itself: access comes only from a grant or a review list that names it, and only for the people assigned to it. It does not add tenant membership, change ACL entries or assign tasks; a role removed from the configuration can no longer be assigned and no longer counts for anyone. OWNER and TENANT_ADMIN are platform membership roles, not replacements for the tenant’s business vocabulary; a membership role key never contains a dot, so it cannot be mistaken for a business role.

Full contract: [businessRoles schema](../../contracts/schema/modules/business-roles.schema.json).

## Connects to

- [Organization seeds](organization-seeds.md) — the members and groups a role is assigned to on the tenant.
- [Authorization](authorization.md) — `role` subjects grant to the holders of a business role.
- [Module packages](module-packages.md) — role keys carry the owning module's `definitionNamespace`.
