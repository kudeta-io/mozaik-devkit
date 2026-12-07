---
title: "Configuration packages"
description: "A configuration package selects the complete capability set for one tenant release."
---

A configuration package selects the complete capability set for one tenant release.
Its root is `package-manifest.json`; the v2 manifest explicitly lists the modules it is
made of, with their keys, namespaces and source paths. Use it to assemble office-wide policy
and several independently maintained capabilities into a reviewable release. Each tenant runs
exactly one active configuration; a version is a configuration stored on the tenant.

**Example schema:** [Configuration package](../../contracts/schema/tenant-configuration-package.schema.json).

```json
{
  "apiVersion": "mozaik.kudeta.io/tenant-configuration-package/v2",
  "kind": "TenantConfigurationPackage",
  "metadata": {
    "key": "example-office",
    "version": "1.0.0",
    "name": "Example Office"
  },
  "tenantSettings": "tenant-settings.json",
  "modules": [
    {
      "key": "office-base",
      "namespace": "office",
      "path": "modules/office"
    }
  ]
}
```

## Fields

- `metadata`: `key` and `name` are required; `version` is an optional label of your own.
  `description`, `publisher`, `industry`, `useCases` and `license` are descriptive.
- `tenantSettings`: path of the [tenant settings](tenant-settings.md) file, relative to the
  package root.
- `modules`: the selected modules. `namespace` must equal the module's `definitionNamespace`,
  `key` its `metadata.key`, and `path` is `modules/<name>`. A module that lives in this
  configuration needs no `version`; omit it. A `version` that is present must equal the module's
  own, and `sha256` pins a standalone module's exact contents. See
  [Module packages](module-packages.md).
- `compatibility`: `minMozaikVersion` and `requiredFeatures` for the whole configuration. A
  module that declares `minMozaikVersion` must declare the same value.

## Rules

The selected module directories and the optional tenant-settings file must exist, and the
package's definitions and resources belong to a selected module. A configuration chooses exact inputs; it never means “whatever module is latest”.

Editing sources, validating, storing a version and activating it are distinct steps of the
`mozaik` CLI loop:

1. `mozaik validate` checks locally (structure and every definition against the schemas), then
   asks the tenant to validate: module composition, references, processes and resources.
2. `mozaik push` stores the checkout as a new inactive version; `mozaik status` shows whether the
   checkout differs from the active version.
3. `mozaik seed` creates the [organization seeds](organization-seeds.md) the tenant lacks.
4. `mozaik review` shows the activation plan; `mozaik activate` activates the reviewed version.

Rolling back means activating an earlier version. See [Validation](../how-to/validation.md).

## Connects to

- [Module packages](module-packages.md) — `modules[]` selects each module by namespace, key and path.
- [Tenant settings](tenant-settings.md) — `tenantSettings` names the settings file.
- [Organization seeds](organization-seeds.md) — applied with `mozaik seed` before activating a version.
- [Secrets](secrets.md) — values are set on the tenant (`mozaik secret set`), never stored in the package.
