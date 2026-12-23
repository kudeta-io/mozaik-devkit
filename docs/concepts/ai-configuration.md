---
title: "AI configuration"
description: "AI configuration supplies tenant-wide provider connections, model defaults, model routing, task policies and LangGraph settings."
---

**Concept key:** `aiConfig`. **Source:** a singleton file selected by `definitions.aiConfig`.

AI configuration supplies tenant-wide provider connections, model defaults, model routing, task policies and LangGraph settings. Use it to keep operational AI choices (which provider, which model, which AI steps run and how cautiously) separate from the business purpose of individual agents.

There is no platform AI key. Every model call runs on the tenant's own provider key: declare a secret in the package, reference it from `credentialRef`, and set its value on the tenant with `mozaik secret set <key>` (with `--version <id>` for a pushed version that adds it, before activating; see [Secrets](secrets.md) for the declaration's required `name` and `type`). A tenant without a key, or with a declared secret that has no value yet, has no AI: intake AI steps are skipped and the intake finishes without them (agents and document generations fail instead), and the default intake pipeline still splits, extracts text, activates and indexes documents for full-text search.

This is a singleton JSON document, not a directory of agent definitions. The illustrative model ID below must be replaced by one available through the configured provider. Agents in conversations and tasks inherit `defaultAgentModel` unless they declare a deliberate `model` override; an agent run as a graph node (a document generation's preparation, a graph pipeline) does not: give it `model`.

**Example file:** `src/ai-config.json`.

**Example schema:** [ai-config.schema.json](../../contracts/schema/modules/ai-config.schema.json).

```json
{
  "defaultAgentModel": "configured-model",
  "providerConnections": {
    "OPENAI": {
      "providerType": "OPENAI",
      "credentialRef": "office.ai-provider"
    }
  }
}
```

## Fields

- `providerConnections`: one connection per provider type, each with `providerType`, an optional `endpoint` and a `credentialRef` naming a declared secret. The schema accepts `OPENAI`, `AZURE_OPENAI`, `ANTHROPIC`, `VERTEX`, `BEDROCK`, `LOCAL` and `OPENAI_COMPATIBLE`; the platform calls **`OPENAI`** (an OpenAI key), **`ANTHROPIC`** (an Anthropic key, Claude models) and **`OPENAI_COMPATIBLE`** (the tenant's own model server, below). Validation refuses any other type (`aiConfig.provider.unsupported`), as it does an agent `provider` other than these three (`agents.provider.unsupported`) and an embedding profile whose provider type is not `OPENAI`, `OPENAI_COMPATIBLE` or `LOCAL` (`aiConfig.embeddingProvider.unsupported`). For `OPENAI` and `ANTHROPIC` leave `endpoint` out: calls go to the provider's own API.
- `OPENAI_COMPATIBLE` is a model server that speaks the OpenAI Chat Completions API: Ollama, vLLM, LM Studio, llama.cpp, LiteLLM. Its `endpoint` is required (the server's `/v1` URL, for example `https://models.example.com/v1`), in `provider.endpoint` when it is the main provider (`aiConfig.endpoint.missing`: the one in `providerConnections` does not count for it), and must be on the platform's outbound trust list; `credentialRef` is optional, for a server that wants a bearer key. The server decides which models exist, so there is no default model: set `defaultAgentModel` (it then serves every task and agent) or a `primaryModel` for every task, or the configuration is refused. Task timeouts default to ten times the provider ones, for local hardware. Search embeddings run on it too, with an embedding profile of `providerType` `OPENAI_COMPATIBLE` and the server's embedding model (for example `nomic-embed-text` with its dimension). Structured answers rely on the server's `json_schema` support; a small model answers worse than a provider's. Leading `<think>` reasoning is dropped from answers.
- On `ANTHROPIC`, document AI steps, receipt extraction and agents run on Claude. Search embeddings (retrieval for document questions and knowledge bases) need a provider of their own, because Anthropic offers no embedding model: set `provider.options.embeddingProviderType` to `OPENAI` with an `OPENAI` connection beside it (or its own key in `embeddingCredentialRef`), to `OPENAI_COMPATIBLE` with a model server, or to `LOCAL`. Without one, embeddings run on the pool's embedding provider and then on Anthropic, so they work only where the platform computes them itself: validation warns (`aiConfig.embeddingProvider.fallback`), and refuses an `OPENAI` embedding profile with neither an `OPENAI` connection nor its own key (`aiConfig.embeddingProvider.connection.missing`). An agent picks its provider with `provider` and needs a model of that provider (`claude-sonnet-5-5`, for example). When the package has an AI configuration, validation refuses an agent whose `provider` is neither the main `provider.providerType` (`OPENAI` when left out) nor a key of `providerConnections` (`agents.provider.connection.missing`), and such an agent without its own `model` (`agents.model.missing`).
- `defaultAgentModel`: the model agents use when they do not set `model`. Agents have no built-in default: set this, a `model` on the agent, or `modelRouting.AGENT_PLAN`.
- `modelRouting`: per platform AI task, the model and call limits: `primaryModel`, `fallbackModels`, `timeoutMs`, `maxTokens`, `temperature`. A task left out uses the platform default (`gpt-5-nano` for the document tasks with `OPENAI`, `claude-haiku-5-5` with `ANTHROPIC`, `defaultAgentModel` with `OPENAI_COMPATIBLE`), so a configuration with only a provider connection already classifies and extracts.
- `taskPolicies`: per platform AI task, whether it runs and how its results are applied: `enabled`, `humanReviewRequired`, `autoApplyConfidenceThreshold` (0 to 1), `piiAllowed`, and `required` (activation is blocked while the tenant cannot run the task; other tasks only warn and their pipeline steps are skipped).
- `langGraph`: the agent-graph runtime switch. Omit it to keep the platform default (enabled).

The keys of `modelRouting` and `taskPolicies` are the platform's AI task types: `UNDERSTAND_DOCUMENT`, `CLASSIFY`, `CLASSIFY_TAXONOMY`, `EXTRACT_METADATA`, `EXTRACT_ENTITY_CANDIDATES`, `EXTRACT_ENTITY_GRAPH`, `EXTRACT_TABLES`, `DRAFT_DOCUMENT`, `AGENT_PLAN`, `DOCUMENT_QA_PLAN` and `DOCUMENT_QA`. An unknown key is ignored, so check spelling. A task you list in `taskPolicies` replaces its defaults: state `enabled`, `humanReviewRequired` and `piiAllowed` explicitly, because an omitted boolean is read as `false`.

**Example schema:** [ai-config.schema.json](../../contracts/schema/modules/ai-config.schema.json).

```json
{
  "defaultAgentModel": "configured-model",
  "providerConnections": {
    "OPENAI": {
      "providerType": "OPENAI",
      "credentialRef": "office.ai-provider"
    }
  },
  "modelRouting": {
    "CLASSIFY": {
      "primaryModel": "configured-small-model",
      "fallbackModels": ["configured-model"],
      "timeoutMs": 30000,
      "temperature": 0
    }
  },
  "taskPolicies": {
    "EXTRACT_METADATA": {
      "enabled": true,
      "humanReviewRequired": true,
      "autoApplyConfidenceThreshold": 0.85,
      "piiAllowed": false,
      "required": false
    }
  },
  "langGraph": {
    "enabled": true
  }
}
```

If you include `langGraph`, set `"enabled": true` explicitly: an object without it switches the graph runtime off for the tenant, and agent graphs then fail with `GRAPH_RUNTIME_REQUIRED`. Its endpoint is platform-managed; do not set it in a package.

**Keep the boundary clear.** A standalone module cannot own tenant-wide `aiConfig`; the configuration does. Never put API keys in provider objects, assume a schema-valid model exists, or treat a configured provider as proof of connectivity and budget readiness. `mozaik validate` checks references; only a real run on the tenant shows that the key and model work.

Full contract: [aiConfig schema](../../contracts/schema/modules/ai-config.schema.json).

## Connects to

- [Secrets](secrets.md) — `providerConnections.*.credentialRef` names a declared secret whose value is set with `mozaik secret set`.
- [Agents](agents.md) — agents inherit `defaultAgentModel` unless they set `model`, except as graph nodes, which need `model`.
- [Intake profiles](intake-profiles.md) — the Fast and Deep pipelines' AI steps follow `taskPolicies` and `modelRouting`; the default pipeline needs no AI.
- [Agent graphs](agent-graphs.md) — graphs run only while `langGraph` is enabled.
