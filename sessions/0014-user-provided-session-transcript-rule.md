# Session transcript — Require user-provided transcript when session content is unavailable

## User

agents.md clearly states verbatim transcript... I can copy the whole session content for you if needed to produce a proper session transcript...
lets guard against this... extend agents md rules with this:
if session content is not available for you, ask for a copy from the user and use that also noting this is the source...

edit AGENTS.md accordingly and add this session also to sessions (only this last prompt is enough here everything befor eis already commited)

## Assistant

I updated `AGENTS.md` to require asking the user for unavailable session content, using the supplied copy as the transcript source, and explicitly identifying that source in the record. I added this prompt as session 0014 and updated the sessions index. Earlier turns are not included because the user specified that only this prompt belongs in this session record.

## Relevant tool activity

- Retrieved the current `AGENTS.md`, `sessions/index.md`, and observed `main` head.
- Updated the transcript-availability rule and added this session record and index entry.
