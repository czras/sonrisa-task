# Alert subscription configuration

## Decision

For the initial implementation, an alert subscription is a saved filter over USGS earthquake events. The configuration is intentionally small and uses predefined choices rather than arbitrary geographic boundaries or user-entered magnitude values.

Each subscription selects:

- One geography
- One minimum-magnitude threshold

An event matches when it meets **both** the selected geography and the selected magnitude threshold.

## Geography options

- **Worldwide** — no geographic restriction.
- **Africa**
- **Asia**
- **Europe**
- **North America**
- **South America**
- **Oceania**
- **Antarctica**

For a continent selection, determine the event’s geography from its latitude and longitude. The application owns the continent-boundary mapping; USGS event `place` text is not used as the authoritative geography.

The continent list is a product-level simplification. Events near continent boundaries, on islands, or in regions with ambiguous geographic classification may require an explicit mapping rule.

## Magnitude thresholds

The user selects one minimum magnitude:

| Option | Meaning |
|---|---|
| M3.0+ | Magnitude greater than or equal to 3.0 |
| M4.5+ | Magnitude greater than or equal to 4.5 |
| M6.0+ | Magnitude greater than or equal to 6.0 |

Thresholds are inclusive. They are minimums, not exclusive bands: for example, an M6.5 event satisfies all three thresholds.

If an event has no usable magnitude, it does not match a magnitude-based subscription.

## Matching semantics

A subscription matches an event if:

1. The event’s coordinates fall within the selected geography, or the geography is Worldwide; and
2. The event’s magnitude is greater than or equal to the selected threshold.

The initial model does not include custom polygons, radius searches, depth filters, event-type filters, or configurable time windows.

## Source and event identity

Subscriptions are matched against normalized USGS earthquake events. Use the USGS event ID as the source identifier for deduplication; event updates should not be treated as new events solely because their properties changed.

The selected source and its feasibility assessment are documented in [0005 — USGS feasibility](0005-usgs-feasibility.md).

## Rationale and trade-offs

This configuration is small enough to implement and demonstrate within the available time. Predefined thresholds and continent-level geography avoid building a general-purpose filter editor.

The trade-off is reduced precision and flexibility. Continent-level matching depends on an application-maintained geographic mapping, and users cannot define custom regions or magnitude values in the initial version.

## Milestone 1 outcome

Together with the USGS feasibility assessment, this configuration completes Milestone 1’s source-feasibility exit criteria: a viable source and ingestion method are selected, the minimal subscription model is supported, and the source choice and limitations are documented.

The next milestone is **Milestone 2 — Confirm design and implementation choices**.
