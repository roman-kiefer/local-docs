# Local documentation search

`local-docs` gives AI agents like Codex and Claude a searchable index of your documentation. Ask a question in chat, and the bundled `local-doc-search` skill helps the agent find relevant passages and cite the original file or URL, including the PDF page or line number.

The Go command-line tool indexes PDF, DOCX, ODT, Markdown, and text files across multiple folders, along with configured websites. It keeps the index on your machine and reads source files in place.

## What the tool does

- `sync` reads the configured folders and websites and extracts their text into a local index. For PDFs, it stores text by page.
- `search` uses ripgrep to find matches. Each result includes a document ID, version when recognized, page or line, and the original path or URL.
- `page` renders a PDF page as a PNG so you can check tables, figures, and layout.
- The bundled `local-doc-search`, `local-doc-sync`, and `local-doc-update` skills make these workflows available in Codex and Claude.

## Why use it

- **Search across sources.** One query covers the folders and formats in the selected index.
- **Verify and cite results.** Open the original document or URL at the reported page or line.
- **Account for versions.** The tool identifies document families and versions from file and folder names. Among hits for the same family and version, it prefers `-nokey.pdf` files. Use `--all` to include fallback variants.
- **Keep indexing incremental.** Sync compares SHA-256 hashes and re-extracts only changed documents. Entries from temporarily unavailable sources stay in the manifest.
- **Keep the index local.** The CLI searches local text. When you use a skill, the agent receives the results it retrieves.

## Using the index with AI agents

Agents can search extracted text and retrieve relevant excerpts without loading entire manuals into context. The returned source locations support citations, and `page` lets the agent inspect the original PDF layout when text alone is insufficient. The skills provide steps for handling variants, citing sources, and checking PDF pages.

Image-only PDFs require OCR before indexing. DOCX, ODT, Markdown, text files, and web pages provide line references.

## Setup

### Install a prebuilt release

1. Download `local-docs_<os>_<arch>.zip` from GitHub Releases, extract it, and run `local-docs install`. On Windows, the installer copies the binary to `%LOCALAPPDATA%\Programs\local-docs` and adds that directory to your user `PATH`. On Linux and macOS, it copies the binary to `~/.local/bin` and prints instructions if you need to add that directory to `PATH`. Use `--no-path` to skip this step.
2. Install ripgrep (`rg`) and Poppler (`pdfinfo`, `pdftotext`, and `pdftoppm`). LibreOffice is only required for legacy `.doc` files. The installer checks the external tools and installs the bundled skills under `~/.agents/skills/` for Codex and `~/.claude/skills/` for Claude Code.
3. Run `local-docs config` to open `config.json` and set your source folders and any custom tool paths. The command creates the file if needed, prints its path, and opens it with `VISUAL`, `EDITOR`, or the system default. Use `local-docs config --path` to print the path without opening an editor.

The application directory holds `config.json` and, by default, `data/`. The CLI selects it in this order:

1. The `--root DIR` option.
2. The `LOCAL_DOCS_HOME` environment variable.
3. The current directory if it contains a `config.json`.
4. The default location, `%LOCALAPPDATA%\local-docs` on Windows or the `local-docs` subdirectory of your user configuration directory on Linux and macOS.

Use `"data_dir"` in `config.json` to move the index. Relative paths are resolved from the directory containing `config.json`.

```powershell
local-docs sync
local-docs search --query "time tracking"
local-docs search --query "time tracking" --all
local-docs page --id DOCUMENT_ID --page 12
local-docs version
```

Replace `DOCUMENT_ID` with the ID of a PDF from the search results.

### Search by category

One installation can manage multiple categories. Give each category its own folders and websites. Tool paths and `data_dir` apply to the entire configuration.

```json
{
  "default_category": "work",
  "categories": {
    "work": {
      "sources": ["D:\\Work\\Documentation"],
      "web_sources": [{"url": "https://wiki.example.com/docs/"}]
    },
    "insurance": {
      "sources": ["D:\\Personal\\Insurance"]
    },
    "household": {
      "sources": ["D:\\Personal\\Household"]
    }
  }
}
```

```powershell
local-docs categories
local-docs sync --category insurance
local-docs search --category insurance --query "deductible"
local-docs page --category insurance --id DOCUMENT_ID --page 2
```

Category names start with an ASCII letter or digit and may also contain hyphens and underscores. Names are case-insensitive. `categories` lists the names and marks the default. When you omit `--category`, `sync`, `search`, and `page` use the configured default. Specify a category if there is no default. Use the same category when opening the PDF page from a search result.

In chat, ask the agent to use the `local-doc-search` skill and name the category. For example, “Use local-doc-search to find my home insurance deductible in the insurance category.” If you give the skill only a category name, it selects that category for the current chat and asks for a search term.

