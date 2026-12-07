# USGS Earthquake Alerting Source

## Decision

Use the USGS earthquake data feed as the application's initial alerting source.

## Rationale

- USGS earthquake feeds cover earthquakes worldwide, making geography a useful subscription-filtering property.
- The data is suitable for demonstrating event ingestion, geographic filtering, deduplication, and alert delivery.
- USGS attribution is acceptable for this task.
- The source's public-domain status in the United States, together with a documented jurisdictional caveat, is acceptable for this interview assignment.

## Scope and assumptions

- The application will use a worldwide USGS earthquake feed.
- Geographic filtering will be part of the subscription model.
- USGS will be attributed, with a link to the source event where available.
- The implementation will document that the public-domain basis is grounded in US law and that treatment of government works may differ outside the United States.
- This is an interview-task implementation, not a claim of universal legal clearance or production legal review.

## Implementation notes

- Keep USGS-specific fetching and normalization behind a source adapter.
- Treat polling and event deduplication as adapter responsibilities.
- Use live USGS events for the live-source demonstration.
- Any generated demo events must be clearly labeled as test fixtures and must not be presented as real earthquake alerts.

## Decision status

Accepted as the initial alerting source.
