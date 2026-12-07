---
title: "Getting started"
description: "From an empty folder to a first configuration active on your tenant: supplier invoices with their metadata and a view."
---

This guide takes you from an empty folder to a first configuration active on your tenant. It
adds one business capability: supplier invoices, with their invoice number, amount and due
date, and a view that lists them. Every file below passes both the local check and the tenant's
validation. Read [Mozaik fundamentals](../fundamentals.md) first if you have not.

## What you need

- The `mozaik` CLI on your `PATH` (see the repository README for the download).
- [Claude Code](https://claude.com/claude-code), or any editor; the steps are the same.
- A tenant and an account with the tenant administrator role on it. The tenant API URL looks like
  `https://api.example.com/api/v1`.

## 1. Create the project

```sh
mozaik init my-company
cd my-company
mozaik tenant login --api-url https://api.example.com/api/v1
mozaik kit install
```

`init` creates `configurations/default/`, a configuration with one module, `base`, whose only
definition is the intake profile that sends uploads through the Mozaik Default Pipeline.
`tenant login` signs you in through your browser and picks the tenant (it asks when you have
several). `kit install` installs the `mozaik` skill and this documentation for Claude Code,
writes its instructions into `CLAUDE.md`, and adds the tenant's authoring MCP server to
`.mcp.json`. In Claude Code, run `/mcp` once to sign in to it.

`mozaik validate` should already pass, and `mozaik status` tells you how the project compares
with the configuration active on the tenant.

## 2. Describe the business

With Claude Code you can ask for the whole capability in one sentence, for example *"Add supplier
invoices with invoice number, amount and due date, and a view listing them"*, and review what it
writes. These are the files it should arrive at, all in `configurations/default/modules/base/`.

Declare where each concept's definitions live, in `manifest.json`:

```json
"definitions": {
  "intakeProfiles": "src/intake-profiles",
  "taxonomy": "src/taxonomy",
  "terms": "src/terms",
  "documentTypes": "src/document-types",
  "views": "src/views"
}
```

A classification for the document type to belong to, `src/taxonomy/finance.json`:

```json
{ "key": "base.finance", "label": "Finance" }
```

The metadata, one [term](concepts/terms.md) per file in `src/terms/`:

```json
{ "key": "base.invoice-number", "label": "Invoice number", "valueType": "TEXT", "filterable": true }
```

```json
{ "key": "base.amount", "label": "Amount", "valueType": "NUMBER", "sortable": true }
```

```json
{ "key": "base.due-date", "label": "Due date", "valueType": "DATE", "sortable": true, "filterable": true }
```

The [document type](concepts/document-types.md) that uses them,
`src/document-types/supplier-invoice.json`:

```json
{
  "key": "base.supplier-invoice",
  "label": "Supplier invoice",
  "taxonomyNodeKey": "base.finance",
  "fields": [
    { "termKey": "base.invoice-number", "required": true },
    { "termKey": "base.amount" },
    { "termKey": "base.due-date" }
  ]
}
```

A [view](concepts/views.md) that lists supplier invoices, newest first,
`src/views/supplier-invoices.json`:

```json
{
  "key": "base.supplier-invoices",
  "label": "Supplier invoices",
  "objectScopes": ["FILE"],
  "visibility": "TENANT",
  "filters": [{ "field": "doc_type", "op": "in", "value": ["base.supplier-invoice"] }],
  "sort": [{ "field": "updated_at", "dir": "desc" }]
}
```

Every key starts with `base.` because the module's `definitionNamespace` is `base`; the tenant
refuses a key without it. References use the full key.

## 3. Validate, push and activate

```sh
mozaik validate     # local check, then the tenant's validation
mozaik push         # store it as a new, inactive version
mozaik review       # what activating it would change, and what blocks it
mozaik activate     # make it live, after you confirm the version label
```

Fix what `validate` reports and run it again; only the tenant's verdict counts. `push` never
activates, and the agent should leave `activate` to you. After activation, upload an invoice in
the tenant: choose the type *Supplier invoice*, fill in its fields, and find it in the
*Supplier invoices* view.

## 4. Where to go next

The default pipeline calls no AI model, so people choose the document type and fill in the
metadata. To classify documents and extract their fields automatically, configure your AI
provider ([AI configuration](concepts/ai-configuration.md)), set its key with `mozaik secret set`
([Secrets](concepts/secrets.md)), and select the Fast or Deep pipeline in the
[intake profile](concepts/intake-profiles.md).
From there:

- [Features](features.md): what you can build, and which concepts each feature combines.
- [Authoring configuration](index.md): the concepts by business area, and how they work together.
- [Example packages](../examples/README.md): complete, working configurations to copy from.
- [Choose the smallest correct design](how-to/architecture-decisions.md) before a larger change.
