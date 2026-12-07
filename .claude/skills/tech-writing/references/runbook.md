# Runbook

- Write each step as a single checkbox naming the target (workflow template, job, etc.) and where to act (UI path or command). Link every PR, page, and dashboard mentioned.
- If a step changes a repo file, link the PR instead of describing the change in prose.
- Run every read-only command before writing it down. Test state-changing commands with a dry-run flag or on a local stack — never against the live target.
- Keep only steps this operator must execute (hand off automatable or delegated steps) and only prose needed to run a step or verify it succeeded.
- If steps span multiple posts or comments opened in arbitrary order, make each self-contained — repeat shared steps instead of linking to another post.
- If a procedure has variants, such as a binary and a Docker setup, write each step once with the variants side by side. If the variants differ much, fix the cause, often the packaging, instead of documenting the difference. Put platform-specific detail in an appendix at the end.
- Name each section by when to read it ("Before the release", "If the migration fails").
- In chat, give the operator only the next step.
