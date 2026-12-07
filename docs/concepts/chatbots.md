---
title: "Chatbots"
description: "The chatbot contract configures a named retrieval-oriented question-answering experience with its own instructions and source references."
---

**Concept key:** `chatbots`. **Source:** a directory selected by `definitions.chatbots`.

The chatbot contract configures a named retrieval-oriented question-answering experience with its own instructions and source references. Use it for a bounded FAQ or handbook assistant that answers from a fixed set of documents. Use an [agent](agents.md) instead when the assistant needs tools, case context, graph execution or a curated [knowledge base](knowledge-bases.md).

The example keeps the definition small. Bind the documents it answers from through `options.documentSource` before use; saved views are the portable choice, because dossier and view IDs differ per tenant.

**Example file:** `src/chatbots/example.json`.

**Example schema:** [chatbots-chatbots.schema.json](../../contracts/schema/definitions/chatbots-chatbots.schema.json).

```json
{
  "key": "office.handbook-chat",
  "name": "Handbook questions",
  "systemPrompt": "Answer from authorized handbook evidence, cite it and state unknowns.",
  "options": {
    "documentSource": {
      "type": "VIEWS",
      "viewKeys": ["office.handbook"]
    }
  },
  "enabled": true
}
```

## Fields

- `systemPrompt`: the answering instructions.
- `answerModel`: a model override; otherwise the tenant's AI configuration applies.
- `options.documentSource`: where answers come from. `type` is `DOCUMENTS`, `FILES` or `DIRECT` (explicit files); `VIEW` with `viewKey`; `VIEWS` with `viewKeys` (1 to 100 views, at most 2000 documents in total); or `DOSSIER` with a `dossierId`.
- `fileRefs`: explicit file references.
- `preparationProfileKey`, `embeddingProfileKey`: retrieval preparation and embedding profiles.

**Keep the boundary clear.** A chatbot definition is not an agent graph or permission to browse every document: a view or dossier source resolves only to active documents the resolving user may read, through the view's and dossier's own access checks. Source identifiers must exist in the intended installation; do not fabricate live file or dossier IDs.

Full contract: [chatbots schema](../../contracts/schema/modules/chatbots.schema.json).

## Connects to

- [Views](views.md) — `options.documentSource.viewKey` / `viewKeys` select the saved views whose documents the chatbot answers from.
- [AI configuration](ai-configuration.md) — the provider and default model, unless `answerModel` overrides it.
- [Agents](agents.md) — the more general assistant, with tools and knowledge bases.
