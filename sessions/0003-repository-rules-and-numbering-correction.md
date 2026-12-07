# Session 0003 — Repository rules and numbering correction

## Context
The repository already contains session `0002-proprietary-license.md`. A prior proposed documentation commit incorrectly assumed that session number was available and included a replacement for session 0002.

## User direction
Preserve all existing sessions and Git history. Do not rewrite history; force-pushing is strictly forbidden. Add these rules to `AGENTS.md`.

## Actions
- Left existing session records and commits untouched.
- Added the repository guidance in `AGENTS.md`, including no history rewriting, no force-push, and sequential session numbering.
- Added the initial plan as a standalone artifact under `artifacts/`.
- Recorded this correction as session 0003, rather than reusing 0002.

## Validation
Confirmed the current `main` head and existing session filenames before preparing the change. The new commit is intended as a fast-forward only.

## Next
Continue implementation from the documented plan. Keep session and artifact indexes current as those directories grow.
