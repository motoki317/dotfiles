The review lenses of `/quality-review`. Propose each deletion or fix that a lens asks for as the fix in your finding.

# Correctness

Judge the change against its stated intent, not against what the code appears to do. Look for:

- cases of the intent that the change omits, and requirements that no test covers
- tests that cannot fail (they pass with the guarded line removed), tests that break on a pure refactor (they call private helpers, assert call order, or mock our own modules), and assertions whose expected value comes from the code under test
- boundary bugs, broken failure paths (timeouts, partial writes, crashes mid-operation, swallowed errors), untrusted input that reaches a sink, missing authorization, and secrets in logs

# Simplicity

Judge each addition against the Code rules in `~/.claude/CLAUDE.md`. Look for:

- an abstraction with one implementation or one caller, a parameter that every caller passes the same value, and a wrapper that only forwards a call
- logic that an existing helper covers (name it), dead code, and production code that only tests use
- checks that repeat the caller's validation, and tests of a contract that another test at the same layer covers

Do not propose cutting the only test of a requirement, or what `~/.claude/CLAUDE.md` says never to remove.

## Comments

Check each comment and suppression in or next to the changed code against the comment rule. Flag each one that the keep list below does not protect as `low`, or higher if it is false or hides a bug.

- Delete rejected comments and commented-out code. If the code needs the comment, name the rename or simpler code that replaces it.
- For a constraint comment ("do not remove", "keep in sync with X") or a rule sentence in a repo's `CLAUDE.md` or `AGENTS.md`, delete what is false or already enforced. For the rest, propose the cheapest check that catches a regression, and delete only what it enforces: a lint rule with the reason, a named constant, a type, a test, or an assertion message. For an order between concurrent operations, use only a type or a code shape, because a test checks only the timings it runs.
- Fix the code instead of suppressing a rule that catches bugs, unless a one-line reason proves a false positive.

Keep license headers, public API docs that say more than the name and type, and one- or two-line comments that hold a design reason code cannot express, a constraint that a dependency or platform forces, or the suppression of a style-only rule.

# Risk

Apply each check only on its trigger.

- **Security** (auth, tokens, permissions, personal data): cross-tenant access by ID, client-only checks, unverified tokens, and unbounded input.
- **Performance** (unbounded loops or queries, hot paths): N+1 queries, missing pagination, and unbounded memory. Judge SQL by its plan: a correlated subquery in `UPDATE` or `DELETE` can rescan per row, and PostgreSQL materializes a CTE referenced more than once into a buffer that no index serves. `EXPLAIN` shows this even on an empty database.
- **Compatibility** (schemas, formats, APIs that deployed versions read): old code on new data, and the reverse.
- **Safety** (deletes, bulk changes, migrations): the target's scope, idempotency on rerun, and a tested rollback.
- **Interaction** (UI, CLI, API signatures, error messages): keyboard and screen-reader access, and a remedy in each error message. No sentence on a screen that explains how to use it, restates a value or a state, or points to a control elsewhere: show it by structure and labels, and put the control there.
