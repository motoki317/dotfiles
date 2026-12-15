---
name: address
description: Run the post-open PR loop — wait for review and CI, fix findings, reply, push. Use after you open or update a PR.
---

Target: the PR in the argument, or `gh pr view --json number`. Repeat steps 1–3 until a round pushes nothing.

## 1. Wait

Check the PR's head SHA, draft state, base branch, and merge state: `gh pr view <pr> --json headRefOid,isDraft,baseRefName,mergeable`. If `mergeable` is `CONFLICTING`, run `/rebase-clean` first. `UNKNOWN` lasts a while after the base moves: query again before you act on it. Next, list your other open PRs: `gh pr list --author @me --json number,headRefName,mergeable`. For each `CONFLICTING` PR opened by this work, run `/rebase-clean` on its branch. Report any you cannot attribute. If new commits were pushed after the PR opened, comment `@codex review`.

Run in the background:

- CI: `gh pr checks <pr> --watch --fail-fast --interval 30`. After a force-push it can report no checks even once runs finish: read `gh api repos/{owner}/{repo}/commits/<sha>/check-runs` instead.
- Reviews:
  ```bash
  sig() { for ep in issues/<pr>/comments pulls/<pr>/comments pulls/<pr>/reviews; do gh api "repos/{owner}/{repo}/$ep" --paginate --jq '.[] | "\(.id) \(.updated_at // .submitted_at)"'; done | sort; }
  start=$(sig); for i in $(seq 1 30); do sleep 30; [ "$(sig)" != "$start" ] && break; done
  ```

Each time the review loop exits, run the step 2 commands to check each bot, and rerun the loop until all active bots finish:

- Codex: its "Codex Review Summary" comment shows `Completed` for the head SHA, or it posts a usage-limit notice. On `Failed`, comment `@codex review` once per head.
- Copilot: its review has the head SHA as `commit_id`. Wait for it only if `gh api repos/{owner}/{repo}/rules/branches/<base> --jq '.[] | select(.type == "copilot_code_review") | .parameters'` returns a rule. That rule skips drafts unless `review_draft_pull_requests` is true, and skips subsequent pushes unless `review_on_push` is true.

If the loop times out with no changes, stop waiting for unfinished bots. Proceed to step 2 once CI finishes and no bots remain.

## 2. Read

```bash
gh api repos/{owner}/{repo}/pulls/<pr>/reviews --paginate --jq '.[] | select(.body | length > 0) | {id, login: .user.login, commit_id, body}'
gh api repos/{owner}/{repo}/pulls/<pr>/comments --paginate
gh api repos/{owner}/{repo}/issues/<pr>/comments --paginate
```
Skip bot summaries and comments you have already replied to. For failed checks, inspect `gh run view <id> --log-failed`.

## 3. Fix and reply

Fix every failed check. Fix every comment that claims a defect, or skip it with measured evidence that refutes the claim. For any other comment, such as naming or style, fix it if it fits project conventions and is worth the cost, or decline it with a reason. Reproduce failed checks locally before and after fixing. If you made changes, commit them (`/commit`) and run `/rebase-clean` (which force-pushes). If `/rebase-clean` stops, go to step 4 without replying.

Reply in Japanese to each comment with what you fixed (`対応しました。COMMENT ON COLUMNを追加しています。`) or a clear reason for making no change. If you skip a defect claim, include the measurement that refutes it. Reply to inline comments with `gh api repos/{owner}/{repo}/pulls/<pr>/comments/<id>/replies -f body="<reply>"`, and to other comments with `gh pr comment <pr> --body "<reply>"`. Resolve the thread of each fixed inline comment by matching the `databaseId` of its first comment:
```bash
gh api graphql -f query='{repository(owner:"<owner>",name:"<repo>"){pullRequest(number:<pr>){reviewThreads(first:100){nodes{id isResolved comments(first:1){nodes{databaseId}}}}}}}'
gh api graphql -f query='mutation{resolveReviewThread(input:{threadId:"<thread id>"}){thread{isResolved}}}'
```

## 4. Report

Report the PR URL, initial and final CI status, and any bots you stopped waiting for. Add one row per comment with the reply link and the fix or reason. For a skipped defect claim, include the measurement.
