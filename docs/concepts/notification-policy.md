---
title: "Notification policy"
description: "Notification policy describes which supported events produce notifications and which related people receive them."
---

**Concept key:** `notificationPolicy`. **Source:** a directory selected by `definitions.notificationPolicy`; collections: `policies` (directory `policies/`), `chatPolicies` (directory `chat/`).

Notification policy describes which supported task events produce in-app notifications and which related people receive them, and how chat-enabled tasks reach employees on a messaging channel. Use it to notify the assignee when review work is assigned without repeating notification text across task definitions, or to let employees receive and answer tasks on WhatsApp or SMS.

It is **tenant-wide**: it belongs to the configuration, and a standalone module cannot contain it. Task definitions select policies by key.

## Task notification policies (`policies/`)

A task definition selects a policy with `notificationPolicyKey` (or `notificationPolicy`, a key or an object with `key`). The policy enables the `created` and `assigned` events and lists the recipients: `assignee`/`assigned-user`, `claimant`/`claimed-by` and `reporter`. `title`, `body` and `priority` (`low`, `normal`, `high`, `urgent`) shape the notification. The example notifies the assignee on assignment and not on creation.

Notifications are delivered in the app. E-mail goes out only through the tenant's own SMTP server, and only in an environment that allows real delivery (see [E-mail](#e-mail-settingsjson)); there is no platform mail server and no SMS provider yet. Without a server an e-mail or SMS delivery is recorded `SKIPPED` ("No EMAIL provider is configured"), never `SENT`, and `email.enabled` or `sms.enabled` makes `mozaik validate` warn (`notificationPolicy.email.noProvider`, `notificationPolicy.sms.noProvider`). To reach people on a messaging app, use a [chat policy](#chat-policies-chat) on an integration.

**Example file:** `src/notification-policy/policies/review-alerts.json`.

**Example schema:** [notificationPolicy-policies.schema.json](../../contracts/schema/definitions/notificationPolicy-policies.schema.json).

```json
{
  "key": "office.review-alerts",
  "enabled": true,
  "events": {
    "created": false,
    "assigned": true
  },
  "recipients": [
    "assignee"
  ],
  "priority": "normal"
}
```

## E-mail (`settings.json`)

The concept's `settings.json` holds `email`, read for every notification of the tenant:

- `smtp`: the tenant's SMTP server. `host` and `from` are required; `port` (default 587), `security` (`STARTTLS`, the default and required rather than opportunistic; `TLS` from the first byte, usually port 465; or `NONE` for an unauthenticated relay inside the tenant's network, which refuses a `username`), `fromName`, `replyTo`, and `username` with `passwordSecretRef`, the key of a declared [secret](secrets.md) holding the password. The server's certificate and name are always checked. Set the password on the tenant with `mozaik secret set <key>`; a send without it fails with the key and is retried.
- `enabled`: an in-app notification still unread after the platform's delay (10 minutes by default) is e-mailed to its recipient. With `smtp` set and `enabled` left out, follow-ups are on: set `enabled: false` to e-mail only when a process asks (`emailImmediately` on [`platform.notification.send`](bpmn-definitions.md#notifications-from-a-process)).
- `linkBaseUrl` (optional): the tenant's own `https://` workspace address, only when it serves its workspace under an address of its own. An e-mail ends with a link to the notification's route; links use the platform's workspace address unless this is set, and name the tenant (`?tenant=<id>`) so the workspace opens it for a person who belongs to several.

The message goes to the recipient's account e-mail address; a recipient without one is recorded `SKIPPED`. The subject is the notification title and the body its text, as plain text. A delivery is `SENT` once the SMTP server accepted it, which does not prove it reached the inbox.

Whether a message really leaves the platform is decided by the environment the tenant runs in, not by the package:

- `log` (the default): nothing is sent, whatever `smtp` says. The message is logged and its delivery recorded `SKIPPED` ("E-mail delivery is off in this environment").
- `capture`: every message goes to the environment's capture server (such as Mailpit, which shows it in a web page), without credentials and whatever `smtp` says; the tenant's `from`, `fromName` and `replyTo` are kept. Tenants without `smtp` are captured too, from a placeholder sender, so an e-mail feature can be built and tried end to end. The delivery is `SENT` once the capture server took it.
- `smtp`: the tenant's own server, as described above. Only an environment that sets this mode sends real mail.

Ask the platform operator which mode an environment runs.

**Example file:** `src/notification-policy/settings.json`.

```json
{
  "email": {
    "enabled": false,
    "linkBaseUrl": "https://app.example.org",
    "smtp": {
      "host": "smtp.example.org",
      "port": 587,
      "security": "STARTTLS",
      "from": "office@example.org",
      "fromName": "Office",
      "username": "office-mailer",
      "passwordSecretRef": "office.smtp-password"
    }
  }
}
```

Validation checks that `passwordSecretRef` names a declared secret (`notificationPolicy.email.smtp.secret.undeclared`). Never put the password itself in the package.

## Chat policies (`chat/`)

A chat policy connects a messaging channel to the [integration](integrations.md) APIs that carry the conversation. A task definition's `chat` block names the policy (`chat.policy`) and chooses `notify` (a message with a link to the task) or `answer` (the employee can complete the task by replying). Employees link their own messaging address to the `channel`; one address belongs to one user per channel.

- `profile`: `whatsapp` (reply buttons, lists, templates and a customer-service window) or `sms` (plain text).
- `inbound`: the inbound API, with a `TASK_REPLY` trigger on this channel, that receives replies.
- `send.text` (required), `send.interactive` and `send.template`: the outbound APIs that send plain text, buttons or lists, and an approved template.
- `template` (`name`, `language`) and `serviceWindowMinutes`: for WhatsApp, the approved template that announces a waiting task outside the service window, and how long after an employee's last message free-form messages may be sent.

**Example file:** `src/notification-policy/chat/whatsapp.json`.

**Example schema:** [notificationPolicy-chatPolicies.schema.json](../../contracts/schema/definitions/notificationPolicy-chatPolicies.schema.json).

```json
{
  "key": "office.whatsapp",
  "label": "WhatsApp",
  "channel": "whatsapp",
  "profile": "whatsapp",
  "inbound": "office.whatsapp-replies",
  "send": {
    "text": "office.whatsapp-text",
    "interactive": "office.whatsapp-interactive",
    "template": "office.whatsapp-template"
  },
  "template": {
    "name": "task_waiting",
    "language": "en"
  },
  "serviceWindowMinutes": 1440
}
```

Validation checks that the named APIs exist and fit the channel's profile, and warns when a task's outcomes cannot be shown as buttons or a list on that channel.

**Keep the boundary clear.** Notification is not assignment, escalation or workflow completion. A notice cannot grant access to its subject, and sending an alert does not prove a person has seen or acted on it. Task deadlines and reminders are configured on the task definition (`sla`), not here. A chat policy does not create the provider account or its credentials: the integration connection and its secrets must work on the tenant.

Full contract: [notificationPolicy schema](../../contracts/schema/modules/notification-policy.schema.json).

## Connects to

- [Task definitions](task-definitions.md) — `notificationPolicyKey` selects a task policy; `chat.policy` selects a chat policy.
- [Integrations](integrations.md) — `inbound` and `send.*` name inbound and outbound APIs.
- [Secrets](secrets.md) — `email.smtp.passwordSecretRef` names the SMTP password.
- [BPMN definitions](bpmn-definitions.md#notifications-from-a-process) — `platform.notification.create`/`send` notify a person or a group.
- [Module packages](module-packages.md) — tenant-wide: a standalone module cannot contain it.
