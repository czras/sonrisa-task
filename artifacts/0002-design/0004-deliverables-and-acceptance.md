# Deliverables and Acceptance

## Repository deliverables

The repository must contain:

- Working application source under `src/`.
- Design and implementation artifacts under `artifacts/`.
- Session records under `sessions/`, following the repository’s session-record conventions.
- A README with prerequisites, configuration, setup, and run instructions.
- A sample environment configuration file containing placeholders only, never real secrets.
- Tests for core matching, persistence, deduplication, and delivery behavior.
- Evidence of a successful end-to-end demonstration.

## Required implementation capabilities

The completed MVP must demonstrate:

1. Google or Facebook sign-in, with application-owned user records and authorization.
2. Topic subscription management.
3. Ingestion of live topics from the selected source.
4. Matching of ingested topics to enabled subscriptions.
5. Delivery through email, Slack, or both, as configured.
6. Independent recording of each channel’s delivery outcome.
7. Duplicate prevention for repeated ingestion and delivery processing.
8. A minimal administrative view of recent ingestion and delivery activity.

## Demonstration evidence

Provide concise evidence that covers:

- The source feasibility result and the selected ingestion method.
- A topic being ingested and persisted.
- A subscription matching that topic.
- Email and Slack delivery configured independently and together.
- Delivery outcomes, including the behavior when one channel fails.
- Duplicate prevention when the same topic is processed again.
- User-level access control for subscriptions.
- The administrative activity view.

Evidence may include test output, screenshots, logs with secrets removed, or a short recorded walkthrough. Prefer evidence that is reproducible from the repository.

## Acceptance

The MVP is accepted when:

- The application can be configured and run locally using the documented instructions.
- The required capabilities above can be demonstrated end to end.
- Tests cover the core matching, persistence, deduplication, and channel-isolation behavior.
- The repository contains no committed credentials or live secrets.
- The design decisions, implementation milestones, and relevant AI-assisted work are documented in the required artifacts and session records.

## Known limitations to document

Document any limitation discovered during implementation, especially:

- Source access, feed/API availability, or freshness constraints.
- Any unsupported topic metadata or subscription matching behavior.
- Delivery retry limitations.
- OAuth provider setup requirements.
- Any demonstration step that requires manual configuration or external credentials.
