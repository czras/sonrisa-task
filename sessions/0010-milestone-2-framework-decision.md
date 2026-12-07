# Session transcript — Milestone 2 framework decision

## Transcript fidelity note

This document records the Milestone 2 discussion from its beginning. The initial exchange is reproduced from the existing session record. Later turns are reproduced where their exact wording is available in the conversation context. Any earlier assistant response whose exact text was not recoverable is explicitly marked as a summary rather than reconstructed as a verbatim transcript.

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

[The assistant response in the existing session record is reproduced in sessions/0009-milestone-2-decisions.md; it records the provisional USGS event/subscription decisions, Google/Facebook, SQLite, and the vertical-slice priority. The subsequent framework discussion supersedes its “choose during implementation” framework and “social login from the start” assumptions.]

## User

so milestone 2 is not finished.. we must select an application fraework and how to actually implement this...

My idea is a self contained webservice whic halso serves the client side.. either as a frontend spa or server rendered html

be minimalistic here no need for elaborate ui design but keep ux somewhat a priority. usage matters fancyness doesnt...

what are the options? I think a sensible approach could be a golang backend serving rendered HTML via templates

## Assistant

Agreed — **Milestone 2 is not finished** until we choose the application framework and a concrete implementation approach. The previous record should be treated as a set of provisional decisions, not a completed milestone.

Your Go + server-rendered HTML idea is a strong fit for the constraints: one deployable service, one codebase, SQLite, and no separate frontend build or API layer unless we later need one.

## Practical options

| Option | What it looks like | Strengths | Trade-offs |
|---|---|---|---|
| **Go + `net/http` + `html/template`** | Go service serves pages and handles forms/actions | Minimal dependencies, single binary, easy deployment, built-in HTML escaping, straightforward SQLite integration | More plumbing for routing, form validation, sessions, CSRF and OAuth |
| **Go + a small router (e.g. chi) + templates** | Same SSR model, with routing/middleware conveniences | Keeps Go’s simplicity while making routes and middleware clearer | One extra dependency; still need to choose session/CSRF/OAuth pieces |
| **Go + templ** | HTML written in typed Go template components, server-rendered | More compile-time structure than text templates; still no SPA | Adds a tool/build step and some learning/setup |
| **Go + HTMX + templates** | SSR pages, with small targeted partial updates | Can make forms, filters and admin actions feel smoother without a SPA | Extra frontend concept; not necessary for the first slice |
| **Go API + SPA (React/Vue/etc.)** | Backend API plus separately built client | Rich interactive UI, clear API boundary | More moving parts, build/config work, and duplicated client/server concerns; likely overkill here |
| **Python + Flask or FastAPI + templates** | Similar self-contained SSR service | Very fast to write; mature web ecosystem | Different runtime/deployment profile; FastAPI’s API-first strengths are less useful for a template-led app |
| **Node + Express + templates** | SSR service using a JS/TS stack | Familiar web tooling; easy to add client-side behavior | More package/build ecosystem than the minimal Go path; less compelling without a JS-heavy app |

## Assistant

My recommendation is **Go, server-rendered HTML, SQLite, and a small amount of progressive enhancement**. For the smallest implementation, use Go’s standard `net/http` and `html/template`; consider `chi` only if routing/middleware convenience becomes valuable. Use plain HTML forms first; HTMX is optional and should be introduced only for a concrete interaction. Avoid a SPA.

## User

lets just go with the most minimal approach golang ssr HTML SQLite and see what else wee need during implementation.. social login is a concern but I would rather drop that feature than shoot for it from the start

## Assistant

Agreed. **The implementation decision is now:**

- **Go** web service
- **Server-rendered HTML** with Go’s standard `html/template`
- **SQLite**
- **No SPA, frontend framework, or extra routing/template dependency initially**
- **Authentication is deferred**: build the core flow without Google/Facebook login. If time permits later, revisit it; otherwise document it as omitted rather than letting it block the vertical slice.

We’ll add only what implementation demonstrates we need. The first usable path should be: run locally → configure a subscription → ingest and match an event → record or deliver a notification. Keep the UI plain but usable, and prioritize clear forms, feedback, and status over visual polish.

That narrows the framework decision, but Milestone 2 still needs the **minimal schema/migration choice** recorded before we call it complete. We can keep that deliberately small and settle it alongside the first persistence implementation.

## User

so generate an artifact document markdown source with htis decision also inlude the options reviewed and the reasoning of the decision

additionally generate a transcript document from this session as a separate markdown document...
the full session from the start
