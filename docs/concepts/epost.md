---
title: "ePost"
description: "ePost configures connections for a supported postal/digital delivery service."
---

**Concept key:** `epost`. **Source:** a directory selected by `definitions.epost`.

ePost configures connections for a supported postal/digital delivery service. Use it when approved correspondence must be exchanged through that connector rather than merely rendered as a PDF.

Connections specify the environment (`MOCK`, `TEST` or `PRODUCTION`), authentication (`NONE`, `API_KEY` or `API_KEY_AND_BEARER`, with `apiKeySecretRef` and `bearerTokenSecretRef` naming declared [secrets](secrets.md)), the participant identity under `tenant`, and explicit `outbound` (delivery channels, PDF/A check, status polling) and `inbound` (polling of received letters) settings. Both directions are off unless enabled, and a connection needs at least one of them enabled, even while the connection itself is disabled (`epost.direction.missing`). The example enables outbound DIGITAL delivery on a disabled MOCK connection, so it demonstrates configuration without sending real mail. A MOCK connection needs a `baseUrl` (`epost.baseUrl.required`). Only the `DIGITAL` delivery channel is supported today: a `PHYSICAL` (printed and posted) channel is accepted with a warning but not delivered. No workflow action sends a letter (see `catalogs/workflow-actions.json`). For received letters, `inbound.import` names the space they are put into (`destinationSpaceKey`) and the [person](organization-seeds.md) of kind `SERVICE` they are imported as (`createdByServiceUserKey`). An unknown space and a person who is not a service member are refused (`epost.import.space.missing`, `epost.import.serviceUser.human`); a person the package does not declare is a warning (`epost.import.serviceUser.undeclared`), and no letter is imported until the tenant has them. Folders cannot be named: they have no key. Neither can a document type: the document intake determines it from the letter. Production participant IDs and credentials must come from the authorized service installation; set the secret values with `mozaik secret set`.

**Example file:** `src/epost/settings.json`.

**Example schema:** [epost-settings.schema.json](../../contracts/schema/definitions/epost-settings.schema.json).

```json
{
  "apiVersion": "mozaik.kudeta.io/epost/v1",
  "kind": "EpostModule"
}
```

**Example file:** `src/epost/post-test.json`.

**Example schema:** [epost-connections.schema.json](../../contracts/schema/definitions/epost-connections.schema.json).

```json
{
  "key": "office.post-test",
  "name": "Postal connector test",
  "enabled": false,
  "environment": "MOCK",
  "baseUrl": "https://epost-mock.example.invalid",
  "auth": {
    "mode": "NONE"
  },
  "tenant": {
    "participantId": "EXAMPLE-PARTICIPANT",
    "senderName": "Example Office"
  },
  "outbound": {
    "enabled": true,
    "defaultChannelPreferences": [
      "DIGITAL"
    ]
  },
  "inbound": {
    "enabled": false
  }
}
```

**Keep the boundary clear.** Generating or approving a PDF does not send it. Delivery is a separate authorized action with its own statuses. Do not enable a live environment as a formatting test or mistake provider acceptance for final delivery.

Full contract: [epost schema](../../contracts/schema/modules/epost.schema.json).

## Connects to

- [Secrets](secrets.md) — `auth.apiKeySecretRef` and `auth.bearerTokenSecretRef` name declared secrets.
- [Spaces](spaces.md) — `inbound.import.destinationSpaceKey` names the space received letters go to.
