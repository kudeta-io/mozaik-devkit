---
title: "Document types"
description: "Document types describe business documents, such as a supplier invoice, contract or correspondence letter."
---

**Concept key:** `documentTypes`. **Source:** a directory selected by `definitions.documentTypes`.

Document types describe business documents, such as a supplier invoice, contract or correspondence letter. Use them to establish which metadata, entity roles, classification rules, display conventions and processing requirements apply once a document is recognized as that type.

The example reuses a metadata term and assigns a default taxonomy category. Further fields bind entity roles, extraction hints, deterministic routing rules, evidence mappings or a processing profile. Classification itself is done by the intake pipeline selected in an [intake profile](intake-profiles.md); the Mozaik Default Pipeline does not classify.

**Example file:** `src/document-types/example.json`.

**Example schema:** [documentTypes-documentTypes.schema.json](../../contracts/schema/definitions/documentTypes-documentTypes.schema.json).

```json
{
  "key": "office.supplier-invoice",
  "label": "Supplier invoice",
  "defaultTaxonomyNodeKeys": [
    "office.finance"
  ],
  "fields": [
    {
      "termKey": "office.invoice-number",
      "required": true
    }
  ],
  "icon": "file-text",
  "display": {
    "iconColor": "#0F766E"
  }
}
```

**Complete example packages:** [gmail-intake-package](../../examples/gmail-intake-package/package-manifest.json), [invoice-routing-package](../../examples/invoice-routing-package/package-manifest.json).

## Fields

