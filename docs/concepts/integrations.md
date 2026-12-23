---
title: "Integrations"
description: "Integrations group reusable schemas, connection declarations, inbound/outbound API definitions and workflow bindings for an external system."
---

**Concept key:** `integrations`. **Source:** a directory selected by `definitions.integrations`; collections: `schemas`, `connections`, `inbound-apis`, `outbound-apis`, `workflow-bindings`.

Integrations group reusable schemas, connection declarations, inbound/outbound API definitions and workflow bindings for an external system. Use them when the tenant must exchange structured data with a business service: an ERP calls back when an invoice is booked, a process submits a record to a remote API, an agent uses a remote MCP server's tools, or a dataset feed reads a database. Do not use them for reading files or mailboxes into the document store: that is [Sources](sources.md).

The concept has five collections, each one JSON object per file:

| Collection | Holds | Required for activation |
|---|---|---|
| `schemas/` | Reusable JSON Schemas, by `key`, that inbound APIs reference with `request.schemaRef` | `key`, `schema` |
| `connections/` | Where an external system is and how to authenticate | `key`, `name`, `providerType`, `baseUrl` |
| `inbound-apis/` | Endpoints the external system calls, and what each call starts | `key`, `name`, `url.method`, `url.path` |
| `outbound-apis/` | Operations Mozaik calls on a connection | `key`, `name`, `connectionKey` (an existing connection) |
| `workflow-bindings/` | Which BPMN element of a process calls which outbound API | `processKey`, `bindings[]` with `bpmnElementId` and `outboundApiKey` |

