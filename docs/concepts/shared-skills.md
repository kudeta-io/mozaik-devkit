---
title: "Shared skills"
description: "A shared skill is a portable procedure following the Agent Skills standard."
---

**Concept key:** `skills`. **Source:** a directory selected by `definitions.skills`.

A shared skill is a portable procedure following the [Agent Skills specification](https://agentskills.io/specification). Define it once and attach its key to several agents. Use one for a reusable method, such as how to review a document or summarize evidence, that more than one agent should follow. Keep an agent's own role and business policy in its prompt instead.

Each definition holds a stable `key` and a package-relative `resource` pointing to a `SKILL.md`. The folder holding `SKILL.md` is portable and may include `references/`, `assets/` and `scripts/`.

**Example file:** `src/skills/document-review.json`.

**Example schema:** [skills-skills.schema.json](../../contracts/schema/definitions/skills-skills.schema.json).

```json
{
  "key": "document-review",
  "resource": "resources/skills/document-review/SKILL.md"
}
```

`SKILL.md` starts with YAML front matter: required `name` (matching its folder) and `description`, optional `license`, `compatibility`, `metadata` (string values) and `allowed-tools`. Markdown instructions follow:

```markdown
---
name: document-review
description: Review a complete source document and summarize its evidence.
---
Read the requested document with the authorized document tools. Check completeness
and the returned source version before summarizing. Report missing content rather
than inventing evidence. Follow references/checklist.md when present.
```

## Pinned and optional agent skills

Use `pinnedSkillKeys` for instructions that must be active before the first model call, and `optionalSkillKeys` for capabilities the agent may load when relevant. Both reference shared skill definitions. A skill cannot appear in both lists. Legacy `skillKeys` is accepted as pinned attachments; migrate it to `pinnedSkillKeys` when editing.

```json
{"pinnedSkillKeys": ["document-summary"], "optionalSkillKeys": ["research-methodology"]}
```

Pinned instructions enter the context before the first model call. Optional skills initially expose only their names and descriptions; the agent loads their instructions with the `load_skill` tool and referenced text with `read_skill_resource`, both added automatically for an agent with skills. Loaded content is reused within a run and kept across approval continuations.

## Limits

- Supporting files are read as UTF-8 text, up to 64 KiB per file. Binary assets stay in the package but are not readable by the agent.
- A skill holds at most 256 files and 8 MiB in total.
- Bundled scripts are kept as resources and never executed.

**Keep the boundary clear.** Skills never grant tools, knowledge scope or document access, and never bypass approvals. `allowed-tools` is descriptive; the agent's `enabledTools` and the tenant's [tool policy](tool-policy.md) remain authoritative, so do not disable `load_skill` or `read_skill_resource` there for agents with optional skills. To share a skill across configurations, put it in a standalone module that other modules declare as a dependency. Legacy `skillResources` on an agent still compose Markdown into its prompt at import; prefer skill keys for new work.

Full contract: [skills schema](../../contracts/schema/modules/skills.schema.json).

## Connects to

- [Agents](agents.md) — agents attach skills by key in `pinnedSkillKeys` and `optionalSkillKeys`.
- [Tool policy](tool-policy.md) — optional skills load through the `load_skill` and `read_skill_resource` tools.
- [Module packages](module-packages.md) — a skill shared across configurations ships in a standalone module.
