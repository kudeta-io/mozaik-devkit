---
title: "Engineering patterns: guarantees and authored responsibilities"
description: "What the platform guarantees (idempotency, concurrency, retries, permissions) and what remains the author's responsibility."
---

| Concern | Platform boundary | Author's responsibility |
| --- | --- | --- |
| Idempotency | Particular APIs define request IDs and revision preconditions | Inspect each contract, preserve the same ID for an exact retry, and never assume an external provider is idempotent |
| Concurrency | Revision checks reject stale writes; graph joins use declared semantics | Define merge rules and business conflicts; schedules may overlap unless their contract says otherwise |
| Retries/partial failure | Runtimes expose supported retry and failure behavior | Classify uncertain external effects; inspect before replay; do not turn a timeout into a second purchase/write |
| Human intervention | Tasks/questions/approvals have distinct ownership and resume contracts | Choose the right lifecycle and authorized assignee; an AI review is not human approval |
| Structured output | Authored schemas validate shape | Make missing/conflicting evidence representable; shape alone does not establish truth |
| Provenance | Files, records and runs expose specific IDs/revisions/evidence | Cite actual sources; retain their identity; never fabricate a citation or current-version claim |
| Permission | Runtime enforces tenant/actor/tool boundaries | Grant a minimal tool set; test denial separately; prompts never grant authorization |
| Unavailable dependencies | Calls may fail and readiness checks cover only stated dependencies | Report unavailable/not-run checks, preserve partial facts and specify recovery |
| Monitoring/cost | Recorded usage and execution events expose measured work | Set supported budgets and stop conditions; monitor the business outcome, not dispatch alone |
| Evolution | Versioned composition and certain historical snapshots preserve definitions | Read module compatibility/removal rules and verify old work; rollback is not reversal of external effects |

Read the exact operation contract before relying on any guarantee in this table.
Use [Scheduling](../concepts/schedules.md), [Agent prompts](agent-prompts.md),
[Human questions](human-questions.md), [Approvals](approvals.md) and
[Modules](../concepts/module-packages.md) for the detailed boundaries and examples.