Validation refuses an item that lacks a field of the last column (`integrations.item.incomplete`,
with the field's path) and an outbound API whose `connectionKey` names no integration or source
connection of the package (`integrations.item.connection.unknown`).

## Connection kinds

`providerType` selects the kind of connection:

- `MCP`: a remote MCP server whose tools agents may call. The schema types it fully (`baseUrl`
  over https, `auth` with `NONE`, `BEARER` or `API_KEY`, and the declared `tools`, each with
  `alias`, `remoteName`, `inputSchema` and `mutating`). See [Agents](agents.md).
- `JDBC`: a PostgreSQL or SQL Server database that dataset feeds read, with
  `auth: { "mode": "PASSWORD", "username", "passwordSecretRef" }`. See
  [Datasets](datasets.md#feeds-filling-a-table-from-your-systems).
- `HTTP`: a web API, with a `baseUrl` and `auth` (`NONE`, or `API_KEY` with `headerName` and
  `apiKeySecretRef`). Outbound APIs and HTTP dataset feeds use it.

Credentials are always references to declared [secrets](secrets.md) (`apiKeySecretRef`,
`passwordSecretRef`); an administrator sets the values on the tenant with `mozaik secret set`.

**Example file:** `src/integrations/settings.json`.

**Example schema:** [integrations-settings.schema.json](../../contracts/schema/definitions/integrations-settings.schema.json).

```json
{
  "apiVersion": "mozaik.kudeta.io/integrations/v1",
  "kind": "IntegrationModule"
}
```

**Example file:** `src/integrations/schemas/erp-request.json`.

**Example schema:** [integrations-schemas.schema.json](../../contracts/schema/definitions/integrations-schemas.schema.json).

```json
{
  "key": "office.erp-request",
  "schema": {
    "type": "object",
    "required": [
      "invoiceId"
    ],
    "properties": {
      "invoiceId": {
        "type": "string"
      }
    }
  }
}
```

**Example file:** `src/integrations/connections/erp.json`.

**Example schema:** [integrations-connections.schema.json](../../contracts/schema/definitions/integrations-connections.schema.json).

```json
{
  "key": "office.erp",
  "name": "ERP",
  "providerType": "HTTP",
  "baseUrl": "https://erp.example.com/api",
  "auth": {
    "mode": "API_KEY",
    "headerName": "X-Api-Key",
    "apiKeySecretRef": "office.erp-api-key"
  },
  "defaults": { "timeoutMs": 10000 }
}
```

`defaults.timeoutMs` bounds each outbound call on an `HTTP` connection, from connecting to the
last byte of the answer: 1000 to 90000, 30000 (30 seconds) without it.

**Example file:** `src/integrations/inbound-apis/erp-callback.json`.

**Example schema:** [integrations-inboundApis.schema.json](../../contracts/schema/definitions/integrations-inboundApis.schema.json).

```json
{
  "key": "office.erp-callback",
  "name": "ERP invoice booked",
  "url": {
    "method": "POST",
    "path": "/erp/invoices"
  },
  "auth": {
    "mode": "API_KEY",
    "headerName": "X-Api-Key",
    "apiKeySecretRef": "office.erp-inbound-key"
  },
  "request": {
    "schemaRef": "office.erp-request"
  },
  "idempotency": {
    "mode": "BODY",
    "bodyJsonPointer": "/invoiceId"
  },
  "trigger": {
    "type": "START_PROCESS",
    "processKey": "office.invoice-review",
    "businessKeyTemplate": "${body.invoiceId}",
    "variables": {
      "invoiceId": "${body.invoiceId}"
    }
  }
}
```

The external system sends a JSON `POST` to `<api-url>/i/<tenant key>/erp/invoices`, where
`<api-url>` is the tenant API address including `/api/v1`, the address `mozaik tenant login`
uses (for example `https://api.example.com/api/v1/i/acme/erp/invoices`). The public address requires `auth.mode: "API_KEY"`: a call
without the matching header, or to an API declared with `NONE`, is refused. A call is then checked
against the request schema, deduplicated by the idempotency value, and starts the process
(`START_PROCESS`, the default) or correlates a BPMN message (`CORRELATE_MESSAGE`, with
`messageName`). `${body.<field>}` reads the call's JSON body. An inbound call cannot start a
[case](case-types.md) (no workflow action starts a case from a process either; `platform.case.start`
runs only from a schedule): a record another system pushes becomes a process, or a case that a
schedule starts from it later.
An inbound API with `trigger.type: "TASK_REPLY"` receives employees' chat replies for a
[notification policy](notification-policy.md) chat channel.

**Example file:** `src/integrations/outbound-apis/book.json`.

**Example schema:** [integrations-outboundApis.schema.json](../../contracts/schema/definitions/integrations-outboundApis.schema.json).

```json
{
  "key": "office.book",
  "name": "Submit invoice to ERP",
  "connectionKey": "office.erp",
  "request": {
    "method": "POST",
    "path": "/invoices"
  },
  "response": {
    "successStatuses": [
      200,
      201
    ]
  }
}
```

`request.path` is appended to the connection's `baseUrl`; without `successStatuses` any 2xx
answer is a success.

**Example file:** `src/integrations/workflow-bindings/invoice-review.json`.

**Example schema:** [integrations-workflowBindings.schema.json](../../contracts/schema/definitions/integrations-workflowBindings.schema.json).

```json
{
  "processKey": "office.invoice-review",
  "bindings": [
    {
      "bpmnElementId": "submitToErp",
      "outboundApiKey": "office.book"
    }
  ]
}
```

## Calling an external API from a process

A process calls a remote HTTP API with a service task running `platform.integration.outbound`.
Four definitions work together, and each one has a single job:

1. The **connection** says where the system is and how to authenticate (`providerType: "HTTP"`).
2. The **outbound API** says what one call looks like: method, path, query, body, which answers
   count as success and which values to keep from the answer.
3. The **workflow binding** says which BPMN element makes the call, which values it sends, and
   which BPMN message brings the answer back.
4. The **BPMN service task** runs the action and passes the process values the binding reads.

The action only queues the call: it returns at once with `integrationRequestId`, and a background
worker sends the request. The answer reaches the process only through the binding's `result`,
as a BPMN message with mapped variables. Its input and output contracts are in the kit's
`catalogs/workflow-actions.json` and in the tenant's `list_workflow_actions`.

**Example file:** `src/integrations/outbound-apis/erp-book-invoice.json`.

**Example schema:** [integrations-outboundApis.schema.json](../../contracts/schema/definitions/integrations-outboundApis.schema.json).

```json
{
  "key": "office.erp-book-invoice",
  "name": "Book an invoice in the ERP",
  "connectionKey": "office.erp",
  "request": {
    "method": "POST",
    "path": "/clients/${input.clientId}/invoices",
    "query": { "source": "mozaik" },
    "body": {
      "invoiceNumber": "${input.invoiceNumber}",
      "amount": "${input.amount}",
      "city": "${input.client.address.city}",
      "note": "Booked by Mozaik for ${input.clientName}"
    }
  },
  "response": {
    "successStatuses": [200, 201],
    "maxBodyBytes": 65536,
    "resultMapping": {
      "bookingId": "${response.body.booking.id}",
      "firstLine": "${response.body.lines.0.id}",
      "state": "${response.body.state:-BOOKED}"
    }
  }
}
```

**Example file:** `src/integrations/workflow-bindings/invoice-booking.json`.

**Example schema:** [integrations-workflowBindings.schema.json](../../contracts/schema/definitions/integrations-workflowBindings.schema.json).

```json
{
  "processKey": "office.invoice-booking",
  "bindings": [
    {
      "bpmnElementId": "bookInErp",
      "outboundApiKey": "office.erp-book-invoice",
      "input": {
        "clientId": "${variables.clientId}",
        "invoiceNumber": "${variables.invoiceNumber}",
        "amount": "${variables.amount}",
        "client": "${variables.client}",
        "clientName": "${variables.client.name:-unknown client}"
      },
      "result": {
        "messageName": "erpInvoiceBooked",
        "correlationBusinessKey": "${businessKey}",
        "variables": {
          "erpBookingId": "${result.bookingId}",
          "erpState": "${result.state}"
        }
      },
      "failure": {
        "messageName": "erpInvoiceFailed",
        "variables": {
          "erpError": "${error.code}",
          "erpErrorDetail": "${error.message}",
          "erpStatus": "${error.status}"
        }
      }
    }
  ]
}
```

The service task in `office.invoice-booking`, followed by the message catch event that receives
the answer:

```xml
<serviceTask id="bookInErp" name="Book in the ERP">
  <extensionElements>
    <mozaik:action key="platform.integration.outbound">
      <mozaik:input>{"clientId": "${variables.clientId}", "invoiceNumber": "${variables.invoiceNumber}",
        "amount": "${variables.amount}", "client": "${variables.client}"}</mozaik:input>
    </mozaik:action>
  </extensionElements>
</serviceTask>
<eventBasedGateway id="awaitErp"/>
<intermediateCatchEvent id="erpAnswered">
  <messageEventDefinition messageRef="erpInvoiceBooked"/>
</intermediateCatchEvent>
<intermediateCatchEvent id="erpFailed">
  <messageEventDefinition messageRef="erpInvoiceFailed"/>
</intermediateCatchEvent>
<message id="erpInvoiceBooked" name="erpInvoiceBooked"/>
<message id="erpInvoiceFailed" name="erpInvoiceFailed"/>
```

### How the values flow

- **Service task to binding.** The action's input (the `<mozaik:input>` binding, or all process
  variables without one, plus `businessKey`, `bpmnElementId` and `actionKey`) is what the
  workflow binding's `input` reads as `${variables.<name>}`. The binding is found by the
  process key and the service task's element ID, so every element that runs the action needs
  its own entry in `bindings`.
- **Binding to request.** The outbound API reads the rendered binding input as
  `${input.<name>}` in `request.path`, the `request.query` values and the `request.body`.
  A value that is one whole placeholder keeps its JSON type: a number, a flag, an object or a
  list arrives in the body as such (`"amount": "${input.amount}"` sends `1250.5`). A placeholder
  inside other text renders as text (`"Invoice ${input.invoiceNumber}"`), and so does every value
  in `request.path` and `request.query`. A dotted path follows nested values and a number segment
  selects a list item, in the binding (`${variables.client.address.city}`,
  `${variables.lines.0.id}`) as in the outbound API (`${input.client.address.city}`).
  `${name:-fallback}` gives a value when the variable is missing or empty; a missing value
  without a fallback is empty text.
- **Path and query.** `request.path` is appended to the connection's `baseUrl`. It must start
  with `/` and cannot contain `?`, `#`, `\` or `//`; each placeholder in it is URL-encoded, so a
  value cannot add a path segment. Put parameters in `request.query`, which the platform encodes.
- **Body.** Only `POST`, `PUT` and `PATCH` send `request.body`, as JSON with
  `Content-Type: application/json`. `GET` and `DELETE` are sent without a body; any other
  method is refused. There is no way to set other headers.
- **Answer to result.** An answer whose status is in `response.successStatuses` (any 2xx without
  it) is a success. `response.resultMapping` picks values from the JSON answer with
  `${response.body.<path>}` (or `${body.<path>}`); a number segment selects a list item and
  `${request.id}` is the integration request. The binding's `result.variables` then read those
  values as `${result.<name>}` and become the variables of the BPMN message `result.messageName`,
  correlated with `correlationBusinessKey` (`${businessKey}` is the calling process's business
  key). A binding without `result` sends the request and never resumes the process.
- **Failure to message.** The binding's `failure` names the BPMN message sent when the call fails
  for good (`messageName`, an optional `correlationBusinessKey` that defaults to the result's,
  and `variables`). Its variables read `${error.code}`, `${error.message}`, `${error.status}`
  (the HTTP status, empty without an answer), the answer as `${response.body.<path>}` and
  `${integrationRequest.id}`. Wait for both messages with an event-based gateway, as above.

### Failures, retries and the request log

- Every call is recorded as an integration request with its status (`PENDING`, `RUNNING`,
  `SUCCEEDED`, `FAILED`), the answer's status and body, and the error. Tenant administrators
  read them with `GET /integrations/requests` (filter by `direction=OUTBOUND`, `status` or
  `businessKey`) and retry a failed one with `POST /integrations/requests/{requestId}/retry`.
- A call ends after the connection's `defaults.timeoutMs` (30 seconds without it), connecting and
  reading the whole answer included (error code `OUTBOUND_TIMEOUT`). An answer larger than the
  outbound API's `response.maxBodyBytes` (1 MiB without it, at most 4 MiB) is not read further
  and fails the request at once with `OUTBOUND_RESPONSE_TOO_LARGE`.
- A network error, a timeout or an answer `408`, `429` or `5xx` is retried, up to three attempts
  by default with a growing delay. Another error status fails the request at once
  (`OUTBOUND_HTTP_<status>`). Redirects are not followed. A runtime on shared or dedicated pools
  never repeats a call that may have reached the remote system: there a timeout or a lost answer
  fails the request at once, and so does an error status.
- A request that fails for good sends the binding's `failure` message, so the process can take
  its error path. Without `failure` no message is sent and the process keeps waiting at its catch
  event: then put a timer on it (an event-based gateway with a timer) and route the timeout to a
  task for a person.
- The call is made at least once, not exactly once: a retry after a timeout can repeat a call
  the remote system already received. Make the remote operation idempotent, for example by
  sending a business identifier the remote system deduplicates on.

### Authentication and the allowed origins

- An `HTTP` connection authenticates with `auth.mode` `NONE` or `API_KEY`. `API_KEY` sends the
  secret's value unchanged in the `headerName` header; for a bearer token, use
  `"headerName": "Authorization"` and store the secret value as `Bearer <token>`. Set the value
  with `mozaik secret set <key>`; a missing value fails the call.
- **The operator's allow-list decides which systems a tenant can call.** The connection's
  `baseUrl` origin (scheme, host and port) must be listed in the deployment's outbound allowed
  origins (`mozaik.http.outbound.allowed-origins`, the runtime chart's `outbound.allowedOrigins`).
  An empty list refuses every call, and a tenant package cannot extend it. A call to an origin
  that is not listed is recorded and fails at once with `OUTBOUND_ENDPOINT_NOT_TRUSTED` in the
  request log, and the binding's `failure` message is sent (`${error.code}` is
  `OUTBOUND_ENDPOINT_NOT_TRUSTED`). Ask the operator to add the origin before activating the
  package; `http://` origins are possible but belong only in development.
- **MCP servers have their own allow-list.** The host of an `MCP` connection's `baseUrl` must be
  listed in `mozaik.mcp.allowed-hosts` (the runtime chart's `outbound.mcpHosts`, host names only).
  Otherwise each call fails with `MCP_HOST_NOT_ALLOWED`. A failed call of a tool that only reads,
  or that was never sent, is an ordinary tool error: the agent may try again, and `onError` of a
  `TOOL` node applies.
- `baseUrl` cannot hold a query string, a fragment, user credentials or `${...}` placeholders.

**Keep the boundary clear.** A schema-valid integration is not proof that the remote system is reachable or that a secret has a value: check the connection on a test tenant. Do not invent trigger types, auth modes or endpoint fields beyond those above, and do not confuse integration APIs with content-source synchronization. Keep secret values out of the package.

Full contract: [integrations schema](../../contracts/schema/modules/integrations.schema.json).

## Connects to

- [Secrets](secrets.md) — `apiKeySecretRef` and `passwordSecretRef` name declared secrets.
- [BPMN definitions](bpmn-definitions.md) — inbound `trigger.processKey` and workflow-binding `processKey` name a process; `bpmnElementId` is an element of its XML.
- [Agents](agents.md) — agents call the tools of `MCP` connections.
- [Datasets](datasets.md) — feeds read `JDBC` and `HTTP` connections through `connectionKey`.
- [Lists](lists.md) — provider-backed lists can name a connection with `connectionKey`.
- [Notification policy](notification-policy.md) — chat policies name the inbound and outbound APIs of a messaging channel.
- [Sources](sources.md) — the concept for importing files and mail, not for API exchange.
