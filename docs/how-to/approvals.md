---
title: "Configurable action approvals"
description: "An approval belongs to a business action, not to an agent or to the case as a whole."
---

An approval belongs to a business action, not to an agent or to the case as a whole.
Document approval, dispatch and client acceptance are separate decisions. The case
plan orders those decisions; the action declares its prerequisites; the platform
authorizes, rechecks and records the decision.

## Document action requirements

Add `approvalRequirements` to a document-generation `workspace.actions` entry whose
`command` is `approveRevision`:

```json
{
  "key": "approve-document",
  "label": "Approve document",
  "command": "approveRevision",
  "approvalRequirements": {
    "reviews": [{
      "key": "technical-review",
      "label": "Technical review",
      "agentKeys": ["technical-reviewer"],
      "scope": "CURRENT_DOCUMENT",
      "blockingKinds": ["blocker"]
    }],
    "override": {"roles": ["TENANT_ADMIN"]}
  }
}
```

Every listed agent must have a structured outcome from a successful preparation
execution associated with the current document content. Agents must be reachable
from the definition's preparation graphs. Labels and business selection belong
in the package; do not assume an agent named “reviewer” receives special treatment.
An unrelated agent's findings do not veto this action. Omitting requirements
preserves the existing action behavior.

`CURRENT_DOCUMENT` compares the stored draft and semantic document to the reviewed
revision. A later revision with identical content may reuse that review; changed
content requires a new review. Reviews cannot be supplied as caller JSON or inferred
from a summary sentence. Missing, stale or unsuccessful review evidence blocks the
action. The default blocking kind is `blocker`; an explicit `blockingKinds` list can
also select `finding` or `recommendation`. An empty list requires a completed review
without making its findings vetoes. Every selected `OPEN` item blocks the action. By default a fresh successful review
must remove it; marking a finding resolved does not bypass an approval gate. Set
`allowHumanResolution: true` on a requirement only when a recorded human resolution
may satisfy it. Recorded resolutions remain auditable; this is separate from a
role-limited approval override.

The backend returns the evaluation under each workspace action's
`approvalRequirements`, including requirement state, report IDs and blockers.
The same evaluation enforces the API operation. Disabling a button is not enforcement.
Existing access, draft validation, pending-question, rendering and revision checks
remain mandatory; a review requirement never replaces them.

## Recheck after editing

A workflow that supports rechecking can expose a separate completion action:

```json
{
  "key": "review-current-document",
  "label": "Recheck current document",
  "command": "completeReview",
  "outcome": "RECHECK",
  "refreshPreparation": true
}
```

The workflow must route this outcome back to document preparation. The platform
queues a new `recheck` preparation pass with the current draft as `previousDraft`,
without inventing human answers. Configure the corresponding preparation step and
its graph. Do not route back to the initial drafting stage and overwrite manual edits.

## Explicit exceptions

Omit `override` to prohibit exceptions. When configured, only members with a listed
tenant role or a listed [business role](../concepts/business-roles.md) may override these
review prerequisites. The request must carry
`approvalOverride: {"reason": "..."}` with a meaningful 10–4000 character reason.
The UI presents this as a separate exception action. The audit record includes the
actor, exact document revision, evaluated requirements and exception reason.
An override does not mark the agent report as resolved and cannot bypass access,
invalid document data or unanswered mandatory questions.

## Case decisions concerning a document

A case task outcome with `reviewArtifacts: true` on its form may also declare the
same `approvalRequirements`. Requirements concern that decision's selected latest
artifact. An allowed exception is supplied in `artifactContext.approvalOverride`.
Artifact/source revision checks and any `requirePriorSnapshotOutcome` requirement
still apply. Do not require a fresh commercial review for client acceptance unless
that is the intended business rule; it can instead depend on the previously sent
artifact snapshot.

## Historical findings and qualification

Reports remain immutable. After document edits, an older report is shown as belonging
to an earlier document version; it is not silently resolved or deleted. Completed
cases display recorded findings as history, rather than actions the user can perform.

Test missing reviews, open blockers, explicit resolution, document edits, fresh
rechecks, denied overrides, audited authorized overrides, and a second unrelated
business domain. Acceptance fixtures must not clear document blocker fields to
simulate resolution of structured outcomes. If a lifecycle test deliberately uses
an exception, invoke the real authorized exception action and retain its reason.
