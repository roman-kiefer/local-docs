# Local documentation search

- Use English for repository documentation, examples, and bundled skill instructions.
- Treat original documents in configured source directories as read-only. Never move, rename, or modify them.
- Before first use, run `local-docs init` or copy `config.example.json` to `config.json`, then check the source and tool paths. The application directory is selected by `--root`, `LOCAL_DOCS_HOME`, the current directory if it contains `config.json`, or `%LOCALAPPDATA%\local-docs` on Windows. Linux and macOS use the user configuration directory by default.
- Use `local-docs config --path` to find `config.json` and `local-docs config` to open it in an editor.
- Search with `local-docs search --query "search term"`. If the program is not installed, run `go run . search ...` from the repository. Results include the original path, version, and PDF page or line reference.
- Use `local-docs page --id DOCUMENT_ID --page 2` to render a PDF page. Take the document ID from the search result.
- Use `local-docs categories` to list configured categories. Pass the same `--category NAME` to `sync`, `search`, and `page` when working with a category.
- `local-docs sync` refreshes the project's index. Entries from temporarily unavailable sources remain in the manifest.
- Configure websites under `web_sources`. Crawling is recursive and stays within the configured URL scope. HTTP Basic Auth is optional. Results include a URL and line reference. Never print or commit credentials.
- Within the same document family and version, prefer `-nokey.pdf` matches. Use `search --all` to include fallback variants.

## Repository skills

- Treat Codex and Claude as supported clients. Keep all agent-facing features functional in both, including skill installation, discovery, invocation, and the workflows the skills run. Verify affected workflows in both clients when making changes and report any client you could not test.
- Edit the source skills in `.agents/skills/`. The build embeds them in the program. `local-docs install` copies them into personal skill directories, and `local-docs update` refreshes installed copies.
- GitHub Actions publishes releases from `v*` tags. Run `local-docs update` only when requested, using the `local-doc-update` skill.
- Keep `config.json` and generated index data under `data/` or `data_dir` out of Git.
