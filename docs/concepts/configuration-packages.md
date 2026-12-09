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
  `key` its `metadata.key`, and `path` is `modules/<name>`, or `source` takes the module from
  outside the package (see [Module sources](#module-sources)). A module that lives in this
  configuration needs no `version`; omit it. A `version` that is present must equal the module's
  own, and `sha256` pins a standalone module's exact contents. See
  [Module packages](module-packages.md).
- `compatibility`: `minMozaikVersion` and `requiredFeatures` for the whole configuration. A
  module that declares `minMozaikVersion` must declare the same value.

## Module sources

Several configurations (for example one per tenant) can share most of their modules. Keep a
shared module once, outside the configurations, and select it with `source` instead of `path`:

```json
"modules": [
  { "namespace": "office", "key": "office-base", "path": "modules/office" },
  { "namespace": "mailroom", "key": "digital-mailroom",
    "source": { "path": "../../modules/digital-mailroom" } },
  { "namespace": "crm", "key": "crm",
    "source": { "git": "https://github.com/acme/mozaik-modules", "ref": "v1.2.0", "dir": "modules/crm" } }
]
```

- `source.path`: the module folder, relative to the package folder; it may lie outside the
  package (a sibling folder of the project, a checkout of a shared repository).
- `source.git`, `ref` and `dir`: a repository URL, a tag, branch or commit, and the module folder
  inside the repository (its root when `dir` is absent). The CLI fetches it with your own `git`,
  so your SSH keys and credential helpers apply; it stores no token. Fetched repositories are
  cached in your user cache folder.

Sources are resolved by the `mozaik` CLI before `validate` (also `--local`), `status`, `push`,
`review`, `activate` and `seed`: it copies each module to `modules/<key>` of a temporary copy of
the package and sends the selection as `path: modules/<key>` without `source`. The tenant always
receives an ordinary package, the same as if you had copied the modules in by hand. Your package
folder is left as it is. An issue in a module from a source names the file in the package and,
in brackets, where it came from.

To see that package, run `mozaik sources assemble --out DIR` (or `--out DIR PACKAGE_DIR` for a
package outside the project): it writes exactly the files `validate` and `push` send to a new or
empty folder, with the same source checks and lock, so another validator (the platform's package
validator in a CI gate, for example) checks what the tenant receives.

**Lock.** The first time a git source is used, the CLI records the commit its ref resolved to and
a sha256 of the module's files in `mozaik.sources.lock.json`, next to `package-manifest.json`.
Commit the lock with the package: every later command uses the recorded commit, so a moved tag or
branch changes nothing until you run `mozaik sources update` (all git sources) or
`mozaik sources update --key crm` (one). A source whose `git`, `ref` or `dir` changed in the
manifest without an update, or whose content no longer matches the recorded sha256, is refused.
Local paths are read as they are and are not locked; the lock is never sent to the tenant.

The CLI refuses, naming the selection:

- a symbolic link in the module (or a module folder that is one), or a git submodule;
- an absolute `source.path`, or a `dir` that is absolute or uses `..`;
- a module without `manifest.json`, or whose `metadata.key` or `definitionNamespace` differs
  from the selection's `key` or `namespace`;
- two selections that produce the same `modules/<key>`;
- a selection with both `source` and a `path` other than `modules/<key>`;
- a `modules/<key>` folder already in the package, which the source would overwrite.

Hidden files and folders, `build`, `node_modules` and `__pycache__` in a module are not copied,
as they are never sent. Studio does not resolve sources yet: open the assembled package, or a
configuration whose modules live inside it.

## Rules

The selected module directories and the optional tenant-settings file must exist, and the
package's definitions and resources belong to a selected module. A configuration chooses exact inputs; it never means “whatever module is latest”.

Editing sources, validating, storing a version and activating it are distinct steps of the
`mozaik` CLI loop:

1. `mozaik validate` checks locally (structure and every definition against the schemas), then
   asks the tenant to validate: module composition, references, processes and resources.
2. `mozaik push` stores the checkout as a new inactive version; `mozaik status` shows whether the
   checkout differs from the active version.
3. `mozaik seed` creates the [organization seeds](organization-seeds.md) the tenant lacks, then
   loads the dataset rows the project's `mozaik.json` seeds. Those rows are not part of the
   package: changing them makes no new version.
4. `mozaik review` shows the activation plan; `mozaik activate` activates the reviewed version.

Rolling back means activating an earlier version. See [Validation](../how-to/validation.md).

## Connects to

- [Module packages](module-packages.md) — `modules[]` selects each module by namespace, key and path.
- [Tenant settings](tenant-settings.md) — `tenantSettings` names the settings file.
- [Organization seeds](organization-seeds.md) — applied with `mozaik seed` before activating a version.
- [Secrets](secrets.md) — values are set on the tenant (`mozaik secret set`), never stored in the package.
