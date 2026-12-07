# 0019 — Milestone 4: USGS ingestion and matching

## Verbatim conversation transcript

### User

```text
so M3 is done afaik.. lest execute M4 from the execution plan
```

### Assistant

```text
Let's take M4 as a distinct, reviewable milestone: **Ingestion and matching**.

According to the execution plan, the objective is to get from a source item to a persisted topic, match it against enabled subscriptions, and create channel-specific delivery work — without actually sending notifications.

The exit criterion is deliberately narrow:

> A topic can be ingested, persisted, and matched to a subscription without sending a notification.

I'll preserve the existing M1–M3 work and commit history. I'll also keep the implementation small: no delivery implementation yet, no unnecessary general-purpose event framework.
```

## Relevant tool activity

- Read the project task brief, execution plan, and repository guidance.
- Inspected the current `main` head and the M3 application foundation, migrations, subscription handlers, and existing tests.
- Confirmed the repository was at commit `e21570f5d1e3cc3a58ecaab83b43ac6deba7afcb` before the M4 changes.
- Implemented the USGS GeoJSON adapter, normalized event model, migration 3 persistence, deduplication, subscription matching, and pending email delivery work.
- Added tests for adapter behavior, matching, migration, persistence, deduplication, and delivery-job creation.
- Ran `gofmt`; verified Go package/test compilation using a temporary local stub for the unavailable SQLite driver; ran all non-database tests successfully.
- Executed a separate SQLite schema/migration and uniqueness smoke check using Python's built-in SQLite engine; it passed.
- The Go SQLite-backed tests were not executed because the actual `modernc.org/sqlite` dependency was not cached and external network resolution was unavailable.

## Change summary

M4 adds an explicit ingestion/matching path without sending notifications. Source revisions update stored event data but do not generate a second alert. Continent matching currently uses documented coarse coordinate regions and remains an MVP limitation.

### Assistant

```text
M4 is implemented and committed to `main`. The code now includes the USGS all-day GeoJSON adapter, normalized earthquake persistence, source-event deduplication and revision handling, enabled-subscription matching, and pending email delivery jobs. No notifications are sent.

Validation completed: `gofmt`; Go package and test compilation; all non-database Go tests; and a Python SQLite smoke check for migration 3 and the event/job uniqueness constraints. The Go SQLite-backed integration tests could not be executed because `modernc.org/sqlite` was not cached and external network resolution was unavailable. Run `cd src && go test ./...` in an environment with dependencies available to complete that check.

The main MVP trade-off is approximate continent matching using coarse coordinate regions. Polling/scheduling, an operator trigger, Slack, and actual delivery remain for later milestones.
```
