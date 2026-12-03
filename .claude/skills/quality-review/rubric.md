# Correctness

Judge against the intent, not the code's apparent purpose. Look for:
- a case the intent states that the change omits, and a requirement that no test checks
- a test that cannot fail: it still passes when the line that it guards is removed
- a test pinned to internals: it fails when only the internals change, for example because it calls a private helper, asserts the call order, or mocks our own module
- an assertion whose expected value comes from the code under test or a copy of its logic, or that checks data the test set up and the code never touched
- wrong results at boundaries: empty, max, off-by-one, units
- failure paths: error, timeout, partial write, retry, crash mid-operation, a swallowed error
- untrusted input that reaches a sink (SQL, shell, path, HTML), missing authz, secrets in logs

# Simplicity

Judge each addition by the ladder and the single-source-of-truth rule in the Code section of `/.claude/CLAUDE.md`. Look for:
- an abstraction with one implementation or one caller
- configurable code used one way, and a parameter with the same value at every call site
- logic that an existing helper covers (name the helper), and a forwarding wrapper
- dead code, and production code that only tests use
- a check that repeats one the caller already made
- a test that asserts a contract another test at the same layer asserts
- verbosity copied from the repo's incidental style, not its public idioms

Do not propose to cut:
- behavior that a requirement needs, or the only test of a requirement
- a tenant/authz/PII check, or error handling that prevents data loss

## Comments

Judge each comment and each lint or type suppression that the change adds or edits, in code and in config, by the comment rule in the Code section of `/.claude/CLAUDE.md`. Flag each one that the keep list below does not clearly protect, at `low` unless it is false or hides a bug. Look for:
- narration of the next lines, history, a copy of another comment, or commented-out code: delete it
- a comment that a rename, an extracted function, or a type would make unnecessary: name that change, then delete the comment
- a constraint, such as "do not remove" or "keep in sync with X": read the code that it guards. If the claim is false or a check already enforces it, delete the comment. Otherwise name the cheapest check that fails when the constraint breaks (a type, a test, or a CI step), and delete the comment with the new check. Keep the comment only if no check fits the change
- a suppression of a rule that catches bugs: fix the code that the rule flags, unless a one-line reason shows that the hit is a false positive

Keep a license header and a doc comment on a public API. Keep each of these in one or two lines:
- a reason that the code cannot state, such as a risk that the owner accepted
- a comment on behavior that a dependency, platform, or protocol forces on us, or a link to the issue that records it
- a suppression of a style-only rule

# Risk

Cover each bullet whose trigger (before the colon) the change matches.
- Security — auth, tokens, crypto, deserialization, permissions, PII: another tenant's record by ID, a client-only check, an unverified token or signature, unbounded input (DoS, ReDoS).
- Performance — loops or queries over unbounded data, hot paths: N+1 queries, missing pagination, unbounded memory. Judge SQL by its execution plan, not its text. A correlated subquery in an UPDATE/DELETE can turn one pass into per-row rescans. PostgreSQL materializes a CTE referenced more than once into an unindexable buffer. `EXPLAIN` shows these plan shapes even on an empty database.
- Compatibility — a schema, data format, or API that other code or a deployed version reads: old code on new data, new code on old data.
- Safety — deletes, overwrites, bulk mutations, migrations: does it check what it matches, is a second run safe, and is there a tested way back?
- Interaction — UI, CLI, API signatures, error messages: keyboard and screen-reader reach, and a remedy in each error message.
