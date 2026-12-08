---
title: "Business calendars"
description: "A business calendar describes working weekdays, daily time intervals, holidays and timezone."
---

**Concept key:** `businessCalendars`. **Source:** a directory selected by `definitions.businessCalendars`.

A business calendar describes working weekdays, daily time intervals, holidays and timezone. Use it when a task deadline should count business time rather than elapsed time: a task definition's `sla.businessCalendarKey` names the calendar, and the deadline, warning and escalation times are then counted in working minutes.

The example represents weekday office hours in Zurich. Timezone and holiday dates need to reflect the actual installation.

**Example file:** `src/business-calendars/example.json`.

**Example schema:** [businessCalendars-calendars.schema.json](../../contracts/schema/definitions/businessCalendars-calendars.schema.json).

```json
{
  "key": "office.working-hours",
  "timezone": "Europe/Zurich",
  "workDays": [
    "MONDAY",
    "TUESDAY",
    "WEDNESDAY",
    "THURSDAY",
    "FRIDAY"
  ],
  "hours": [
    {
      "start": "08:00",
      "end": "17:00"
    }
  ],
  "holidays": [
    "2027-01-01"
  ]
}
```

## Fields

- `key`: the identity a task definition's `sla.businessCalendarKey` references.
- `timezone`: IANA zone in which working hours are counted; without it the task SLA's own `timezone` applies.
- `workDays`: weekday names (`MONDAY` … `SUNDAY`); omitted or empty means Monday to Friday.
- `hours`: the working interval of a day as `start`/`end` (`HH:mm`); only the first interval is used, so a lunch break cannot be modelled. Without it the day runs 08:00 to 17:00, and an end not after the start falls back to that default.
- `holidays`: dates (`YYYY-MM-DD`) that are not working days.

**Keep the boundary clear.** A calendar does not change schedules, case service levels or other timeouts: only task deadlines that name it use it. Case service-level durations on a case type are elapsed-time budgets; a seven-day interval is not the same as the next working Monday. A schedule's `DAILY` or `CRON` trigger fires on every day it matches, holidays included. Validation refuses a `businessCalendarKey` that names no calendar of the package (`taskDefinitions.sla.businessCalendar.missing`).

Full contract: [businessCalendars schema](../../contracts/schema/modules/business-calendars.schema.json).

## Connects to

- [Task definitions](task-definitions.md) — `sla.businessCalendarKey` selects the calendar used for a task's deadline, warning and escalation.
- [Schedules](schedules.md) — schedule triggers do not use business calendars; keep the two apart.
- [Case types](case-types.md) — case `serviceLevels` are elapsed-time budgets, not calendar-based.
