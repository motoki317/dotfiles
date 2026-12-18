---
name: noctiluca
description: Call ClickUp, Sentry, Slite, and Slack tools through the noctiluca CLI. Use when a task needs a ticket, an error, a note, or a thread from one of them.
---

The `noctiluca` CLI works only when `NOCTILUCA_HUB_URL` and `NOCTILUCA_HUB_BEARER` are set, in a session that noctiluca started. Otherwise, ask the user for an export.

1. Find the tool with `noctiluca tool list WORDS...`. Without words, it lists names under their prefix: `get_issue_details` under `sentry:` is `sentry_get_issue_details`.
2. Read its input schema with `noctiluca tool list NAME`.
3. Call it with JSON on stdin:
   ```bash
   noctiluca tool call sentry_get_issue_details - <<'EOF'
   {"issueUrl": "https://example.sentry.io/issues/PROJECT-1Z43"}
   EOF
   ```

Call a tool that posts, reacts, edits, creates, deletes, or acts on the session (`compact`, `rest`, `watch`, `wake_at`) only when your task asks for it.
