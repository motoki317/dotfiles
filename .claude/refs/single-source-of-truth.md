# Single source of truth

Each kind of duplicate has its own refactor:
- When flags or fields must agree (such as `is_running` and `is_failed`), replace them with one enum or status field, and derive or delete the old flags.
- When branches differ only in data, move the data into one keyed table and read it in a single code path.
- When several files switch over the same cases, use one handler map or one method per variant.
- When callers repeat the same checks before every transition (such as `if started and not closed`), move the checks and the transitions into one state machine.
- When lists must stay in sync, keep one source list and derive the others, or add a test that fails when they diverge.
- When a stored value is determined by other values, compute it on read, or have the database derive it (for example, with a generated column).

Refactor only the duplicates that your change touches. Leave unrelated ones alone, and mention them in your reply.
