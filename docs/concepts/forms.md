---
title: "Forms"
description: "Forms define reusable user-input schemas and presentation."
---

**Concept key:** `forms`. **Source:** a directory selected by `definitions.forms`.

Forms define reusable user-input schemas and presentation. Use one when a purchase request, inspection or service request needs consistent data collection across case, task or process entry points. Define the form once and reference it by key instead of repeating an inline schema in each consumer.

The example collects a short summary and a supplier chosen from a catalog, and copies the summary into a workflow variable.

**Example file:** `src/forms/example.json`.

**Example schema:** [forms-forms.schema.json](../../contracts/schema/definitions/forms-forms.schema.json).

```json
{
  "key": "office.request-input",
  "name": "Request details",
  "schema": {
    "type": "object",
    "additionalProperties": false,
    "required": [
      "summary"
    ],
    "properties": {
      "summary": {
        "type": "string",
        "minLength": 10
      },
      "supplier": {
        "type": "string",
        "x-mozaik-reference": {
          "kind": "catalog-item",
          "catalogKey": "office.approved-suppliers"
        }
      }
    }
  },
  "outputBindings": {
    "requestSummary": "/summary"
  }
}
```

## Fields

- `schema`: the JSON Schema of the submitted object.
- `x-mozaik-reference` (inside `schema`, on a `string` property): makes the field a record selector. `{"kind": "catalog-item", "catalogKey": ...}` selects an authorized record of a catalog; `{"kind": "entity", "entityTypeKeys": [...]}` selects an entity of the listed types. The older form-level `catalogFields` (`pointer` + `catalogKey`) is deprecated; do not use both for the same field.
- There is no file-upload field: photos or attachments reach a case through its dossier after
  the case starts, not through the start form.
- Titles and descriptions in `schema` are shown as written: forms are not translated (see
  [Translations](translations.md)). A form per language is the only way to show a form in
  another language than the viewer's.
- `outputBindings`: maps workflow variable names to JSON pointers into the submitted value. Reserved names such as `actorUserId`, `caseId` and `configurationId` are refused. A variable the chosen task outcome also sets takes the outcome's value.
- `presentation.layout`: `task`, `focused-workbench`, `guided-preparation` or (for case task forms) `case-workspace`; `presentation.steps` groups fields for `guided-preparation` (see [Task definitions](task-definitions.md)).

**Keep the boundary clear.** A form does not run work or own a submission lifecycle; its consumer does. Do not configure a conflicting inline schema beside a form reference. Required fields and live catalog availability are validated again at submission, and selecting a record never grants access to it.

Full contract: [forms schema](../../contracts/schema/modules/forms.schema.json). More detail: [Business Capabilities](../how-to/business-capabilities.md).

## Connects to

- [Task definitions](task-definitions.md) — `formRef` gives a task its form and outcomes input.
- [Case types](case-types.md) — `inputFormRef` collects a case's start input; `taskForms.*.formRef` reuses a form for a case task.
- [BPMN definitions](bpmn-definitions.md) — `inputFormRef` collects a process's start input.
- [Catalogs](catalogs.md) — `x-mozaik-reference.catalogKey` (or deprecated `catalogFields[].catalogKey`) selects a record from a catalog.
- [Entity types](entity-types.md) — `x-mozaik-reference.entityTypeKeys` restricts an entity selector to those types.
