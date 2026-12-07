# Session transcript

## User

lets execute milestone 2 of the execution plan (check project docs for it, and also AGENTS.md for rules thos are deliberately lso in the project source so have them accessible for you)

## Assistant

### Milestone 2 — Confirm design and implementation choices

The execution plan defines this milestone as the point where we turn the source-feasibility findings into an implementation-ready design.

The five decisions to finalize are:

1. Internal topic representation, based on the source findings.
2. Topic subscription and matching semantics.
3. Application framework and Google/Facebook authentication approach.
4. Minimal SQLite schema and migration approach.
5. Material decisions and trade-offs, recorded in the repository.

The exit criterion is that we can begin implementation without unresolved assumptions affecting the core structure.

I'll keep this milestone focused on design, not prematurely start building the application. I'll also follow AGENTS.md: preserve existing session records, create the next numbered session, keep deliverables in artifacts/, maintain the indexes, and include the relevant artifacts and session record in the milestone commit.

## User

there is no prior source code exists  and nothing is decided there.. we will use Google and Facebook as social login providers and SQLite as persistence backend.. that is all we have right now

we are in a time contraint only 1h41m left until 2PM CET so simplify as much as possible.. no corner case handling just deliver eas much vertically as possible and document the shortcomings

## Assistant

## Milestone 2 — Decisions

Given the 1h41m remaining, I agree: we should optimize for a demonstrable vertical slice and explicitly document what we leave out.

The decisions are now:

| Area | Decision |
|---|---|
| Source | USGS earthquake GeoJSON |
| Internal topic | Normalized earthquake event |
| Event identity | USGS event ID |
| Subscription | One geography + one minimum magnitude |
| Matching | Both criteria must match |
| Authentication | Google and Facebook social login |
| Persistence | SQLite |
| Migration | Minimal, versioned schema; no migration framework unless the chosen stack makes it nearly free |
| Framework | Choose the simplest suitable stack during implementation |
| Edge cases | Handle only what is needed for the happy path and basic correctness; document the rest |

### Keep the vertical slice narrow

The first end-to-end path should be:

1. Sign in.
2. Create a subscription.
3. Ingest a USGS event.
4. Match it against the subscription.
5. Record a delivery.
6. Demonstrate the result.

We'll prioritize one working delivery channel, then add the second. Administration, retries, sophisticated authorization flows, and geographic boundary edge cases must not block that path.

The important distinction is that we are not dropping requirements silently. We are distinguishing implemented behavior from documented shortcomings.

