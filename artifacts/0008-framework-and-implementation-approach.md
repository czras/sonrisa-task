# Milestone 2 — Framework and implementation approach

## Decision

Use a **minimal Go web service with server-rendered HTML and SQLite**.

- Use Go's standard `net/http` and `html/template` initially.
- Serve the user configuration and administrative views from the same service.
- Use ordinary HTML forms and a small amount of CSS; no SPA or separate frontend build.
- Add dependencies or frontend enhancements only when implementation demonstrates a concrete need.
- Defer Google/Facebook social login. It is not a prerequisite for the first vertical slice; implement core behavior without it and revisit only if time permits. If omitted, document it as an explicit limitation.

## Options reviewed

| Option | Assessment for this task |
|---|---|
| Go standard library + SSR templates | Chosen: minimal dependencies, one service and codebase, suitable for configuration/admin workflows, straightforward local deployment. |
| Go + router such as chi + SSR templates | Reasonable if routing or middleware complexity warrants it; not needed initially. |
| Go + templ | Typed/component-oriented server rendering, but adds a tool/build step without an immediate requirement. |
| Go + HTMX + templates | Could improve selected interactions without a SPA; defer until a specific UX need appears. |
| Go API + SPA (React/Vue/etc.) | More frontend tooling and API/client coordination than this minimal, form-oriented UI requires. |
| Python + Flask/FastAPI with templates | Viable and quick, but introduces a different runtime choice; no task-specific advantage outweighs keeping the chosen Go path. |
| Node + Express with templates | Viable SSR option, but adds a package ecosystem not needed for this deliberately minimal implementation. |

## Rationale

The user-facing configuration and administrative workflows are primarily forms, lists, status, and operational information. Server-rendered HTML can support these directly, with usability coming from clear navigation, labels, validation feedback, and success/error messages rather than visual complexity.

A single Go service serving both pages and application behavior minimizes moving parts and avoids maintaining a separate frontend/API boundary. Starting with the standard library avoids choosing abstractions before their need is established. Router, template, or progressive-enhancement dependencies can be introduced later if implementation shows they save time or materially improve usability.

Social login is recognized as an integration risk under the time constraint. The decision is to **defer it rather than let provider setup block the core flow**. This changes the earlier provisional plan to include Google and Facebook from the start; the providers remain a possible later feature, not a delivered commitment.

## Implementation boundary

Proceed with the smallest usable vertical slice: local service, SQLite persistence, subscription configuration, ingestion and matching, then a recorded or delivered notification. Keep the interface plain but usable. Do not build a SPA, generalized auth system, design system, or elaborate admin UI unless the working flow requires it.

The concrete schema and migration mechanism remain to be settled during application foundation, alongside the first persistence implementation. This artifact records the framework and rendering decision; it does not claim the entire Milestone 2 is complete until the remaining core decisions are recorded.

## Known trade-offs / limitations

- No social login in the initial slice; user identity/authentication must be handled minimally for the demo or the feature explicitly demonstrated without provider login.
- No separate frontend; richer interactions may require later progressive enhancement.
- Standard-library routing and middleware may become less convenient as routes grow.
- SQLite and a single service target a simple local/demo deployment, not high availability or distributed processing.
- UX quality is limited to functional clarity and feedback, not visual polish.
