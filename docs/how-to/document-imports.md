---
title: "Seeding and importing documents"
description: "Create documents with their type, metadata, text, relations, access and source history: seed a demo tenant with mozaik seed, or migrate from another system with mozaik documents import."
---

Documents reach a tenant in two ways. Uploads go through ingestion, which reads, classifies and
extracts each document. A **document import** creates documents whose facts you already know:
their type, metadata, text, dossiers, access and the history they had in the system they come
from. You say, per document, which ingestion stages still run.

The same import serves two uses:

- **Seed documents** for a demo or test tenant: a document set named in `mozaik.json`, loaded by
  `mozaik seed` with the rest of the seed data.
- **Migrate** documents from another system: `mozaik documents import FOLDER`, or the tenant's
  `/document-imports` API directly.

Documents are not part of the package: `push` does not send them, and changing them makes no new
version. A package's templates, logos and guidelines are package files (`resource` and `assets` in
[document templates](../concepts/document-templates.md) and
[document generations](../concepts/document-generations.md)), not documents.

Imports need a tenant owner or administrator.

## A document folder

```
data/library/
  documents.jsonl      one document per line
  dossiers.json        optional: the dossiers the documents are filed in
  files/...            the files documents.jsonl names
```

Each line of `documents.jsonl` is one document. Empty lines and lines starting with `#` are
skipped.

```json
{"file": "files/price-list.pdf", "documentTypeKey": "price_list", "metadata": {"valid_from": "2026-01-01"}, "dossierKeys": ["reference-library"]}
{"externalId": "dms-4711", "documentTypeKey": "contract", "versions": [{"file": "files/4711-v1.pdf", "original": {"createdAt": "2019-03-02T10:00:00Z", "label": "1.0"}}, {"file": "files/4711-v2.pdf", "text": {"language": "de", "pages": ["Vertrag ..."]}}], "original": {"createdAt": "2019-03-02T10:00:00Z", "createdBy": {"id": "u-17", "name": "A. Muster"}}, "history": [{"at": "2019-03-05T08:00:00Z", "actor": {"id": "u-3", "name": "B. Beispiel"}, "action": "approved"}], "stages": {"mode": "none"}}
```

| Field | Meaning |
| --- | --- |
| `file` | The document's file, relative to the folder, for a document of one version. |
| `versions` | Instead of `file`: every version, oldest first, each with its `file` and optionally `mimeType`, `name`, `original` (`createdAt`, `author` (`{"id", "name"}`), `label`, `comment`) and `text` (`language`, `pages`). Given text means no OCR runs for that version. |
| `externalId` | The document's id in its source. Without it, the path of its (first) file. With the source system it finds the document again: a later import updates it, and a new version is added to it. |
| `name` | Defaults to the last version's file name. |
| `documentTypeKey`, `metadata`, `taxonomyKeys` | The type and its field values, as the package declares them. Imported values are fixed: automation never overwrites them, and an imported type is never reclassified. |
| `dossierKeys` | Dossiers to file the document in, by key: one `dossiers.json` declares or one the tenant has. Short for `relations.dossierKeys`; `relations` also takes `dossierIds` and `caseIds`. |
| `entities` | `[{"entityId", "role"}]`: entities the document is linked to. |
| `access` | `[{"groupKey", "permission"}]`, permission `READ`, `WRITE`, `DELETE` or `SHARE`: replaces the document's grants. `WRITE` does not include `READ`: list the group once for each. |
| `original` | `createdAt`, `createdBy`, `modifiedAt`, `modifiedBy` (each an actor, below) and `url`. |
| `history` | Events from the source: `at`, `actor` (an actor, below), `action`, `detail`. Kept beside the tenant's own audit, which records the import. |
| `stages` | Which ingestion stages run (below). Defaults to the set's `stages`. |

An **actor** (a version's `author`, `createdBy`, `modifiedBy`, a history event's `actor`) is the
user or system of the source as an object, `{"id": "u-17", "name": "A. Muster"}`, never a plain
text: `"author": "A. Muster"` is refused. Dates (`createdAt`, `modifiedAt`, `at`) are ISO 8601
texts with an offset, such as `"2019-03-02T10:00:00Z"`.

The CLI computes each version's checksum, size and media type (from the extension, or
`mimeType`). Every other field goes to the tenant as written; the tenant checks it. A field of the
wrong shape makes the tenant refuse the whole call with HTTP 400 `INVALID_REQUEST_BODY`, naming
the field by its place in the request (`items[3].versions[0].original.author`); `mozaik seed` and
`mozaik documents import` add the document's id and line.

`dossiers.json` lists dossiers the import creates when the tenant has none with that key; one it
already has is left as it is:

