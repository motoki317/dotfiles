---
name: address
description: Run the post-open PR loop — wait for review and CI, fix findings, reply, push. Use after you open or update a PR.
---

Take an open PR through rounds of Wait, Read, and Fix and reply, until a round pushes nothing. Then report. The PR is the argument, or the PR of the current branch.

## Wait

1. Read the PR's head SHA, draft state, base, and `mergeable`. If it is `CONFLICTING`, run `/rebase-clean` first. If it is `UNKNOWN`, query again: it stays `UNKNOWN` for a while after the base changes.
2. Run `/rebase-clean` on each of your other open PRs that this work opened and that is `CONFLICTING`. Report each conflicting PR that you cannot connect to this work.
3. If commits were pushed after the PR opened, comment `@codex review`.
4. Start two waits in the background:
   - CI: `gh pr checks <pr> --watch --fail-fast --interval 60`. On shared accounts, check the remaining API quota with `gh api rate_limit` and poll CI at most once a minute. After a force-push, it can report no checks even after the runs finish. Then read `gh api repos/{owner}/{repo}/commits/<sha>/check-runs`.
   - Reviews, up to 15 minutes:
     ```bash
     sig() { for ep in issues/<pr>/comments pulls/<pr>/comments pulls/<pr>/reviews; do gh api "repos/{owner}/{repo}/$ep" --paginate --jq '.[] | "\(.id) \(.updated_at // .submitted_at)"'; done | sort; }
     start=$(sig); for i in $(seq 1 30); do sleep 30; [ "$(sig)" != "$start" ] && break; done
     ```
5. When the review wait ends, wait again until each active bot has finished:
   - Codex: its "Codex Review Summary" comment shows `Completed` for the head SHA, or it posts a usage-limit notice. If the summary shows `Failed`, comment `@codex review` once for that head SHA.
   - Copilot: its review has the head SHA as `commit_id`. Wait for it only if `gh api repos/{owner}/{repo}/rules/branches/<base> --jq '.[] | select(.type == "copilot_code_review") | .parameters'` returns a rule. That rule skips drafts unless `review_draft_pull_requests` is true, and later pushes unless `review_on_push` is true.

   If a review wait ends with no change, stop waiting for the bots that have not finished.

## Read

Read the reviews, all comments, and each failed check's log. Skip bot summaries and comments you already answered.

## Fix and reply

1. Fix each failed check, and reproduce the failure locally before and after the fix.
2. Fix each comment that claims a defect, or skip it with a measurement that refutes it. Fix other comments when the fix is worth its cost, or decline them with a reason.
3. Run the checks that CI runs. Commit changes with `/commit`, and run `/rebase-clean`, which force-pushes. If `/rebase-clean` stops, do not reply: go to Report.
4. If the push changes what the PR does, bring its title, body, and your earlier replies up to date, and the bodies of linked PRs.
5. Reply in Japanese to each comment, in its thread for an inline comment: what you fixed (`対応しました。COMMENT ON COLUMNを追加しています。`), or the reason or measurement for no change.
6. Resolve the review thread of each fixed inline comment with the GraphQL `resolveReviewThread` mutation.

## Report

Report the PR URL, the CI status at start and end, and the bots you stopped waiting for. Add one row per comment with the link to your reply and the fix, the reason, or the measurement.