You can also invoke the skill directly with `$local-doc-search insurance What is my deductible?` in Codex or `/local-doc-search insurance What is my deductible?` in Claude Code. Start the chat in a local environment that can run `local-docs` and access your index. Run `local-docs sync --category insurance` first to build the index for this example.

Existing installations can continue to use top-level `sources` and `web_sources` with their existing index. To adopt categories, move the source lists into the appropriate category and run `sync` for it once. Each category gets a separate directory under the index path. The existing uncategorized index stays on disk.

### Update an installed release

Run `local-docs update --check` to check for a newer release. `local-docs update` downloads the release, verifies it against `SHA256SUMS`, replaces the binary, and refreshes already installed skills. The updater saves the previous binary as `.old` and removes it the next time you run `local-docs update` or `local-docs update --check`.

After `sync`, `search`, or `page`, the binary can report an available update on stderr at most once a day. Set `"check_updates": false` in `config.json` to disable this check. Development builds (`dev`) skip release checks and self-updates. The `local-doc-update` skill checks or updates the program on request.

### Build from source

Building requires Go 1.26 or later, as specified in `go.mod`. Run `go run . search --query "time tracking"` from the repository or build a standalone Windows executable with `go build -o local-docs.exe .`.

Pushing a `v*` tag triggers the GitHub Actions release workflow in `.github/workflows/release.yml`. It runs tests and publishes builds for Windows, Linux, and macOS with `SHA256SUMS`.

## Sources and index behavior

### Local files

`sync` supports PDF, DOCX, ODT, Markdown, and plain text files. Set `"enable_legacy_doc": true` to include older `.doc` files, which are converted in a temporary directory. The original files are read-only. Locked PDFs and extraction failures appear in the manifest with error messages.

### Websites

Add a URL to `web_sources` inside the relevant category, or at the top level in an uncategorized configuration. `sync` fetches the page, follows links recursively, and indexes each page's text. Crawling stays within the configured URL's scheme, host, and path scope. If a site redirects from HTTP to HTTPS, configure its HTTPS URL directly.

```json
{
  "web_sources": [
    {"url": "https://kb.example.com/docs/", "username": "", "password": "", "max_pages": 500}
  ]
}
```

Optional `username` and `password` values enable HTTP Basic Auth for the configured host. Store them in your local, untracked `config.json`. `max_pages` defaults to 500. The crawler reads HTML and plain text responses up to 5 MiB. It does not evaluate `robots.txt`. Configure only sites you own or have permission to crawl.

Website results include a URL and line reference. `page` is available for PDFs. If a web source is unreachable or authentication fails, its prior entries are retained. A successful crawl removes pages that are no longer linked. Run `sync` to refresh the index.

### Search output and files

`search` uses `rg` to find case-insensitive literal matches in extracted UTF-8 text. Use `--all` to include fallback variants. `page` writes the PNG into the selected index's `views/` directory and prints its path.

Each index has a `manifest.json` with source paths, SHA-256 hashes, document families and versions, formats, page counts, statuses, and relative paths to extracted text. Sync retains entries from missing sources. When it successfully scans an available source, it drops entries for files that are gone. The manifest and extracted text can be rebuilt from the sources.

## File access and safety

The CLI rejects source folders that overlap the application directory or the index directory. It writes generated files to `data/` or the configured `data_dir`. Setup can create `config.json`, legacy DOC conversion uses temporary files, and installation and updates write the binary and skills in their installation locations. Windows installation can also edit the user `PATH`.

Files in the same document family and version keep separate manifest entries. The default search applies variant preference to matching files in that group.

## Repository and skills

Edit the skill sources in `.agents/skills/`. The build embeds them in the binary, and `local-docs install` installs the matching versions into the personal skill directories. `local-docs update` refreshes installed skills. A client that also discovers skills in the repository may show both copies. `local-docs install --force` backs up and replaces older links created by `scripts/install-skills.ps1`. Backups are stored in `skill-backups/` under the application directory.

Use `local-docs install --skills-only` to install the bundled skills without reinstalling the CLI. Installation and updates move existing local-docs skill directories for Codex from `~/.codex/skills/` to `~/.agents/skills/` when the destination is free. If both locations contain a skill, the installer can back up the legacy copy automatically when it matches the bundled version. If the installer reports a conflicting legacy copy or link, use `local-docs install --skills-only --force` to back up the affected copies and install the bundled versions.

For a new checkout, run `local-docs init` or copy `config.example.json` to `config.json`, then set your source directories and tool paths. Keep `config.json`, generated index data, local executables, and local VS Code settings out of Git.

The source code and repository skills are licensed under GPLv3. Source documents and generated index data stay outside the repository.
