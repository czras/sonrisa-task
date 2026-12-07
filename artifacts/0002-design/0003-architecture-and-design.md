# Architecture and Design

## Design goals

- Deliver a working path from live topic ingestion to user alert delivery.
- Keep source ingestion and delivery channels replaceable.
- Keep the implementation small and straightforward to run locally.
- Persist enough state to support deduplication and inspectable delivery outcomes.
- Avoid introducing infrastructure or abstractions that the MVP does not need.

## High-level flow

```text
News source
    |
    v
Source adapter
    |
    v
Normalize and persist topics
    |
    v
Match topics to enabled subscriptions
    |
    v
Create per-channel delivery records
    |
    +------> SMTP email adapter
    |
    +------> Slack webhook adapter
```

## Components

### Source adapter

Responsibilities:

- Retrieve topics from the selected news source.
- Translate source-specific records into the internal topic representation.
- Expose source identifiers and timestamps where available.
- Report ingestion failures without terminating the application.

Ground News is the preferred initial source, subject to the feasibility check. The adapter must use a supported feed or API; scraping and undocumented private endpoints are out of scope.

### Topic processing

Responsibilities:

- Normalize incoming topics.
- Persist topics and prevent duplicate ingestion.
- Identify topics that are new to the application.
- Pass eligible topics to subscription matching.

The MVP treats source-provided topics as event candidates. It does not independently cluster articles or calculate event importance.

### Subscription matching

Responsibilities:

- Load enabled subscriptions relevant to the topic.
- Match using topic identity or the source-supported topic representation.
- Create delivery work for each configured channel: email, Slack, or both.
- Prevent duplicate delivery work for the same topic, subscription, and channel.

The exact topic identifier and matching semantics depend on the source feasibility result.

### Delivery channels

A minimal delivery interface separates channel selection and matching from channel-specific behavior.

Initial implementations:

- **Email:** SMTP.
- **Slack:** incoming webhook.

Each delivery is tracked independently. A failure in one channel must not prevent another configured channel from being attempted.

### Identity and authorization

- Google and Facebook provide social sign-in.
- The application maintains its own user records and authorization.
- User-owned subscriptions and channel configuration are access-controlled.
- Administrative access is separately restricted.

### Administration

A minimal administrative view exposes operational information needed for the demonstration:

- Recent ingestion activity and errors.
- Ingested topics.
- Subscriptions.
- Recent delivery attempts and outcomes.

## Persistence

SQLite is the initial database.

The schema is expected to represent:

- Users.
- Subscriptions and their selected channels.
- Normalized topics and source identifiers.
- Delivery records and outcomes.
- Minimal operational status, if needed.

Use uniqueness constraints to enforce source-topic and delivery deduplication. Use indexes for common lookups, such as enabled subscriptions and pending or recent deliveries.

Database access should be isolated from business logic. Network calls must not occur while a database transaction is held open.

## Processing and failure behavior

- Polling is used for source ingestion; real-time delivery is not guaranteed.
- External calls use bounded timeouts.
- Ingestion failures are recorded and the next polling cycle can proceed.
- Each channel delivery has its own outcome.
- Failed deliveries are recorded independently from successful deliveries.
- Retry behavior should be bounded and documented; retries must not create duplicate successful deliveries.
- Processing should be bounded so a slow external call does not indefinitely block unrelated work.

## Configuration and secrets

Runtime configuration includes:

- Source/feed settings.
- Google and Facebook OAuth credentials.
- SMTP settings.
- Slack webhook configuration.
- Application and database settings.

Secrets must be supplied through local environment/configuration mechanisms and must not be committed to the repository, logged, or exposed in the administrative view.

## Decisions deferred

The following depend on source feasibility and implementation choices:

- Ground News feed/API and its supported fields.
- Internal topic schema and stable source identifier.
- Topic subscription selection and matching behavior.
- Polling interval and freshness expectation.
- Whether updates to existing source topics trigger new alerts.
- Exact retry policy.
- OAuth/OIDC implementation and provider configuration.
