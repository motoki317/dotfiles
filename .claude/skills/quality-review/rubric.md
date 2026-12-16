# Correctness

Judge against the stated intent, not what the code appears to do. Look for:
- intent cases omitted by the change, or requirements with no test coverage
- tests that cannot fail: they still pass if the guarded line is removed
- tests coupled to internals: they break on pure refactors (calling private helpers, asserting call order, mocking our own modules)
- tautological assertions: expected values derived from the code under test, or asserting only test-setup data the code never touched
- boundary bugs: empty input, max values, off-by-one, wrong units
- broken failure paths: errors, timeouts, partial writes, retries, mid-operation crashes, swallowed errors
- untrusted input reaching a sink (SQL, shell, path, HTML), missing authorization, secrets in logs

# Simplicity

Judge each addition against the ladder, whole-system, and single-source-of-truth rules in `~/.claude/CLAUDE.md` (Code). Look for:
- abstractions with a single implementation or caller
- configurability used only one way, or parameters passed the same value at every call site
- logic already covered by an existing helper (name it), or thin forwarding wrappers
- dead code, or production code used only by tests
- checks duplicating validation the caller already performed
- tests asserting a contract already tested at the same layer
- incidental verbosity copied from surrounding code rather than project idioms

Do not propose cutting the sole test of a requirement, or anything that `~/.claude/CLAUDE.md` (Code) says never to simplify away.

## Comments

Check the comments and lint/type suppressions (in code and config) in and next to the changed code against the comment rule in `~/.claude/CLAUDE.md` (Code). Flag any not protected by the keep list below as `low` (higher if false or hiding a bug). Look for:
- comments that the rule rejects, and commented-out code: delete them. If the code is unclear without the comment, name the rename, extraction, type, or simpler code that replaces it
- constraint comments ("do not remove", "keep in sync with X") and rule sentences in a repo's `CLAUDE.md` or `AGENTS.md`: inspect the guarded code. Delete what is false or already enforced. For the rest, propose the cheapest check that catches regressions, and delete only what that check enforces:
  - forbidden call: a lint rule whose message gives the reason
  - unexplained value or block: a named constant or function
  - required order or precondition: a type, code shape, or test (for an order between concurrent operations, use only a type or code shape, because a test checks only the timings it runs)
  - comment in a test: an assertion message or subtest name

  Keep only what no check can enforce.
- suppressions of bug-catching rules: fix the underlying code unless a one-line reason proves a false positive

Keep license headers, public API doc comments that say more than the name and type, and 1–2 line comments for:
- design rationale code cannot express (such as an accepted risk)
- constraints forced by a dependency, platform, or protocol (or a link to the tracking issue)
- suppressions of style-only rules

# Risk

Check each bullet whose trigger (before the colon) matches the change.
- Security — auth, tokens, crypto, deserialization, permissions, PII: cross-tenant access by ID, client-only checks, unverified tokens or signatures, unbounded input (DoS, ReDoS).
- Performance — loops or queries over unbounded data, hot paths: N+1 queries, missing pagination, unbounded memory. Judge SQL by its execution plan, not its text (a correlated subquery in UPDATE/DELETE can trigger per-row rescans, and PostgreSQL materializes multi-referenced CTEs into unindexable buffers). `EXPLAIN` reveals these plans even on an empty database.
- Compatibility — schemas, data formats, or APIs read by other code or deployed versions: old code on new data, new code on old data.
- Safety — deletes, overwrites, bulk mutations, migrations: target scoping, idempotency on rerun, and a tested rollback path.
- Interaction — UI, CLI, API signatures, error messages: keyboard and screen-reader access, and an actionable remedy in every error message.
