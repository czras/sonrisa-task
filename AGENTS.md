# Repository guidance

- Keep agent session records in `sessions/`; never overwrite or renumber an existing session. Use the next available numeric prefix.
- Keep concrete task plans, designs, and other deliverables in `artifacts/`, separate from session records.
- Keep application/source code in `src/`.
- Maintain independent indexes for sessions and artifacts.
- Keep documentation in Markdown.
- A commit for a task should include its source, artifacts, and the session record that produced them, where applicable.
- **Never rewrite Git history or alter/rewrite prior commits or former session records.**
- **Force-pushing is strictly forbidden.** Do not use force updates or force-with-lease.
- Update the current branch only with a fast-forward from its observed head; if the head changes or an update is rejected, inspect and reconcile rather than forcing.
