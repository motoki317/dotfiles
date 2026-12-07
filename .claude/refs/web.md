# Web fetching (`ax`)

- `ax <url> --md --all --budget <n>` returns the page's exact text. Without `--all`, extract modes stop at 50 blocks. `--budget` caps tokens, and `ax` reports truncation.
- `ax` accepts curl-style flags.
- Empty output means a JS-rendered page: try appending `.md` to the URL (many docs sites serve raw markdown — read it with `--body`), or fall back to WebFetch.
- WebFetch summarizes through a sub-model. Use it for a single fact in a large page, or for `claude.ai` URLs that only it can reach.
