# Milestone 4 — USGS ingestion and subscription matching

## Outcome

Implemented a programmatic USGS ingestion path that fetches the all-day GeoJSON feed, normalizes its earthquake features, persists events, matches newly observed events against enabled subscriptions, and creates pending email delivery work. Ingestion does not send notifications.

The implementation is intentionally callable rather than scheduled: polling cadence, an operator trigger, and delivery are left to later milestones.

## Source adapter and normalization

- Default endpoint: USGS all-day GeoJSON summary feed.
- The adapter accepts an injectable HTTP client and feed URL for deterministic tests.
- Requests use the caller's context; the default HTTP client has a 15-second timeout.
- Responses must be HTTP 200 and no larger than 10 MiB.
- Each feature is normalized using its USGS `id`, `properties.mag`, `place`, `time`, `updated`, `url`, and point coordinates.
- A missing magnitude remains null and cannot satisfy a magnitude threshold.
- Missing IDs, invalid timestamps, invalid coordinates, malformed geometry, and non-finite numeric values reject the feed rather than silently accepting a partial batch.

## Persistence and deduplication

Migration 3 adds:

- `earthquake_events`, uniquely keyed by (`source`, `source_id`), retaining source timestamps, magnitude, place, coordinates, depth, and event URL.
- `delivery_jobs`, uniquely keyed by subscription, event, and channel, with recipient and pending/sent/failed status.

For the USGS adapter, `source` is `usgs` and `source_id` is the feature ID.

- First observation inserts the event and evaluates subscriptions.
- A later source revision updates the stored event only when its USGS `updated` timestamp is newer. It does not create another alert.
- An identical or older repeat is ignored.
- The database uniqueness constraints provide a second line of defense against duplicate source events and duplicate channel work.

## Matching semantics

A subscription matches when it is enabled, has a usable event magnitude, the magnitude is greater than or equal to its inclusive minimum, and its geography matches.

- `worldwide` accepts any valid event coordinates.
- Continent subscriptions use the application-owned `continentForCoordinates` classifier, not USGS `place` text.
- The first implementation uses deliberately coarse coordinate bounding regions with deterministic precedence. This is an MVP approximation, not a cartographic boundary dataset; ocean, island, and continent-border cases can be misclassified. Unknown points match Worldwide only.
- Each matching subscription with a non-empty recipient email creates one pending `email` delivery job. No network delivery occurs.

The `channel` column is not constrained to email so the next milestone can add Slack work through the same queue shape. Slack subscription configuration and delivery are not implemented in M4.

## Validation performed

- Go formatting applied to changed Go files.
- Go package and test compilation checked with `go test -run '^$'` using a temporary local SQLite-driver stub because the environment could not resolve external hosts and the existing `modernc.org/sqlite` module was not cached.
- Executed the non-database tests successfully: USGS response normalization, HTTP error handling, malformed feature rejection, feed-size limit, representative continent classification, and magnitude/geography matching.
- Added SQLite-backed tests for migration 3, event persistence, source-revision handling, idempotency, subscription filtering, and pending email work. These tests compile but could not be executed in this environment without the actual SQLite driver.
- Independently executed the migration SQL and uniqueness constraints with Python's built-in SQLite engine; the schema/migration and duplicate-key smoke check passed.

## Known limitations and next step

- No scheduler, background worker, admin trigger, retry policy, or notification sending yet.
- Only email delivery work is queued; Slack is the next milestone.
- Geography classification is approximate and should be treated as an explicit MVP trade-off.
- A malformed feature currently fails the complete feed batch; no partial-ingestion/error quarantine is implemented.

**Exit criterion:** the code path now supports ingesting, persisting, and matching a USGS event to an enabled subscription while recording pending delivery work without sending a notification. The Go SQLite-backed integration tests remain pending execution in an environment with the declared Go dependency available.
