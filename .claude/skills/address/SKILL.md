---
name: address
description: Run the post-open PR loop — wait for review and CI, fix findings, reply, push. Use after you open or update a PR.
---

Take an open PR through review: wait for CI and the review bots, fix or answer each finding, push, and repeat. The PR is the argument, or the one that `gh pr view --json number` finds for the current branch. Repeat steps 1 to 3 until a round pushes nothing, then report (step 4).

## 1. Wait

1. Check the PR's head SHA, draft state, base branch, and merge state with `gh pr view <pr> --json headRefOid,isDraft,baseRefName,mergeable`. If `mergeable` is `CONFLICTING`, run `/rebase-clean` first. If it is `UNKNOWN`, query again before you act on it: it stays `UNKNOWN` for a while after the base moves.
2. List your other open PRs with `gh pr list --author @me --json number,headRefName,mergeable`. Run `/rebase-clean` on the branch of each `CONFLICTING` PR that this work opened. Report any conflicting PR that you cannot tie to this work.
3. If commits were pushed after the PR opened, comment `@codex review`.
4. Start these two waits in the background:
   - CI: `gh pr checks <pr> --watch --fail-fast --interval 30`. After a force-push, it can report no checks even after the runs finish. In that case, read `gh api repos/{owner}/{repo}/commits/<sha>/check-runs` instead.
   - Reviews, which wait up to 15 minutes for any new or updated comment or review:
     ```bash
     sig() { for ep in issues/<pr>/comments pulls/<pr>/comments pulls/<pr>/reviews; do gh api "repos/{owner}/{repo}/$ep" --paginate --jq '.[] | "\(.id) \(.updated_at // .submitted_at)"'; done | sort; }
     start=$(sig); for i in $(seq 1 30); do sleep 30; [ "$(sig)" != "$start" ] && break; done
     ```
5. Each time the review wait exits, run the step 2 commands to see which bots have finished, and start the review wait again until every active bot has finished:
   - Codex has finished when its "Codex Review Summary" comment shows `Completed` for the head SHA, or when it posts a usage-limit notice. If the summary shows `Failed`, comment `@codex review` once for that head SHA.
   - Copilot has finished when its review has the head SHA as `commit_id`. Wait for Copilot only if `gh api repos/{owner}/{repo}/rules/branches/<base> --jq '.[] | select(.type == "copilot_code_review") | .parameters'` returns a rule. That rule skips draft PRs unless `review_draft_pull_requests` is true, and skips later pushes unless `review_on_push` is true.

   If a review wait times out with no change, stop waiting for the bots that have not finished. Go to step 2 once CI has finished and no bot is left to wait for.

## 2. Read

```bash
gh api repos/{owner}/{repo}/pulls/<pr>/reviews --paginate --jq '.[] | select(.body | length > 0) | {id, login: .user.login, commit_id, body}'
gh api repos/{owner}/{repo}/pulls/<pr>/comments --paginate
gh api repos/{owner}/{repo}/issues/<pr>/comments --paginate
```

Skip bot summaries and comments you have already replied to. For each failed check, read its log with `gh run view <id> --log-failed`.

## 3. Fix and reply

1. Fix every failed check, and reproduce it locally before and after the fix.
2. Fix every comment that claims a defect, or skip it with a measurement that refutes the claim. Fix any other comment, such as one on naming or style, if the fix fits the project's conventions and is worth its cost. Otherwise, decline it with a reason.
3. If you changed anything, commit it with `/commit` and run `/rebase-clean`, which force-pushes. If `/rebase-clean` stops, go to step 4 without replying.
4. Reply in Japanese to each comment, with what you fixed (`対応しました。COMMENT ON COLUMNを追加しています。`) or a clear reason for leaving it unchanged. When you skip a defect claim, include the measurement that refutes it. Reply to an inline comment with `gh api repos/{owner}/{repo}/pulls/<pr>/comments/<id>/replies -f body="<reply>"`, and to any other comment with `gh pr comment <pr> --body "<reply>"`.
5. Resolve the thread of each fixed inline comment. Find the thread whose first comment has the comment's ID as `databaseId`, then resolve it:
   ```bash
   gh api graphql -f query='{repository(owner:"<owner>",name:"<repo>"){pullRequest(number:<pr>){reviewThreads(first:100){nodes{id isResolved comments(first:1){nodes{databaseId}}}}}}}'
   gh api graphql -f query='mutation{resolveReviewThread(input:{threadId:"<thread id>"}){thread{isResolved}}}'
   ```

## 4. Report

Report the PR URL, the CI status at the start and at the end, and any bots you stopped waiting for. Add one row per comment with the link to your reply and the fix, the reason, or the measurement that refutes a skipped defect claim.
