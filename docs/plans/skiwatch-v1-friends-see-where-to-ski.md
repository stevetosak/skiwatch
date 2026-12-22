---
title: "skiwatch v1: friends see where to ski"
description: "The first version of skiwatch: a scheduled task reports on three resorts twice a day, a page shows the latest report and what changed, and subscribers get an email when it matters."
type: plan
status: active
topics: [ski, reports, email]
---

A Claude scheduled task runs twice a day, gathers the news of the resorts and
writes a structured report. It posts the report to the API with its own token.
The API checks it, stores it, and compares it with the one before. When a
resort's status changed, or the resort picked for a day of the trip, each
subscriber gets a short email with the changes, the headline and a link.

The page shows the latest report, with what changed since the previous one at
the top. Anyone with the link can open it, and search engines do not list it.
When no good report arrived for 14 hours, the page says that the data is old,
and an alert goes out. After the trip the watch closes itself: the page stays
with a note, and the emails and the alert stop.

A trip is one watch in the database. If v1 works, people create watches for
their own resorts, so a watch, a reporter and a report are concepts from the
start, not constants.

## What was understood

- The service is one to keep. The first trip is the test, not the end.
- The page matters before the email: it is useful alone, and the email is not.
- The report is data, not text. The service never interprets prose.
- The code is written part by part, each part with a finish line of its own.

## Decisions

The stack is [ADR 0001](../adr/0001-a-go-service-that-renders-its-own-pages.md),
and the way a report arrives is
[ADR 0002](../adr/0002-the-reporter-posts-structured-reports.md). The rest:

- Reports are stored whole, as `jsonb`, with one row per watch and run. A run
  sent twice is stored once.
- Addresses: `/w/<slug>` is a watch's page, and
  `POST /api/watches/<slug>/reports` takes its reports.
- The page shows the latest report only; a list of older ones waits for a
  reason.
- Subscribing asks for a confirmation through a signed link, so an unconfirmed
  address is never stored. Unsubscribing deletes the address.
- Emails go into a table first and are sent by a loop that tries again, so a
  mail server that is down delays an email and loses none.
- The text is in English.

## Part 1 — The page, before the end of December 2026

**Done when:** the scheduled task has posted two reports in a row to the live
service without help, and the page shows the second one and what changed, at
1280 and 390 px wide.

- [x] Store: the tables for watches, reporters and reports.
- [x] Process: the endpoint that checks a report and its reporter's token,
      stores it, and answers 201, 200 for a run it has, 401, 422 with the
      fault, or 409 after the trip.
- [x] Process: the comparison of two reports, as a list of changes.
- [x] Display: the watch's page with the latest report, its changes, the note
      for old data and the note after the trip.
- [x] Deploy: the image, the route, the database and the Secrets on the cluster.
- [ ] Send: the scheduled task's prompt and its cloud environment, with the
      reporter's token. The draft of the prompt is
      [reporter-prompt.md](../reporter-prompt.md). With the first watch, check
      that its `skiwatch_last_report_timestamp_seconds` shows in Prometheus: the
      alert has had no live series to read yet.
- [x] The time of the last good report as a metric, and its alert, which belongs
      to the cluster (`SkiwatchReportMissing`).

## Part 2 — The email

**Done when:** an outside address subscribes on the live page, confirms, gets
one email for one real change, and is gone from the database after it
unsubscribes.

- [ ] Store: the tables for subscribers and queued emails.
- [ ] Subscribe: the form with its rate limit, the confirmation link and the
      unsubscribe link.
- [ ] Send: the queue filled by a report's changes, and the loop that sends it.
- [ ] The service's own mail account and its password on the cluster.
