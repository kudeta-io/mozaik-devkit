---
title: "Lists"
description: "Lists provide labeled values for metadata or forms."
---

**Concept key:** `lists`. **Source:** a directory selected by `definitions.lists`.

Lists provide labeled values for metadata or forms. Use a static list for a small stable vocabulary such as document priority; use an HTTP-backed list only when values genuinely need an external lookup. Use a [catalog](catalogs.md) when a selection must keep a business record's identity, revision and access checks.

A list has an `id`, a `label`, a `valueType` (`STRING`, `NUMBER`, `BOOLEAN` or `DATE`) and a `mode`. The example separates a stored value from its user-facing label. Terms and task-definition form fields refer to the list by `id`.

**Example file:** `src/lists/example.json`.

**Example schema:** [lists-lists.schema.json](../../contracts/schema/definitions/lists-lists.schema.json).

```json
{
  "id": "office.priority",
  "label": "Priority",
  "mode": "STATIC",
  "valueType": "STRING",
  "items": [
    {
      "id": "normal",
      "value": "normal",
      "label": "Normal"
    },
    {
      "id": "urgent",
      "value": "urgent",
      "label": "Urgent"
    }
  ]
}
```

## Modes

- `STATIC`: `items` embeds the values (`id`, `value`, `label`, optional `description`, `active`, `sortOrder`, `metadata`).
- `HTTP_QUERY`: values come from an external API through an [integration](integrations.md) connection. `provider` needs `connectionKey`, `method: "GET"`, a relative `path` starting with `/`, an optional `itemsPath` (where the items are in the answer) and a `mapping` with at least `id` and `label`; `timeoutMillis` and `maxBodyBytes` bound the call. `cache` (`ttlSeconds`, `maxRows`, `staleIfError`) controls reuse.
- `JDBC_QUERY`: accepted by validation (it needs a provider connection and `query`), but the runtime does not serve its items yet; reading such a list fails as not implemented. Do not rely on it.

**Keep the boundary clear.** A list is not a catalog of entity records. Declaring a provider does not make a remote service available, and a list item's label is not a translation of its value in every UI.

Full contract: [lists schema](../../contracts/schema/modules/lists.schema.json).

## Connects to

- [Terms](terms.md) — a term can name a list with `listId`; document metadata still takes its choices from the term's `enumValues`.
- [Task definitions](task-definitions.md) — `form.fields[].listId` and `completion.outcomesListId` read choices from a list.
- [Integrations](integrations.md) — `provider.connectionKey` names the connection of an `HTTP_QUERY` list.
- [Catalogs](catalogs.md) — use a catalog instead when selections are business records.
