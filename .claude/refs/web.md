# Fetching web pages with `ax`

- To read a page's exact text, run `ax <url> --md --all --budget <n>`. Without `--all`, the extract modes stop after 50 blocks. `--budget` caps the output in tokens, and `ax` says when it truncated.
- `ax` accepts the common `curl` flags, such as `-X`, `-H`, and `-d`.
- If the output is empty, JavaScript renders the page. Append `.md` to the URL, because many docs sites serve raw Markdown there, and read it with `--body`. If that fails, use WebFetch.
- WebFetch passes the page through a smaller model that summarizes it. Use it to find a single fact in a large page, or for `claude.ai` URLs, which only WebFetch can reach.
