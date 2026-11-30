---
name: local-doc-sync
description: Refresh the local documentation index on request and report document counts, errors, and unavailable sources.
---

# Refresh the local documentation index

Use this skill when the user asks to refresh or rebuild the local documentation index. Use `local-doc-search` for ordinary documentation questions.

Use the `local-docs` CLI or `go run .` from the repository, following its `AGENTS.md`. Check for `config.json` in the application directory. The Windows default is `%LOCALAPPDATA%\local-docs`, which can be overridden with `--root` or `LOCAL_DOCS_HOME`. If the file is missing, run `local-docs init` and ask the user to configure their sources. Treat source folders and original documents as read-only.

`local-docs categories` lists one category per line and marks the default with a tab followed by `default`. Run `local-docs sync --category NAME` using the user's explicit category, the current chat selection, or the configured default, in that order. If categories exist but none is selected or set as the default, ask the user to choose. If the name is unknown, list the available categories. Run one command per category when the user requests several. For an uncategorized configuration or an older version without the `categories` command, use `local-docs sync` for an uncategorized refresh.

Check the command output and the `manifest.json` at the reported path. Report the document count, the number of entries with `status: error`, any unavailable sources, and when the refresh completed. For failures, report the affected original path or URL and the reason, such as an HTTP 401 response. Never disclose credentials from `config.json`. The manifest retains prior entries for unreachable sources.

Sync checks SHA-256 hashes and re-extracts only changed documents. It runs once per invocation.
