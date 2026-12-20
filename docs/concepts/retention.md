---
title: "Retention"
description: "Retention keeps documents from being deleted until the period a rule sets has ended."
---

**Concept key:** `retention`. **Source:** a directory selected by `definitions.retention`.

Retention keeps documents from being deleted until the period a rule sets has ended. A rule names document types, what starts the period, how long it lasts and what happens at its end. Without this concept a tenant has no retention, and documents are deleted as their access rules allow.

**Example file:** `src/retention/rules/contracts.json`.

**Example schema:** [retention-rules.schema.json](../../contracts/schema/definitions/retention-rules.schema.json).

```json
{
  "key": "office.contracts",
  "label": "Contracts",
  "documentTypes": [
    "legal_contract"
  ],
  "trigger": {
    "type": "METADATA_DATE",
    "field": "expiry_date"
  },
  "period": "P10Y",
  "endAction": "REVIEW"
}
```

**Example file:** `src/retention/events/client-left.json`.

**Example schema:** [retention-events.schema.json](../../contracts/schema/definitions/retention-events.schema.json).

```json
{
  "key": "office.client-left",
  "label": "Client left"
}
```

**Example file:** `src/retention/settings.json`.

**Example schema:** [retention-settings.schema.json](../../contracts/schema/definitions/retention-settings.schema.json).

```json
{
  "financialYearEnd": "12-31"
}
```

## What starts the period

| `trigger.type` | The period starts | Also set |
|---|---|---|
| `METADATA_DATE` | on the date in a field of the document | `field`: a [term](terms.md) of `valueType` `DATE` that every listed document type has |
| `DOSSIER_CLOSED` | when the last open dossier holding the document is closed | nothing |
| `EVENT` | on the date of an event a retention manager records on the document, or on a dossier for every document in it | `event`: a key of `events` |

`"start": "FINANCIAL_YEAR_END"` moves the start to the end of the financial year the date falls in, as accounting records need. `period` is an ISO 8601 period (`P10Y`, `P18M`). `"endAction": "REVIEW"` lists the document as due for review when the period ends; `"endAction": "KEEP"` keeps it for good and takes no period.

When several rules cover a document, it stays until all of them have ended.

## What is protected

| State | Delete | Change the content, the type or the trigger date |
|---|---|---|
| Waiting for the start | refused | allowed |
| Period running | refused | refused; a retention manager may correct the type and the date |
| Due for review | refused | refused; a retention manager may correct the type and the date |
| On legal hold, with or without a rule | refused | refused; a retention manager may correct the type and the date |

This applies to everyone, tenant administrators included, and to every way of deleting: the workspace, bulk actions, a folder, the API and a synchronized source. A refused attempt is in the audit log. Other metadata stays editable.

## Who manages retention

Nobody does by default, tenant administrators included. Grant the rights on the `retention` resource in an [authorization](authorization.md) policy; a package with rules must grant each of them to somebody (`retention.manager.missing`).

| Action | Lets the subjects |
|---|---|
| `update` | record, correct and withdraw events; correct the type and the trigger date once the period runs |
| `pause` | place and release a legal hold |
| `approve` | destroy documents due for review, or keep them longer; see the register of destroyed documents |

```json
{
  "grants": [
    {
      "id": "records-managers-manage-retention",
      "effect": "ALLOW",
      "subjects": [{ "type": "group", "key": "office.records" }],
      "resources": [{ "type": "retention", "scope": "tenant" }],
      "actions": ["update", "pause", "approve"]
    }
  ]
}
```

A right does not open a document: a manager also needs to be able to read it.

## When the period has ended

Nothing is destroyed automatically. A member with the `approve` right opens the retention review (the `retention` destination of a [space](spaces.md)), which lists the documents due for review that they can read, and decides with a reason:

- **Keep longer**, until a date. The document is protected until then and is due for review again afterwards.
- **Destroy**, for selected documents or for all that match. One approval is enough and it cannot be undone. It runs in the background with visible progress.

Just before each document is erased, the rule, the hold and the approver's access are checked again; a document that no longer qualifies is left alone and reported. One that could not be erased completely shows as incomplete and is tried again.

Erased are every version, the previews, the extracted text, the metadata, the search entries, the AI requests and answers about the document, and the encryption keys of its versions. What remains is a proof in the register, exportable as CSV: the document type, the rules, the dates, who approved it and why, and the SHA-256 fingerprint of each version, never the title. The dossier shows that a document was destroyed. A synchronized source or a repeated import does not bring it back.

Destruction does not reach copies outside Mozaik (the original in a synchronized source, e-mails, downloads), an e-mail message stored with the document as its attachment, generated documents, assistant conversations and workflow history that quote it, names in older audit entries, and backups. An encryption key shared by the versions of a day or a month is kept; the proof says so.

## Finding documents

[Views](views.md) filter, group and show `retention_state` (`WAITING`, `RUNNING`, `DUE`, `KEPT`), `retention_end_date` and `legal_hold` (`true` while a hold is in place).

**Keep the boundary clear.** Changing the rules applies to existing documents as soon as the configuration is active. A shorter period or a removed rule releases documents.

Full contract: [retention schema](../../contracts/schema/modules/retention.schema.json).

## Connects to

- [Document types](document-types.md) — `documentTypes` names the types a rule covers.
- [Terms](terms.md) — `trigger.field` names a date term.
- [Authorization](authorization.md) — the `retention` resource decides who manages retention.
- [Spaces](spaces.md) — the `retention` destination opens the review.
- [Dossier types](dossier-types.md) — closing a dossier, or an event recorded on it, starts a period.
