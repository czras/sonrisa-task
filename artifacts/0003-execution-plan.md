# Execution Plan

## Approach

Work in small, verifiable milestones. Each milestone should leave a reviewable artifact or working result, with meaningful commits and evidence of validation.

The priority is a well-reasoned, demonstrable end-to-end flow—not maximizing feature count.

## Milestones

### 1. Source feasibility

- Check whether Ground News topics are available through a suitable feed or API.
- Verify access, permitted use, freshness, record structure, identifiers, and available topic metadata.
- Determine whether the source supports the minimal topic-subscription model.
- Record findings and the decision to proceed with Ground News or choose an alternative.

**Exit criteria:** A viable source and ingestion method are selected, or the limitation and fallback are documented.

### 2. Confirm design and implementation choices

- Finalize the internal topic representation based on the source findings.
- Define topic subscription and matching semantics.
- Select the application framework and Google/Facebook authentication approach.
- Confirm the minimal SQLite schema and migration approach.
- Record material decisions and trade-offs.

**Exit criteria:** The implementation can proceed without relying on unresolved assumptions that affect its core structure.

### 3. Application foundation

- Establish the application structure and local configuration.
- Set up SQLite and migrations.
- Implement application-owned users and authorization.
- Add the minimal subscription model and management flow.

**Exit criteria:** The application runs locally, persists subscriptions, and enforces user ownership.

### 4. Ingestion and matching

- Implement the selected source adapter.
- Normalize and persist topics.
- Add source-item deduplication.
- Match topics against enabled subscriptions.
- Create per-channel delivery work.

**Exit criteria:** A topic can be ingested, persisted, and matched to a subscription without sending a notification.

### 5. Delivery channels

- Implement the shared minimal delivery interface.
- Add SMTP email delivery.
- Add Slack incoming-webhook delivery.
- Support email, Slack, or both for a subscription.
- Record each channel’s outcome independently and test failure isolation.

**Exit criteria:** A matching topic can be delivered through each configured channel, including both together.

### 6. Administration and operational visibility

- Add a minimal administrative view for ingestion and delivery activity.
- Restrict access to authorized administrators.
- Ensure logs and views do not expose secrets.

**Exit criteria:** An administrator can inspect recent system activity and diagnose basic failures.

### 7. Validation and submission

- Run tests for matching, persistence, deduplication, authorization, and channel failure isolation.
- Perform and record an end-to-end demonstration.
- Review setup instructions and configuration examples.
- Document known limitations and any incomplete work.
- Ensure the repository contains the required artifacts, prompt history, evidence, and milestone commits.

**Exit criteria:** The demonstrated behavior is reproducible from the repository, and limitations are explicit.

## Working principles

- Validate source-dependent assumptions before committing to them in code.
- Prefer the smallest implementation that demonstrates the required behavior.
- Keep source ingestion and channel delivery replaceable without building a general plugin framework.
- Treat AI-generated plans and code as proposals; inspect and validate before accepting them.
- Record significant rejected approaches, corrections, and validation results.
- Keep commits focused and meaningful. Do not rewrite prior history or session records.

## Time management

The task has a limited working window. If time becomes constrained:

1. Preserve the source feasibility findings and design rationale.
2. Prioritize a working vertical slice from ingestion through one delivery channel.
3. Add the second channel and combined delivery path next.
4. Keep administration and polish minimal.
5. Document incomplete requirements and the evidence available rather than implying they are complete.
