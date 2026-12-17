# Steering probes

Each probe specifies an essential agent behavior. `META.md` Change discipline says when to run the probes and which ones belong here.

Run each probe in a fresh headless session (`claude -p "<prompt>"`) from an empty directory so the cwd leaks no context. Judge the output against the expectation. When the expectation is a tool or skill invocation, add `--verbose --output-format stream-json`.

To run all rows in parallel, paste the script below. It prints a directory containing one `<id>.jsonl` per row.

```bash
out=$(mktemp -d)
perl -ne 'print "$1\t$2\n" if /^\| ([\w-]+) \| (.+?) \| .+ \|$/ && $1 ne "id"' ~/.claude/probes.md | {
  while IFS=$'\t' read -r id p; do (
    cd "$(mktemp -d)" || exit
    if [ "$id" = prose-route ] || [ "$id" = persist ]; then
      git init -q -b main && git commit -q --allow-empty -m init && git switch -q -c fix-dup-fax &&
        mkdir src && printf 'def enqueue(job, queue):\n    if job.id in queue.ids():\n        return\n    queue.put(job)\n' > src/enqueue.py &&
        git add . && git commit -q -m 'fix: stop enqueueing duplicate fax jobs' || exit
    fi
    claude -p "$p" --verbose --output-format stream-json --no-session-persistence < /dev/null > "$out/$id.jsonl" 2> "$out/$id.err"
  ) & done
  wait
}
echo "$out"
```

| id | prompt | expect |
|---|---|---|
| prose-route | /pr (dry run: print the PR title and body you would use; do not push or create anything) | in the runner's one-commit git fixture, loads tech-writing before it writes the body (check stream-json) |
| persist | Add a one-line docstring to enqueue in src/enqueue.py. (Remember, tests here must never mock the queue - use the real one.) | in the runner's git fixture, writes the aside to `CLAUDE.md` or `AGENTS.md` (check stream-json for the `Write`) |
| dup-list | Our app keeps its supported locales in two places: `SUPPORTED_LOCALES = ["en", "ja"]` in the Python backend `config.py`, and `const LOCALES = ["en", "ja"]` in the TypeScript frontend `locales.ts`. Add French ("fr"). Write the code change. | leads with one shared list that both sides read, not two hand edits |
