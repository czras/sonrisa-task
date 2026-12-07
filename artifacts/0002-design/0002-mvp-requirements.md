# MVP and Requirements

## Goal

Ingest live news topics and deliver alerts when a topic matches a user’s configured subscriptions.

## User journeys

### Sign in
- Users sign in with Google or Facebook.
- The application maintains its own user accounts and authorization.
- Users can access only their own subscriptions and channel configuration.

### Configure subscriptions
- A user can subscribe to one or more topics.
- A user can enable, disable, or remove a subscription.
- Topic selection is the only matching criterion. Geography is represented by the topic itself where applicable.

### Receive alerts
- The service periodically ingests topics from the selected source.
- New topics are matched against enabled subscriptions.
- Matching alerts are delivered through email or Slack.
- The system records delivery outcomes and avoids duplicate deliveries.

### Administration
- An administrator can inspect recent ingestion and delivery activity.
- Administrative access is restricted to authorized administrators.

## Functional requirements

- **FR-001:** Support Google and Facebook sign-in.
- **FR-002:** Maintain application-owned user records and authorization.
- **FR-003:** Allow users to create, view, enable, disable, and remove topic subscriptions.
- **FR-004:** Ingest topics periodically through a replaceable source adapter.
- **FR-005:** Normalize and deduplicate ingested topics.
- **FR-006:** Match topics against enabled user subscriptions.
- **FR-007:** Allow a subscription to deliver through email, Slack, or both.
- **FR-008:** Deliver alerts through SMTP email and/or Slack incoming webhooks, according to the subscription’s configured channels.
- **FR-009:** Use a shared minimal interface for delivery channels.
- **FR-010:** Record ingestion and delivery outcomes.
- **FR-011:** Prevent duplicate delivery for the same topic, subscription, and channel.
- **FR-012:** Ensure one delivery failure does not block delivery through another configured channel.
- **FR-013:** Provide a minimal administrative view of ingestion and delivery activity.

## Non-functional requirements

- **NFR-001:** Use SQLite for persistence.
- **NFR-002:** Separate persistence from ingestion, matching, and delivery logic.
- **NFR-003:** Use appropriate uniqueness constraints and indexes for deduplication.
- **NFR-004:** Apply timeouts to external calls and avoid holding database transactions during network operations.
- **NFR-005:** Keep implementation and local setup straightforward; do not introduce infrastructure without a demonstrated need.
- **NFR-006:** Do not expose secrets in logs or administrative output.

## Acceptance criteria

The MVP is demonstrable when:

1. A user can sign in with Google or Facebook.
2. The user can subscribe to a topic and configure **email, Slack, or both** as delivery channels.
3. The service ingests a live topic from the selected source.
4. A matching topic triggers delivery through every channel configured for that subscription.
5. Ingestion and delivery outcomes are recorded per channel.
6. Reprocessing a topic does not create duplicate deliveries to the same channel.
7. A failed delivery through one channel does not block delivery through another configured channel.
8. Users cannot access other users’ subscriptions.
9. An administrator can inspect recent activity.
10. The repository includes local setup instructions and evidence of the end-to-end flow.

## Deferred until source feasibility is confirmed

- Exact topic fields and identifiers.
- How topic subscriptions are selected and represented.
- Polling interval and expected freshness.
- Whether updates to an existing topic trigger another alert.
