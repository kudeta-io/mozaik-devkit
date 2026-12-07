---
title: "Authoring workflow and completion criteria"
description: "The stages of a change, from understanding the request to activation, and what to report at handoff."
---

For the current tools and commands, read [Environment capabilities](authoring-environments.md).
For abstraction choices, read [Architecture decisions](architecture-decisions.md).

| Stage | Required result before moving on |
| --- | --- |
| Understand intent | Business outcome, inputs, human decisions and unresolved assumptions identified |
| Inspect package | Selected manifests and relevant existing definitions located; reuse candidates identified |
| Choose design | Smallest suitable concepts and module boundary explained; no unsupported capability assumed |
| Discover contracts | Exact schema/action/tool identities found; deployed support distinguished from local-kit support |
| Implement | Coherent tenant-owned changes; stable IDs, dependencies, resources and unrelated edits preserved |
| Validate | Structural/semantic results recorded separately; fix precise findings and rerun affected checks |
| Test behavior | Authorized scenario checks outcome, denied actions, failure handling and existing behavior; otherwise report not run |
| Review and activate | Saved revision, live compatibility/readiness and user authorization checked; activation is separate |

Planning discusses design and may write plan notes; implementation changes business
configuration. Do not demand all implementation evidence before answering a clearly
conceptual question. Conversely, do not present conceptual pseudocode as deployable
configuration. Mark incomplete fragments and name their missing definitions.

## Evidence at handoff

Report: design choice and reuse, changed files/definitions, contracts used, each
validation layer and its result, behavioral checks run, and remaining blockers.
Use PASSED, FAILED, NOT_RUN, UNAVAILABLE or STALE per layer. Missing credentials,
providers or tools mean unavailable checks, not a successful result. A stale review
cannot justify activation. Never infer business success from a queue acknowledgement,
a model answer, a PDF render or a green structural validator.

See [Validation](validation.md) and [Authoring evaluation scenarios](authoring-evaluations.md).