- `fields`: the metadata of this type. Each entry references a [term](terms.md) by `termKey` and may set `required`, an entity reference (`referenceKind: "entity"`, `referenceEntityTypeKey`, `defaultInputWidget: "entity-picker"`), `requiresRefinement` (the value must be an entity record, see [below](#values-that-must-be-a-record); needs `referenceEntityTypeKey`), `derivedFromEntityRole`/`derivedFromEntityAttribute` (fill the field from a resolved entity role; a name entered by hand or imported links the entity in that role when exactly one active entity has it) and `evidenceMappings` (copy a value from deterministic evidence such as a Swiss QR bill).
- `entityRoles`: the business parties a document of this type names, such as supplier and recipient. Each role has a `roleKey`, `label`, `entityTypeKey` or `allowedEntityTypeKeys`, `cardinality` (`SINGLE` or `MULTIPLE`), identifier hints (`candidateAttributes`, `strongIdentifierKeys`, `weakIdentifierKeys`), an `extractionHint` for the model, `disallowSameEntityAsRoleKeys`, `autoCreateOnNoMatch`, `manualCreateAllowed` and `requiredForActivation`.
- `aiExtractionHints`: short instructions given to the model when it classifies or extracts metadata for this type.
- `routingRules`: deterministic classification from a decoded QR code or barcode, before any model is asked. Each rule has a `key`, a `type` (`QR_JSON_PATH` with `jsonPath`/`equals`, `PREFIX`, `CONTAINS`, `REGISTRY_ID` or `SWISS_QR_BILL`) and an optional `confidence` (0–1).
- `defaultTaxonomyNodeKeys`, `allowedTaxonomyNodeKeys`, `taxonomyPolicy`: default and compatible [taxonomy](taxonomy.md) nodes. `taxonomyPolicy` is `suggested` (default), `open` or `strict`; with `strict`, assigning a node outside the allowed set is refused. The single-node `taxonomyNodeKey` is the legacy form.
- `processingProfileKey`: the [processing profile](processing-profiles.md) for documents of this type.
- `processingCapabilities.requiresTableExtraction`: text preparation must produce real table cells for this type.
- `secondaryWorkflowProcessKey`: a [BPMN](bpmn-definitions.md) process key a custom intake workflow can look up (action `platform.file.resolveSecondaryWorkflow`) to continue after classification; it must be a deployed process. The standard pipelines do not start it.
- `display`: `iconColor`, `documentNameTemplate` (calculated names from metadata tokens such as `{{document_date}}`), `fallbackMode` (`original_name` or `file_id`) and `metadataLayout`.
- `personalData`: `PERSONAL` or `SENSITIVE`, for a type whose documents hold more personal data than its fields say. Otherwise leave it out: a type takes the strongest marking of its [terms](terms.md).
- `icon`, `status`, `description`: appearance, `ACTIVE`/`INACTIVE`, help text.

An entity role and a field derived from it, as an example:

```json
{
  "entityRoles": [
    {
      "roleKey": "supplier",
      "label": "Invoice issuer",
      "entityTypeKey": "office.organization",
      "strongIdentifierKeys": ["vat_number", "iban"],
      "extractionHint": "The organization sending the bill, not the customer.",
      "disallowSameEntityAsRoleKeys": ["recipient"]
    }
  ],
  "fields": [
    {
      "termKey": "office.supplier",
      "derivedFromEntityRole": "supplier",
      "referenceKind": "entity",
      "referenceEntityTypeKey": "office.organization",
      "defaultInputWidget": "entity-picker",
      "requiresRefinement": true
    }
  ]
}
```

### Values that must be a record

A field with `requiresRefinement` and a `derivedFromEntityRole` that shows the entity's name holds the name of a record, not free text:

- People choose the record in a picker that searches the types of the role, and create one there unless the role sets `manualCreateAllowed: false` (creating needs the right to manage entities). A type that requires more than its name is created under Entities instead.
- A name a person sends that no record has is refused (`METADATA_ENTITY_UNKNOWN`), as is one that several records share until one is chosen (`METADATA_ENTITY_AMBIGUOUS`; the API takes the record in `entities`, by field key). A value the document already has never blocks another change.
- A name from extraction, an import or a workflow is kept, and waits in entity review when it does not match. This review does not stop the workflow.
- The choice replaces the entity linked in a `SINGLE` role, and emptying the field removes the link. The field follows the record: renaming or merging the entity renames the value, also one an import or a source supplied, as long as it still carries the former name.
- A value with no record behind it is shown as not linked.

Without `derivedFromEntityRole` there is no role to link the record in, so the value stays plain text.

### Choosing a record without requiring one

A field with `referenceKind: "entity"`, a `referenceEntityTypeKey` and `defaultInputWidget: "entity-picker"` that does not need a record still gets the record picker: it searches the records of `referenceEntityTypeKey` (of the role's types when the field shows the name of a `derivedFromEntityRole`) and creates one there unless that role sets `manualCreateAllowed: false` (creating needs the right to manage entities). The field stores the chosen record's name, as text; no record is required, and a name from extraction, an import or a workflow is kept as it is. With `derivedFromEntityRole`, the name links the entity in that role when exactly one active entity has it. `defaultInputWidget: "text"` keeps a plain text box. A picker on a field derived from another attribute of the role (`derivedFromEntityAttribute` other than the name) is ignored.

## Appearance

A document type has its own visual identity, independent of taxonomy nodes and workflow status. Set the top-level `icon` to a key from the [icon catalog](../../catalogs/icons.json) and `display.iconColor` to a hexadecimal color (`#RGB`, `#RGBA`, `#RRGGBB` or `#RRGGBBAA`). Omit either for the application fallback; malformed colors are rejected. Do not put SVG or CSS in these fields. When editing appearance, keep the other `display` settings. Use a coherent palette across related types; color identifies the type and must not suggest approval, error or lifecycle state.

**Keep the boundary clear.** A type is not an individual file or an approval. Reclassifying a file can change applicable processing and validation; existing executions may keep their pinned definitions. Extraction hints guide a model; they are not validation, and a routing rule match is not a business check.

Full contract: [documentTypes schema](../../contracts/schema/modules/document-types.schema.json).

## Connects to

- [Terms](terms.md) — `fields[].termKey` references the metadata terms of the type.
- [Taxonomy](taxonomy.md) — `defaultTaxonomyNodeKeys` and `allowedTaxonomyNodeKeys` reference nodes.
- [Entity types](entity-types.md) — `entityRoles[].entityTypeKey`/`allowedEntityTypeKeys` and `fields[].referenceEntityTypeKey` reference entity types.
- [Processing profiles](processing-profiles.md) — `processingProfileKey` selects one.
- [BPMN definitions](bpmn-definitions.md) — `secondaryWorkflowProcessKey` names a deployed process.
- [Intake profiles](intake-profiles.md) — the selected pipeline classifies documents into these types.
- [Document features](document-features.md) — `defaultDocumentTypeKey` points a feature at a type.
- [Sources](sources.md), [ePost](epost.md) — assign a type with `documentTypeKey`/`defaultDocumentTypeKey`.
- [Document templates](document-templates.md) — bindings read entity roles by `roleKey`.
- [Knowledge bases](knowledge-bases.md) — `documentTypeKeys` filters a scope by type.
- [Spaces](spaces.md) — `enabledDocumentTypeKeys` lists the types relevant to a space.
- [Tenant settings](tenant-settings.md) — `dossierBrowsing` places types in a dossier tree with `documentTypePlacements`.
