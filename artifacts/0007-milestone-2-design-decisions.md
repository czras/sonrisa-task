# Milestone 2 — Design and implementation decisions

## Context and time constraint

The task brief is intentionally vague. At the time of this decision, approximately 1 hour 41 minutes remained before the 14:00 CET cutoff. The user clarified that no application source code or framework decisions existed, and confirmed Google and Facebook as social login providers and SQLite as persistence. The priority is a simple, demonstrable vertical slice; avoid corner-case work and document shortcomings.

## Decisions

- **Source:** USGS earthquake GeoJSON, as established in the Milestone 1 artifacts.
- **Internal topic:** A normalized earthquake event derived from a USGS feature. Retain the USGS event ID as the stable source identity; keep source timestamps, magnitude, coordinates, depth, event URL, and source attribution where available.
- **Subscription:** One predefined geography (Worldwide or one of the seven continents) and one minimum magnitude (M3.0+, M4.5+, or M6.0+).
- **Matching:** A subscription matches when both its geography and inclusive minimum magnitude match. Worldwide imposes no geographic restriction. Missing/unusable magnitude does not match. Geography is determined from coordinates, not USGS `place` text.
- **Authentication:** Google and Facebook social login. The application owns its user record and subscription ownership; provider identity is used to sign in.
- **Persistence:** SQLite.
- **Schema/migrations:** Keep the initial schema small and use a simple versioned migration mechanism only as needed for safe local setup. Avoid adopting a migration framework unless it is effectively free in the chosen stack.
- **Framework:** No framework or source code is pre-existing. Select the simplest stack that supports a local web application, social login, SQLite, and the required end-to-end demonstration. Record the concrete choice when implementation begins; do not spend time on framework comparison.
- **Delivery:** Implement the shortest working path first, with one channel before the second; preserve separate per-channel outcomes and add the other channel if time permits.
- **Scope discipline:** Prefer a working vertical slice over comprehensive handling. Do not build generalized abstractions, sophisticated retries, custom filter editors, or elaborate administration before the core flow works.

## Proposed vertical slice

1. User signs in through Google or Facebook.
2. User creates a subscription using the fixed geography and magnitude options.
3. The application ingests a USGS event and normalizes/persists it.
4. The application matches the event against enabled subscriptions.
5. The application records and attempts a notification through the first implemented channel.
6. Demonstrate the matching and recorded outcome; add the second channel next.

## Deliberate shortcomings / deferred work

- No custom geographic polygons, radius, depth, event-type, or time-window filters.
- Continent boundaries and ambiguous island/boundary cases may be approximate or handled by a simple fixed dataset; document the selected implementation.
- No guarantee of real-time notification; polling freshness is bounded by the chosen feed and polling interval.
- Event revisions do not automatically imply a second notification unless explicitly implemented.
- No elaborate retry/backoff, queue, distributed processing, or high-availability design.
- Authentication provider setup and secrets remain local configuration; production-grade account linking, provider failure handling, and security hardening are out of scope unless required for the demonstrable path.
- Admin view, if time permits, is minimal and operationally focused.
- Any unimplemented delivery channel or requirement must be identified plainly; do not imply it was tested or completed.

## Rationale

The source and subscription contract are already documented and sufficiently narrow. The remaining choices intentionally minimize implementation overhead under the time constraint. The task evaluates the decision-making and validation process as well as the code, so trade-offs and evidence will be recorded rather than hidden.

## Exit status

The core design decisions are settled sufficiently to begin implementation. The exact framework and concrete schema will be selected/recorded as part of the application-foundation work, based on the fastest suitable implementation path; they are not blockers to the source, subscription, identity-provider, or persistence decisions.
