# Scope and Assumptions

## Purpose

Define the MVP boundary for a service that monitors live news topics and sends configurable alerts through email and Slack.

The implementation should demonstrate a complete path from source ingestion to rule evaluation and channel delivery, while keeping source and delivery integrations replaceable.

## Product scope

The MVP will:

1. Ingest live news topics from a news source.
2. Normalize and persist ingested topics.
3. Evaluate topics against user-configured alert rules.
4. Deliver matching alerts through email and Slack.
5. Provide social sign-in and a minimal administrative view for inspecting configuration and activity.

## Source and event assumptions

- Ground News is the preferred initial source because it groups coverage of events across publishers and presents multiple perspectives.
- Ground News is a candidate integration, not yet a confirmed dependency. A feasibility spike must verify feed/API availability, format, freshness, access conditions, and permitted use.
- A third-party OpenRSS feed has been identified as a possible route to Ground News topics. It is not an official Ground News API and must be treated as an external dependency requiring validation.
- The MVP will not scrape Ground News pages or depend on undocumented private endpoints.
- The source adapter will be isolated behind a provider interface so another feed or API can be added if the candidate source is unsuitable.
- A source-provided topic is treated as an event candidate. The MVP does not independently cluster raw articles into events.
- The service ingests, normalizes, and deduplicates topic records, then evaluates them against alert rules.

## Alerting assumptions

- “Important” is not a universal or implicit property of a topic. It will be represented by explicit, configurable alert criteria.
- Initial criteria may include topic/category, geography, and source-provided coverage indicators, depending on what the selected feed actually exposes.
- Ground News’s presentation of multiple perspectives is useful context, but is not itself a guarantee that a topic is important or objectively balanced.
- The MVP focuses on matching and delivery, not on inventing an independent news-importance or political-balance scoring system.

## Identity and users

- The application has its own identity and authorization model, separate from Ground News.
- Initial social sign-in providers are Google and Facebook, subject to confirming the required OAuth/OIDC configuration and provider policies.
- Offering the same providers as Ground News, or a subset of them, is a product preference; it does not imply shared accounts or access to Ground News identity data.
- No local password-management flow is included in the MVP.
- The application owns its user records and authorization decisions. A social provider establishes identity but does not determine access to application resources.
- Authorization must prevent users from accessing or changing other users’ alert rules.
- The administrative view is limited to operational needs, such as inspecting users/configuration and recent ingestion or delivery activity.

## Persistence

- SQLite is the initial persistence layer.
- Persistence access is separated from ingestion, rule evaluation, and channel delivery.
- The schema should support users, alert rules, normalized topics/events, delivery attempts, and operational status.
- The implementation should use appropriate constraints and indexes, and avoid holding database transactions open during network calls.
- A database migration approach should be used even if the initial schema is small.

## Delivery channels

- Email is implemented through SMTP.
- Slack is implemented through Slack incoming webhooks.
- Both channels use a minimal shared delivery interface, allowing additional channel implementations without rewriting rule evaluation.
- Channel-specific configuration and secrets must not be stored or displayed as ordinary plaintext application data.
- Delivery failures should be recorded and handled without blocking ingestion or other channel deliveries.

## Performance and reliability

- No explicit scale target is assumed for the MVP.
- The implementation should nevertheless use sensible polling intervals, deduplication, bounded processing, database indexes, and timeouts for external calls.
- No premature optimization, distributed infrastructure, or high-scale architecture is required.
- The system should avoid obvious bottlenecks, such as serially waiting for every delivery before continuing ingestion.

## Explicitly out of scope

- Independent clustering of raw news articles into events.
- A custom news-importance or political-bias model.
- Guaranteed real-time delivery; polling-based freshness is acceptable for the MVP.
- Multiple production-grade news-source integrations.
- A general-purpose plugin framework for channels.
- High-availability, multi-region, or large-scale deployment infrastructure.
- Advanced analytics or a polished end-user dashboard.

## Open questions to resolve during implementation

- Is the candidate Ground News feed accessible and suitable for automated ingestion?
- What stable identifiers, timestamps, topic labels, coverage metadata, and links does it provide?
- What alert criteria can be supported by the actual source data?
- What Google and Facebook OAuth/OIDC configuration is required for the demonstration?
- What minimal administrative actions are necessary to demonstrate and operate the MVP?
