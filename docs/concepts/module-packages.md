---
title: "Module packages"
description: "A module packages related definitions and resources as a versioned capability."
---

A module packages related definitions and resources as a versioned capability.
Its root is `manifest.json`. Use one for correspondence, purchasing or mailroom
behavior that should be reused without owning the tenant’s complete configuration.
Every configuration is made of one or more modules; a module never stands in for the
configuration itself.

**Example schema:** [Module package](../../contracts/schema/tenant-configuration-module.schema.json).

```json
{
  "apiVersion": "mozaik.kudeta.io/tenant-configuration-module/v1",
  "kind": "TenantConfigurationModule",
  "metadata": {
    "key": "office-base",
    "name": "Office base"
  },
  "definitionNamespace": "office",
  "role": "business-capability",
  "dependencies": [],
  "definitions": {
    "taxonomy": "src/taxonomy",
    "documentTypes": "src/document-types"
  }
}
```

## Manifest fields

- `metadata`: `key` and `name` are required; `version` is required only for a standalone
  module (see below). `description`, `publisher`, `industry`, `useCases` and `license` are
  descriptive.
- `definitionNamespace`: the stable namespace (lower-case letters, digits and hyphens) of the
  identities the module owns, for example `office` for `office.supplier-invoice`. It must equal the `namespace` the configuration selects the module
  under.
- `role`: `business-capability` (a business capability such as correspondence or a mailroom) or
  `shared` (vocabulary and building blocks other modules depend on). It describes the module for
  people and tools; it grants nothing and composition does not change behavior because of it.
  `mozaik init` writes `business-capability`.
- `compatibility`: `minMozaikVersion` and `requiredFeatures`. A module's `minMozaikVersion`, when
  given, must equal the configuration's own `compatibility.minMozaikVersion`, otherwise
  composition fails. The required features of all modules and of the configuration are combined
  into the composed configuration's requirements.
- `dependencies`: the modules whose definitions this one references, by namespace. A list
  (`["ingestion"]`) resolves them inside the same configuration; an object
  (`{ "company-directory": "2.0.0" }`) pins each to an exact version, for a standalone module.
- `definitions`: maps each concept key to the directory (or, for `aiConfig` and `authorization`,
  the file) that holds its definitions. Every concept page names its key.

A typical source layout is:

```text
package-manifest.json
tenant-settings.json
modules/office/manifest.json
modules/office/src/document-types/supplier-invoice.json
modules/office/src/document-seeds/settings.json
modules/office/src/document-seeds/documents/letter-template.json
modules/office/resources/office/letter.typ
```

Collection paths hold **one JSON object per definition**. `settings.json` holds
concept metadata, never the collection itself. `aiConfig` and `authorization`
are singleton documents; `translations` is a directory of dictionaries. For
multi-collection concepts use the catalog’s subdirectories. Filenames are for
navigation; references use explicit identities. Optional `$order` controls authored
ordering and is removed from runtime indexes. Keep resource paths local to their
owning module and avoid collisions when composing modules. The exact storage
rules are in [definition sources](../../contracts/schema/definition-sources.json).

Module source directories are independent: two modules may store the same definition kind at
different relative paths. Document seed settings provide the default namespace; individual
documents and dossiers may declare `namespace`. Composition preserves each source namespace, so
renderer template and asset references continue to resolve to the owning module. Dossier links
resolve within the document seed namespace.

## Modules inside a configuration

Most modules live inside one configuration (`path` in `package-manifest.json`) and change with
it: the configuration's version identifies them. Such a module needs no version of its own, and
its dependencies on other modules of the same configuration are listed by namespace:

```json
{
  "apiVersion": "mozaik.kudeta.io/tenant-configuration-module/v1",
  "kind": "TenantConfigurationModule",
  "metadata": { "key": "office-domain", "name": "Office domain" },
  "definitionNamespace": "office-domain",
  "dependencies": ["ingestion"],
  "definitions": { "documentTypes": "src/document-types" }
}
```

Edit such a module in place. Do not add or bump module versions for a change, and
omit `version` from its selection in `package-manifest.json`. A `version` that is
present is still checked: a selection's `version` must equal the module's, and a
dependency written as `{ "namespace": "version" }` pins that exact version, so keep
existing pins consistent or replace them by the list form.

## Modules shared by several configurations

