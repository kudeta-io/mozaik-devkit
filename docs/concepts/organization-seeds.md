---
title: "Organization seeds"
description: "The tenant owns its organization: its departments, teams and groups, the people in them and how they relate."
---

**Concept key:** `organizationSeeds`. **Source:** a directory selected by `definitions.organizationSeeds`; collections: `units`, `people`, `relations`.

The tenant owns its organization: its departments, teams and groups, the people in them and how they relate. Configuration refers to that organization by key, for example a task offered to a group, and a package lists the units, people and relations it expects as seeds. `mozaik seed` creates the ones the tenant lacks and never changes or removes what it has; activation does not read the seeds. The activation review warns about a key the configuration names that the tenant does not have yet, which never blocks activation. Apply the seeds before activating (push, `mozaik seed`, review, activate): seeded documents and dossiers are shared with their groups once, at activation, and a group the tenant does not have then gets no access to them.

A seeded person whose email matches a tenant member becomes that member and keeps the member's own name (the seed's `name` is used only for a new member); anyone else becomes a new member, without administrator rights, who signs in once invited. Seeds never grant administrator roles and never pin identity ids or provider subjects.

**Example file:** `src/organization-seeds/units/example.json`.

**Example schema:** [organizationSeeds-units.schema.json](../../contracts/schema/definitions/organizationSeeds-units.schema.json).

**Complete example packages:** [invoice-routing-package](../../examples/invoice-routing-package/package-manifest.json), [purchase-request-package](../../examples/purchase-request-package/package-manifest.json).

```json
{
  "key": "office.reviewers",
  "type": "GROUP",
  "name": "Reviewers"
}
```

**Example file:** `src/organization-seeds/people/example.json`.

**Example schema:** [organizationSeeds-people.schema.json](../../contracts/schema/definitions/organizationSeeds-people.schema.json).

```json
{
  "key": "office.alex",
  "name": "Alex Example",
  "email": "alex@example.com"
}
```

**Example file:** `src/organization-seeds/relations/example.json`.

**Example schema:** [organizationSeeds-relations.schema.json](../../contracts/schema/definitions/organizationSeeds-relations.schema.json).

```json
{
  "parentKey": "office.reviewers",
  "childKey": "office.alex",
  "type": "MEMBER_OF"
}
```

**Keep the boundary clear.** Business entities and organization units serve different purposes. A supplier organization record is not a tenant member or a group. Seeds are a starting point for a tenant, not its source of truth: change people and memberships in the tenant's organization, not in a new package version.

## Fields

- Units: `key`, `type` (`DEPARTMENT` and `TEAM` structure the organization; `GROUP` gathers people for access, assignment and routing), `name`, optional `description` and `externalRef` (an identifier in another system, such as an identity-provider group).
- People: `key`, `name`, optional `email`, `kind` (`HUMAN` by default, or `SERVICE` for a service actor) and `role` (the tenant role of a new member, `USER` by default; administrator roles are refused).
- Relations: `parentKey`, `childKey` and `type`: the child is a member of (`MEMBER_OF`), administers (`ADMIN_OF`) or assists (`ASSISTANT_OF`) the parent. `parentKey` and `childKey` are plain keys (`^[a-z0-9][a-z0-9._-]*$`): a `user:<user id>` key is refused. To place an existing member in a group, seed a person with a plain `key` and the member's `email` and relate that key: `mozaik seed` links the person to the member.

Full contract: [organization seeds schema](../../contracts/schema/modules/organization-seeds.schema.json).

## Connects to

- [Task definitions](task-definitions.md) — assignment group keys (such as `candidateGroupKeys`) name organization units.
- [Intake profiles](intake-profiles.md) — `operatorGroupKeys` and `reviewerGroupKeys` name the groups that handle intake work.
- [Document seeds](document-seeds.md) — seeded documents and dossiers are shared with groups at activation.
- [Authorization](authorization.md) — `team` and `department` subjects name units.
- [Business roles](business-roles.md) — roles are assigned to members and groups on the tenant.
- [Entity seeds](entity-seeds.md) — business records, not people or groups.