```json
[{"key": "reference-library", "title": "Reference library", "dossierTypeKey": "library", "access": [{"groupKey": "staff", "permission": "READ"}]}]
```

A dossier key takes letters, digits, `.`, `_` and `-` (at most 128) and is unique in the tenant.
[Knowledge bases](../concepts/knowledge-bases.md) name dossier sources by it.

## Ingestion stages

Stages: `split`, `thumbnail`, `language`, `text`, `classification`, `metadata`, `entities`,
`activation`, `tables`, `entityGraph`, `rag`, `dispatch`. Each one is `run`, `skip` or `provided`
(the document carries its result). `mode` sets them all:

- `fill-gaps` (the default): a stage whose result the document carries is `provided`, the others
  run. A document with a type, complete metadata and text runs no OCR, classification or
  extraction, so no AI call.
- `none`: nothing runs but the thumbnail and search indexing; the document is active at once.
- `full`: every stage runs, as for an upload; the facts the document carries still win.

Override single stages next to the mode: `{"mode": "none", "rag": "run"}`. The tenant refuses a
plan that cannot work, such as `classification: provided` without a type.

The plan covers the ingestion of the document. A case that later runs one of these steps on the
document, such as reading its entities, runs it whatever the plan says.

## Seed documents

```json
"configurations": {
  "office": {
    "package": "configurations/office",
    "seed": {
      "documents": {
        "library": { "from": "data/library", "mode": "replace", "stages": "fill-gaps" }
      }
    }
  }
}
```

- The key names the set; each document's `externalId` is prefixed with it (`library/...`), so
  two sets never share a document. The source system is `seed`.
- `from` is the folder, relative to the project folder (it may lie outside it, never absolute).
- `mode` is `replace` (the default): the set is imported again when its content changed, and the
  tenant updates the documents that changed and leaves the others. `once` imports a set only when
  it was never imported.
- `stages` is the stage mode of documents that give none (`fill-gaps` by default).

`mozaik seed` imports the sets after the organization and the datasets. Nothing is stored on the
machine that seeds: each import is named after the set and its content, and the tenant lists the
set's imports. When the import of this content is committed, the set is unchanged and nothing is
sent. Content the tenant already holds is never sent again, so an interrupted run resumes.

`mozaik seed --dry-run` prints one line per set: `+` import, `~` import again (changed), `>`
finish an interrupted import, `unchanged`, or `skipped` (mode `once`). `--json` adds `documents`,
each with its `action`, `importKey` and, once applied, the `import`. `mozaik validate --local`
checks every set offline: the folder and its files, the fields and their shapes (an actor is an
object, a list is a list), unique ids, and that the package
declares each document type, dossier type and taxonomy node it names.

## Migrate documents

```sh
mozaik documents import exports/dms --system dms --plan    # what it would import
mozaik documents import exports/dms --system dms           # asks, then imports
```

The folder has the same layout. `--system` names the source (lower-case letters, digits, `.`, `_`,
`-`): an `externalId` is unique within it and is used as written, so the ids of the source
system find its documents again on every run. `--stages` sets the stage mode of documents that
give none; `--key` names the import (the folder's name by default). Run it again after a failure
or with a newer export: unchanged documents stay as they are, and content already sent is not
sent twice.

For a migration too large for one folder, or run from another system, call the API directly:

1. `POST /document-imports` `{"importKey", "sourceSystem", "label"}`: the same key returns the same
   import.
2. `POST /document-imports/{id}/items` `{"items": [...], "dossiers": [...]}`, at most 500 items a
   call. Each version gives `sha256`, `sizeBytes`, `mimeType` and `name` instead of `file`. The
   answer says, per version, whether its content is still needed and its `uploadUrl`.
3. `PUT` each needed version's bytes to its `uploadUrl` (`application/octet-stream`).
4. `POST /document-imports/{id}/commit`, then poll `GET /document-imports/{id}` until `COMMITTED`
   or `FAILED`; `GET /document-imports/{id}/items?status=FAILED` lists the documents that failed
   and why. `POST /document-imports/{id}/validate` checks the declared items without committing.

`GET /document-imports?keyPrefix=` lists imports by key, newest first.

## What an imported document shows

The document's technical dates (created, audit events) are the import's. Its source dates,
authors, versions and events are kept as its origin. In the web app, the document's versions panel
shows where it came from, its original dates and authors, each version as the source knew it and
the source's events; the files list shows and sorts the original creation date as "Created". Search
offers `source_system` and `original_created_at` as filters, groups and columns. Anyone who can
read the document can read its origin with `GET /files/{fileId}/origin` (`null` when the document
was not imported). Each import records one `FILE_IMPORTED` audit event per document.
