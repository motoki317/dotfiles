# Single source of truth

- Flags or fields that must agree (such as `is_running` and `is_failed`): replace them with one enum or status field, and derive or delete the old flags.
- Branches that differ only in data: move the data into one keyed table and read it in a single code path.
- Switches over the same cases across multiple files: use one handler map or one method per variant.
- Checks callers repeat before every transition (such as `if started and not closed`): move the checks and transitions into one state machine.
- Lists that must stay in sync: keep one source list and derive the others, or add a test that fails when they diverge.
- Stored values determined by other values: compute them on read, or have the database derive them (for example, with a generated column).

Refactor only the duplicates your change touches. Leave unrelated ones alone and mention them in your reply.
