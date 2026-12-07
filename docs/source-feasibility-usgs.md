# Milestone 1 — Source feasibility: USGS

**Decision: proceed with USGS Earthquake GeoJSON feeds for the first implementation.** This is a deliberate alternative to the Ground News source named in the initial execution plan. The project direction selected USGS; record that change explicitly rather than treating it as the original plan.

## Scope and fit

USGS ComCat provides earthquake events, not editorial/news topics. The minimal subscription model should therefore represent a saved earthquake filter (for example, minimum magnitude plus optional geographic bounds/radius and event-time window). Matching is deterministic against event fields; no topic taxonomy or NLP is needed for the initial slice.

## Findings

- **Access:** USGS publishes public real-time GeoJSON feeds and an FDSN Event Web Service. The feeds are documented as programmatic interfaces. The catalog API is an HTTP GET service and supports GeoJSON.
- **Freshness:** USGS documents summary feeds for past hour/day/7 days/30 days as updated every minute. A feed's `metadata.generated` timestamp can be used to observe snapshot generation time. This is feed freshness, not a guarantee of end-to-end notification latency.
- **Record shape:** Summary feed response is a GeoJSON `FeatureCollection` with `metadata` and `features`. Each feature includes `id`, `properties`, and `geometry`. Relevant properties include magnitude (`mag`), place (`place`), origin time (`time`, epoch milliseconds), last update (`updated`, epoch milliseconds), event type, status, event URL, and detail URL. Geometry is a point with longitude, latitude, and depth.
- **Identifiers/deduplication:** Feature `id` is a source event identifier (also represented in the properties); use it as the source key for idempotent ingestion. USGS may update an event after first publication, so retain/update the event by ID and distinguish event updates from first-seen delivery policy.
- **Filtering:** The FDSN query API supports time, magnitude, geographic constraints, and GeoJSON output. This supports a small saved-filter model. The real-time summary feeds are efficient for recent events; use the query API where configurable filters or backfill are needed.
- **Use terms:** USGS data are U.S. government public-domain data; USGS requests source credit. Attribute the source in the app/docs. Recheck any third-party content/products linked from event details before redistributing them; this decision covers the USGS event feed data only.
- **Operational constraints:** API documentation recommends real-time GeoJSON feeds for automated applications that display earthquake information because they offer better performance/availability for that use. Query responses have a documented maximum of 20,000 events; avoid broad unbounded polling and use bounded time windows/feed endpoints. No service-level guarantee is assumed.

## Feasibility validation

Reviewed the official USGS GeoJSON summary-format documentation, event catalog API documentation, and developer resources. The published all-day GeoJSON endpoint was opened and returned a valid FeatureCollection with metadata and event features, including event IDs and expected properties. This verifies the documented payload shape and endpoint availability at inspection time; it is not a sustained uptime or latency test.

## Implementation recommendation

1. Start with a recent-event summary feed appropriate to the app's initial alert scope.
2. Normalize each feature into a source event keyed by USGS feature `id`; persist source timestamps and original event URL.
3. Define subscriptions as explicit filters over magnitude and, if required, geographic bounds/radius. Treat subscription matching as app-owned logic.
4. Poll conservatively, track feed generation/check time, and make ingestion idempotent. Handle updated events without accidentally duplicating first-seen notifications.
5. Credit “Data source: U.S. Geological Survey (USGS)” and document that event data/locations may be revised.

## Exit criteria

- [x] Viable source and ingestion interface selected.
- [x] Access, permitted use/attribution, freshness, record structure, identifiers, and topic-model fit assessed.
- [x] Source choice and rationale recorded, including the Ground News-to-USGS deviation.
- [x] Limitations and implementation direction documented.

## References

- [USGS GeoJSON Summary Format](https://earthquake.usgs.gov/earthquakes/feed/v1.0/geojson.php)
- [USGS Earthquake Catalog API documentation](https://earthquake.usgs.gov/fdsnws/event/1/)
- [USGS Developer Resources & Software](https://earthquake.usgs.gov/data/software/)
- [USGS GeoJSON Detail Format](https://earthquake.usgs.gov/earthquakes/feed/v1.0/geojson_detail.php)
