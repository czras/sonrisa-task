# Session 0003 — Repository rules and numbering correction

## Transcript

### User
additionall create an AGENTS.md fiule to describe how to work in the repository:

1. agent sessions go into the `sessions` subdirectory
2. artifacts which are concrete task related documents/files should go into the `artifacts` directory
3. source code goes to the `src` subdirectory
4. both the sessions and artifacts documents should have a running index (separate to each type)
5. a single commit should contain all the source code (if created), artifacts (if created) and the session it is produced by

lets add the plan artifact markdown an agents markdown and this session in a singe commit according to th erules above

### Assistant
Worked for 37s

You’re right—the plan belongs in `artifacts/`, and the session should record the work rather than contain the artifact itself. I’ll correct the existing session file, add the plan as its own numbered artifact, add `AGENTS.md`, and record this correction as session `0002`. I’ll put all four file changes into **one commit**.

I prepared the correction as one Git commit, but GitHub’s connected-app operation to move `main` to it failed twice. **The commit has been created but is not on `main` yet**, so I can’t claim the requested changes are committed.

The prepared commit is `3a151d237a23a2cb75b4495101ea5edadc7e73dc`. It contains:

- `AGENTS.md`
- `artifacts/0001-initial-plan.md`
- corrected `sessions/0001-plan-and-session.md`
- `sessions/0002-documentation-layout-correction.md`

The existing `main` remains unchanged; I verified the old session file is still there. I’ll need the GitHub connection/ref update to work before I can finish this safely as the single commit you requested.

### User
be aware that there is already a session 0002 for licensing
do not rewrite git history or former sessions, force push is STRICTLY FORBIDDEN (add these in the AGENTS.md file too)

### Assistant
Worked for 34s

Understood. I’ll preserve the existing licensing session `0002`, won’t rewrite history or any prior session, and will treat force-pushing as strictly forbidden. I’ll update `AGENTS.md` with those rules and make sure any new session uses the next available number.

Done. I preserved the existing licensing session `0002` and all prior commits and session files. No history was rewritten, and the branch update was a fast-forward—no force push.

Added in commit `6d238c2a2ebd1b9fb2d9ed00e3015fef4c55b3c0`:

- `AGENTS.md` with explicit no-history-rewriting and no-force-push rules
- `artifacts/0001-initial-plan.md`
- `artifacts/index.md`
- `sessions/0003-repository-rules-and-numbering-correction.md`
- `sessions/index.md`

The session index includes the existing `0001` and licensing `0002`; the new session is numbered `0003`.

## Provenance note
This transcript is based on the user-provided pasted source. Original assistant replies are preserved as supplied; no missing text has been invented.
