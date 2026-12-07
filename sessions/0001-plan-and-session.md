# Sonrisa interview task — initial plan and session

## Plan

**Objective:** Deliver a small, coherent, reviewable implementation of the alerting brief, while making assumptions, AI-assisted decisions, validation, and trade-offs visible.

**Timebox:** Target a reviewable submission by 1:30 PM CET, preserving the final 30 minutes before the 2:00 PM deadline for a clean run and submission audit.

### Working principles
- Treat the brief as underspecified; state assumptions rather than presenting them as requirements.
- Prioritize one end-to-end path over breadth or polish.
- Keep event ingestion/detection distinct from alert rules and notification delivery.
- Make any seeded or simulated source and notification adapters explicit; do not imply production integrations.
- Prefer deterministic behavior and testable seams.
- Record meaningful prompts, accepted/rejected output, corrections, and checks as work happens.

### Milestones
1. **Inspect and frame:** verify repository state; extract requirements, ambiguities, assumptions, acceptance checks, and deliverable structure.
2. **Design:** define the smallest useful event, alert, channel, and admin concepts; document decisions and alternatives.
3. **Build a vertical slice:** implement event input, alert creation/matching, delivery through clearly identified email/Slack adapters, and an admin view.
4. **Validate and challenge:** test the principal flow and edge cases; review security, correctness, and simulated behavior; record failures and fixes.
5. **Prepare submission:** document setup/run/use, review commit and session records, and perform a clean final audit.

### Initial scope hypothesis (to confirm during design)
- Deterministic seeded or manually supplied events rather than claiming real-world event detection.
- Alert rules with enable/disable and explicit matching criteria.
- A channel interface that permits another channel to be added without rewriting matching.
- Email and Slack delivery paths, with local/mock behavior clearly labeled unless real credentials/integration are available.
- Admin visibility into events, alerts, and delivery attempts/failures.
- Tests for matching and the end-to-end path.

### Proposed documentation
- `sessions/`: numbered Markdown records of each work session, prompts, decisions, checks, and outcomes.
- `artifacts/`: numbered Markdown plans, design decisions, and validation evidence.
- Every implementation commit should include the contemporaneous session record. Numbering is sequential and uses four-digit prefixes.

### Initial commit sequence (subject to change)
- `docs: record initial plan and session`
- `docs: define product scope and design decisions`
- `feat: implement event and alert matching`
- `feat: add notification channels`
- `feat: add admin visibility`
- `test: validate end-to-end alert flow`
- `docs: finalize setup and validation notes`

## Session 0001 — Plan and repository inspection

### Context and objective
The repository was identified as `czras/sonrisa-task`. The user stated it is empty and asked that the first commit contain the plan and this session. Documentation format is Markdown throughout.

### Actions and observations
- Retrieved repository metadata through the connected GitHub app.
- Confirmed repository: `czras/sonrisa-task`, public, default branch `main`, size reported as zero, and current account has push permission.
- No application files or commits were present in the repository metadata.
- This document combines the initial plan and session record so both can be included in the repository's first commit.

### Decisions
- Use Markdown for all project documentation.
- Keep the first commit documentation-only; no code before framing and design.
- Treat the proposed product scope above as a hypothesis, not a settled requirement.
- Preserve time for final verification rather than expanding scope late.

### Prompt / instruction record
- User: “use markdown documents for all docs.”
- User: “github is a connected app already so check the repo and handle the commits yourself.”
- User: “the repo is empty though so first commit is the plan and this session.”
- Assistant: inspect the repository, then create the initial documentation commit.

### Checks and limitations
- Repository metadata confirms an empty-sized repository and the `main` default branch; no file listing or commit history has yet been independently inspected.
- No application behavior has been implemented or tested.
- The task brief's ambiguities and acceptance criteria will be examined in the next session before implementation.

### Next
Inspect the task brief against this plan, record explicit assumptions and acceptance checks, then produce the product/design artifact before coding.
