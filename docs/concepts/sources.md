---
title: "Sources"
description: "Sources declare where incoming content is read and where it is placed."
---

**Concept key:** `sources`. **Source:** a directory selected by `definitions.sources`; collections: `connections`, `definitions`.

Sources declare where incoming content is read and where it is placed. Use them for a Gmail or Microsoft 365 mailbox, a drive folder or a document-management repository whose files should arrive in Mozaik as documents. Do not use them to exchange structured data with a business system's API: that is [Integrations](integrations.md).

A connection declares the provider, and its authentication mode. The account behind it belongs to the tenant. A source definition selects the connection, what to import and which intake profile handles the imported files. There may be several connections per tenant and several source definitions per connection. Use stable keys; filenames do not identify the mailbox or determine routing.

Declare `"sources": "src/sources"` in the owning module's `definitions`, then put one connection per file under `src/sources/connections/` and one source definition per file under `src/sources/definitions/`.

**Example file:** `src/sources/connections/mailbox.json`.

**Example schema:** [sources-connections.schema.json](../../contracts/schema/definitions/sources-connections.schema.json).

```json
{
  "key": "office.mailbox",
  "name": "Office mailbox",
  "providerType": "GMAIL",
  "authMode": "OAUTH2",
  "status": "PENDING"
}
```

**Complete example package:** [gmail-intake-package](../../examples/gmail-intake-package/package-manifest.json).

**Example file:** `src/sources/definitions/incoming-mail.json`.

**Example schema:** [sources-definitions.schema.json](../../contracts/schema/definitions/sources-definitions.schema.json).

```json
{
  "key": "office.incoming-mail",
  "name": "Incoming mail",
  "connectionKey": "office.mailbox",
  "email": {
    "labelIds": [
      "INBOX"
    ],
    "initialImport": {
      "mode": "FUTURE_ONLY"
    },
    "content": "ATTACHMENTS",
    "intakeProfileKey": "office.default-intake"
  }
}
```

**Keep the boundary clear.** Never export OAuth tokens, refresh tokens, mailbox history cursors or passwords. A source definition is not proof of connectivity: authorizing the mailbox is a separate step on the tenant, and releasing a new configuration never authorizes a mailbox or makes a connection ready. Imported content remains subject to intake, access and idempotency rules.

Full contract: [sources schema](../../contracts/schema/modules/sources.schema.json).

## Gmail connections

The mailbox belongs to the tenant, not to the package: an administrator enters it under
Connections, signs in to that exact mailbox and switches receiving on. Activating a package never
starts an import. `mailboxAddress` is deprecated; a value is taken over once, with a warning. Omit `scopes` for the connector's read-only default, or declare only
`https://www.googleapis.com/auth/gmail.readonly`. Do not put tokens, OAuth sessions, passwords,
client secrets, history IDs or sync checkpoints in package files. A Gmail connection may declare
only `PENDING` or `DISABLED` as its initial status, and its optional `config` object must be empty.

## Microsoft 365 connections

```json
{
  "key": "office.mailbox",
  "name": "Office mailbox",
  "providerType": "MICROSOFT_365",
  "authMode": "OAUTH2"
}
```

An administrator enters the mailbox under Connections, together with the application their
organization registered in Microsoft Entra and its secret. Nobody signs in. The package names none
of it: `mailboxAddress`, `scopes`, `secretRef` and values in `config` are refused.

## Email intake policy

Gmail and Microsoft 365 source definitions require `email`:

```json
{
  "key": "email.primary.attachments",
  "connectionKey": "email.primary",
  "name": "Primary attachments",
  "autoSync": true,
  "importDeletes": false,
  "email": {
    "labelIds": ["INBOX"],
    "initialImport": { "mode": "FUTURE_ONLY" },
    "content": "ATTACHMENTS",
    "pollIntervalSeconds": 60,
    "metadataAssignments": [
      {
        "documentTypeKey": "correspondence",
        "termKey": "receiving_mailbox",
        "mode": "FIXED",
        "sourceAttribute": "MAILBOX_ADDRESS"
      }
    ]
  }
}
```

- `folder`: Microsoft 365 only. The folder to read, as names separated by `/`. `INBOX` is the inbox
  in every language, for example `INBOX/Invoices`. Omit it for the inbox. Subfolders are not
  included.
- `labelIds`: Gmail only, and required there. Label IDs, not display names. A message must carry all selected labels. Use
  separate definitions for independent label policies.
- `content`: `ATTACHMENTS` imports the attachments and keeps the original email as provenance.
  Deleting an email does not delete imported documents.
- `initialImport`: `FUTURE_ONLY` starts from the first successful connector initialization and is
  never reset by a routine activation or reconnect. For a bounded historical import use
  `{"mode":"SINCE_DATE","receivedAfter":"2026-10-01T00:00:00Z"}`. Changing the initial-import
  policy does not replay mail that was already processed.
- `intakeProfileKey`: a declared, active [intake profile](intake-profiles.md); omit it to use the
  tenant default: the active profile with `isDefault`, otherwise the one keyed
  `default-document-intake`, otherwise the first by key.
- File-source fields (`rootPath`, `rootRemoteId`, `filter`) do not apply to an email definition.
- Email imports go to the normal unplaced-file location. `destinationSpaceKey` and
  `destinationFolderKey` are refused for email definitions at runtime
  (`GMAIL_DESTINATION_BINDING_UNAVAILABLE`); do not set them.

When policies overlap, each definition imports its own files with its own metadata; files are
never merged across definitions.

## Metadata assignments

Assignments reference configured [document types](document-types.md) and [terms](terms.md). A
term must belong to the referenced type. An assignment applies once that type is known; it does
not force classification. There may be only one assignment per document-type/term pair in a
definition.

- `DEFAULT` supplies an initial value when absent. Extraction and authorized human review may
  refine it, and retries keep later edits.
- `FIXED` supplies connector-owned metadata that automatic extraction cannot replace. Authorized
  human editing remains possible and survives retries.

Specify exactly one of `value` (a literal string, number or boolean) and `sourceAttribute`
(`MAILBOX_ADDRESS`, `FROM_ADDRESS`, `SUBJECT`, `RECEIVED_AT` or `MESSAGE_ID`). `RECEIVED_AT` maps
to a `DATETIME` term; the other attributes map to `TEXT` or `TEXTAREA`. Entity references cannot
come from email attributes. Sender headers are untrusted routing data and never grant permissions.

Validation checks reference ownership, active types and profiles, term membership, duplicate
targets and literal value types. When the referenced types, terms or intake profiles come from
another module, declare that module as a dependency. The complete
[gmail-intake-package](../../examples/gmail-intake-package/package-manifest.json) example defines two mailboxes with
different metadata values and no credentials.

## Connects to

- [Intake profiles](intake-profiles.md) — `email.intakeProfileKey` selects the intake journey for imported files.
- [Document types](document-types.md) and [Terms](terms.md) — `metadataAssignments` name a `documentTypeKey` and a `termKey`.
- [Secrets](secrets.md) — a connection other than a mailbox names its credential with `secretRef`.
- [Integrations](integrations.md) — the concept for API exchange rather than content import.