A module that several configurations use (one per tenant, or a showcase and a customer) can live
once, outside them: in a sibling folder or in a git repository. Each configuration selects it with
`source` instead of `path`; the `mozaik` CLI copies it to `modules/<key>` before it validates or
pushes, so the tenant receives an ordinary package. A git source is pinned to a commit in
`mozaik.sources.lock.json` until `mozaik sources update`. See
[Module sources](configuration-packages.md#module-sources).

The shared module's `metadata.key` and `definitionNamespace` must equal the `key` and
`namespace` of every selection that uses it, and it may contain no symbolic links. Keep
tenant-specific rules out of it: they belong in a module of the configuration itself.

## Standalone modules

A standalone module is built, versioned and distributed on its own (as a `.mozaikmod`
artifact) and installed into a tenant's existing configuration.

```json
{
  "apiVersion": "mozaik.kudeta.io/tenant-configuration-module/v1",
  "kind": "TenantConfigurationModule",
  "metadata": { "key": "acme-offers", "version": "1.0.0", "name": "Acme Offers" },
  "definitionNamespace": "acme-offers",
  "dependencies": { "company-directory": "2.0.0" },
  "definitions": { "caseTypes": "src/caseTypes", "views": "src/views" }
}
```

- It requires `metadata.version` and a stable `definitionNamespace`; its dependencies are keyed
  by namespace and pin exact versions.
- Use qualified identities such as `acme-offers.offer` and `acme-offers.review`. References
  must use the exact qualified target identity. No module, including one named `base`, has
  implicit dependency privileges.
- Keep resources under unique paths such as `resources/acme-offers/`; composition rejects
  collisions rather than overwriting another supplier's assets. Namespacing does not grant
  permissions.
- It cannot contain tenant-wide `aiConfig`, `authorization`, `notificationPolicy` or
  `toolPolicy`: the configuration owns those. A module supplies its own agents (with narrowly
  scoped per-agent tool rules), roles, spaces, navigation and views. It cannot silently patch
  another module's definitions; author explicit configuration-level integration instead.
- A published version is immutable: publish changes as a new version with the same key and
  namespace. A selection that carries `sha256` pins the module's exact contents and a mismatch
  blocks composition, so do not edit an installed module's files inside a configuration. Do not
  hand-edit generated locks or checksums.
- Never package tenant memberships, provider credentials or test identities as business data.

## Installing, upgrading and removing

Installing a module composes a new complete configuration; it never replaces the tenant's
configuration with the module alone. With the `mozaik` CLI, every change goes through the
configuration:

1. Add the module under `modules/<name>/` and select it in `package-manifest.json` (namespace,
   key, path and, for a standalone module, its `version`). To upgrade, replace its files by the
   new version and update the selection's `version`. To remove it, delete the selection and its
   directory; the remaining modules' dependencies must still resolve, and removing the last
   module is not a valid configuration.
2. `mozaik validate`: local structure and schema checks, then the tenant's validation, which
   composes the complete configuration and checks dependencies and references.
3. `mozaik push` stores it as a new inactive version; `mozaik review` shows the activation plan;
   `mozaik activate` activates it.

To roll back, activate a previously activated version. Removal is not data erasure: stored
versions and business records remain, and existing cases and executions keep their
configuration snapshots.

## Configurations and modules compared

| | Configuration | Module |
|---|---|---|
| Root | `package-manifest.json` | `manifest.json` |
| Kind | `TenantConfigurationPackage` | `TenantConfigurationModule` |
| API version | `mozaik.kudeta.io/tenant-configuration-package/v2` | `mozaik.kudeta.io/tenant-configuration-module/v1` |
| Artifact | `.mozaikpkg` | `.mozaikmod` (standalone module) |
| Owns | Module selection, exact pins, tenant settings and tenant-wide policy | Its definitions, resources and declared contributions |
| Deployment | Complete desired tenant setup | Composed with the other modules of a configuration |

Both artifacts are ZIP files with their manifest at the root, individual source JSON files
under `src/`, resources and checksums. There is no implicit network registry resolution or
floating `latest` dependency.

## Connects to

- [Configuration packages](configuration-packages.md) — `package-manifest.json` selects each module by `namespace`, `key` and `path` or `source`.
- [Tenant settings](tenant-settings.md) — owned by the configuration, never by a module.
- [AI configuration](ai-configuration.md), [Authorization](authorization.md), [Notification policy](notification-policy.md) and [Tool policy](tool-policy.md) — tenant-wide concepts a standalone module cannot contain.
- [Document seeds](document-seeds.md) — seed namespaces keep a module's resources resolving to that module.
- [Business roles](business-roles.md) — role keys must start with the module's `definitionNamespace`.
