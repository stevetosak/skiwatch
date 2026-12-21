---
title: "ADR 0002: the reporter posts structured reports"
description: "Why a Claude scheduled task posts JSON to the API with a token of its own, why the API and not the task decides that something changed, and how a missing report is noticed."
type: adr
status: accepted
date: 2026-12-21
topics: [api, reports]
---

## Context

A Claude scheduled task gathers the news of the resorts twice a day. Its answer
was chat text. The service has to show it, compare it with the one before and
tell the subscribers what changed.

## Decision

The task posts each report as JSON straight to the API. The API checks it
against a schema and refuses a bad one with status 422 and the fault, so the
task repairs it in the same run. A cloud folder between the two was the other
choice; it hides from the task whether its report was good, and it is one more
system to keep.

Each reporter has a token of its own. The database holds only the token's hash,
and a token can be revoked without touching another reporter. The task's cloud
environment adds the token to the request, so it is never in the prompt.

The API decides that something changed, by comparing two reports: the status of
each resort, and the resort picked for each day of the trip. The task writes
each report without seeing the last one, so its own judgement could announce the
same news twice, and it cannot be tested. A resort whose status is unknown has
missing data, which is not a change.

The service watches for a report that did not arrive, because a task that never
ran cannot say so. After 14 hours without a good report the page says that the
data is old, and an alert goes out. The runs are 12 hours apart, so that is one
missed run and two hours. Running the task again by hand replaces the report.

## Consequences

News outside the compared fields, such as a snow wave in the forecast, is on the
page but sends no email.
