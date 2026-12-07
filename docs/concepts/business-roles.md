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

**Keep the boundary clear.** Declaring a business role does not grant access, add tenant membership or resolve a user automatically; a role removed from the configuration can no longer be assigned. OWNER and TENANT_ADMIN are platform membership roles, not replacements for the tenant’s business vocabulary.

Full contract: [businessRoles schema](../../contracts/schema/modules/business-roles.schema.json).

## Connects to

- [Organization seeds](organization-seeds.md) — the members and groups a role is assigned to on the tenant.
- [Module packages](module-packages.md) — role keys carry the owning module's `definitionNamespace`.
