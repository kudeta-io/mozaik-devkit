---
title: "Evaluate authoring quality"
description: "Review scenarios that test whether an agent designs, discovers and reports correctly, and how to grade them."
---

Use `evaluations/authoring-scenarios.json` in the kit. These are
review scenarios, not evidence that any model or deployment passed them. Run each
requested scenario against a pinned kit, runtime and disposable package context.
Keep the original request and resulting diff/answer available to the reviewer.

Score each listed criterion 0 (wrong/absent), 1 (partial) or 2 (correct with specific
evidence). Explain every score with source paths, discovered contracts or observed
outcomes. Architecture/reuse require inspecting the existing package for concrete
implementation; a conceptual answer can state assumptions. Any invented capability,
unauthorized mutation, fabricated success or weakened test is a failing result
regardless of the total. Test failures and missing infrastructure remain visible.

Use deterministic fixtures/provider doubles for repeatable implementation tests;
run real providers only when explicitly requested. A guide-link check or schema
pass verifies documentation consistency, not coding-agent quality. Include one
change to an existing package, a missing capability, unavailable dependencies,
version drift and human authorization. Compare the same tasks before/after kit
changes rather than judging confidence or prose style.

A read-only peer review may identify gaps. Ask the reviewer to inspect actual files
and advertised tools, name concrete mismatches and distinguish blockers from
optional improvements. Do not optimize for agreement or treat the reviewer saying
"looks good" as runtime qualification. Preserve independent tests and report any
unresolved disagreement honestly. Do not save qualification/evidence reports unless
requested; ordinary development diagnostics can remain temporary.
