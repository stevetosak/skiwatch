---
title: "ADR 0001: a Go service that renders its own pages"
description: "Why skiwatch is one Go service with templ and htmx on PostgreSQL, and when React becomes the better choice."
type: adr
status: accepted
date: 2026-12-21
topics: [go, front-end, database]
---

## Context

The first version of skiwatch has one page that people read and one form that
they fill in. The page changes twice a day, when a report arrives. Later
versions let people create their own watches, which asks for richer screens.

## Decision

One Go service holds the API and the pages. The pages are server-rendered with
templ and htmx, new on each load. PostgreSQL is database first: goose
migrations in plain SQL, embedded in the binary, and jet for the queries, both
called as libraries.

React with the design system was the other choice. It pays off with screens that
keep state in the browser, such as a form to build a watch, and the first
version has none. The API stays separate from the pages, so a React front end
can come later without a change to it.

## Consequences

There is one image, one deployment and no JavaScript build. When the screens to
create a watch are designed, this decision is read again.
