# Repository guidance

- Keep agent session records in `sessions/`; never overwrite or renumber an existing session. Use the next available numeric prefix.
- Session records must be verbatim transcripts of the communication: record every user prompt and assistant response in exact original wording and order. Do not summarize, paraphrase, or silently omit turns. Preserve formatting/code where available; identify tool activity separately where it is relevant.
- If session content is not available to the assistant, ask the user to provide a copy of the missing session content before creating the session record. Use the user-provided copy as the transcript source and explicitly note in the record that the transcript was supplied by the user. Do not reconstruct or invent unavailable wording.
- If exact messages remain unavailable after asking, do not reconstruct or invent them. Keep any existing summary clearly labeled as a summary and note that the verbatim transcript is unavailable for that portion.
- Keep concrete task plans, designs, and other deliverables in `artifacts/`, separate from session records.
- Keep application/source code in `src/`.
- **Every commit that creates or changes source code must include tests verifying that code in the same commit.**
- Maintain independent indexes for sessions and artifacts.
- Keep documentation in Markdown.
- A commit for a task should include its source, artifacts, and the session record that produced them, where applicable.
- **Never rewrite Git history or alter/rewrite prior commits or former session records.**
- **One-off exception (2026-12-07):** the user explicitly authorized rewriting existing session records to replace summaries with exact prompts and responses where the original messages are recoverable. This exception applies only to that requested transcript migration; do not treat it as a general waiver of the rule above. Preserve summaries where exact wording cannot be recovered, and do not fabricate transcripts.
- **Force-pushing is strictly forbidden.** Do not use force updates or force-with-lease.
- Update the current branch only with a fast-forward from its observed head; if the head changes or an update is rejected, inspect and reconcile rather than forcing.
