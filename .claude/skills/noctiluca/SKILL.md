---
name: noctiluca
description: Call ClickUp, Sentry, Slite, and Slack tools through the noctiluca CLI. Use when a task needs a ticket, an error, a note, or a thread from one of them.
---

# noctiluca tools

The `noctiluca` CLI reaches ClickUp, Sentry, Slite, and Slack only in a session that noctiluca started, because it requires `NOCTILUCA_HUB_URL` and `NOCTILUCA_HUB_BEARER` in the environment. If either variable is unset, report that you cannot reach these services and ask for an export of what you need.

1. Find the tool: `noctiluca tool list WORDS...` searches tool names and descriptions. Without words, it lists each tool name under its prefix. For example, `get_issue_details` under `sentry:` is the tool `sentry_get_issue_details`.
2. Read the tool's input schema: run `noctiluca tool list NAME` with the exact tool name.
3. Call the tool: pass a JSON object on stdin to `noctiluca tool call NAME -` in a quoted here-document:

   ```bash
   noctiluca tool call sentry_get_issue_details - <<'EOF'
   {"issueUrl": "https://example.sentry.io/issues/PROJECT-1Z43"}
   EOF
   ```

Call a tool that changes something only when your task asks for it. Such a tool posts, reacts, edits, creates, or deletes, or acts on the noctiluca session (`compact`, `rest`, `watch`, `wake_at`).
