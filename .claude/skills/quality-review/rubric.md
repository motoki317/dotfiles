The review lenses of `/quality-review`, one per top-level section. Where a lens says to delete or fix something, propose that as the fix in your finding.

# Correctness

Judge the change against its stated intent, not against what the code appears to do. Look for:

- cases of the intent that the change omits, and requirements that no test covers
- tests that cannot fail: they still pass when the line they guard is removed
- tests coupled to internals, which break on a pure refactor: they call private helpers, assert the order of calls, or mock our own modules
- tautological assertions: the expected value comes from the code under test, or the test asserts only setup data that the code never touched
- boundary bugs: empty input, maximum values, off-by-one errors, and wrong units
- broken failure paths: errors, timeouts, partial writes, retries, crashes mid-operation, and swallowed errors
- untrusted input that reaches a sink (SQL, shell, file path, HTML), missing authorization, and secrets in logs

# Simplicity

Judge each addition against the "Reuse before you write" list, the whole-system rule, and the single-source-of-truth rule in `~/.claude/CLAUDE.md` (Code). Look for:

- an abstraction with a single implementation or a single caller
- configurability used only one way, or a parameter that every call site passes the same value
- logic that an existing helper already covers (name the helper), and thin wrappers that only forward a call
- dead code, and production code that only tests use
- checks that repeat validation the caller already did
- tests that assert a contract another test already covers at the same layer
- verbosity copied from the surrounding code rather than the project's idioms

Do not propose cutting the only test of a requirement, or anything that `~/.claude/CLAUDE.md` (Code) says never to remove.

## Comments

Check every comment and every lint or type suppression, in code and in config, that is in or next to the changed code, against the comment rule in `~/.claude/CLAUDE.md` (Code). Flag each one that the keep list at the end of this section does not protect as `low`, or higher if it is false or hides a bug. Look for:

- comments that the rule rejects, and commented-out code: delete them. If the code is unclear without the comment, name the rename, extraction, type, or simpler code that replaces it.
- constraint comments ("do not remove", "keep in sync with X") and rule sentences in a repo's `CLAUDE.md` or `AGENTS.md`: inspect the code they guard, and delete what is false or already enforced. For the rest, propose the cheapest check that catches a regression, and delete only what that check enforces:
  - for a forbidden call, a lint rule whose message gives the reason
  - for an unexplained value or block, a named constant or function
  - for a required order or precondition, a type, a code shape, or a test. For an order between concurrent operations, use only a type or a code shape, because a test checks only the timings it runs.
  - for a comment in a test, an assertion message or a subtest name

  Keep only what no check can enforce.
- suppressions of rules that catch bugs: fix the code instead, unless a one-line reason proves a false positive

Keep license headers, public API doc comments that say more than the name and type, and comments of one or two lines that hold:

- a design reason that code cannot express, such as an accepted risk
- a constraint that a dependency, platform, or protocol forces, or a link to its tracking issue
- the suppression of a style-only rule

# Risk

Each check below applies only when the change touches what its trigger names.

- **Security**, when the change touches auth, tokens, crypto, deserialization, permissions, or personal data: cross-tenant access by ID, checks done only on the client, unverified tokens or signatures, and unbounded input (DoS, ReDoS).
- **Performance**, when the change loops or queries over unbounded data or touches a hot path: N+1 queries, missing pagination, and unbounded memory. Judge SQL by its execution plan, not its text: a correlated subquery in `UPDATE` or `DELETE` can rescan per row, and PostgreSQL materializes a CTE referenced more than once into a buffer that no index can serve. `EXPLAIN` shows these plans even on an empty database.
- **Compatibility**, when the change touches schemas, data formats, or APIs that other code or deployed versions read: old code on new data, and new code on old data.
- **Safety**, when the change deletes, overwrites, bulk-mutates, or migrates: the scope of the target, idempotency on rerun, and a tested rollback path.
- **Interaction**, when the change touches a UI, a CLI, API signatures, or error messages: keyboard and screen-reader access, and an actionable remedy in every error message.
