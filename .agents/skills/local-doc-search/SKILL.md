---
name: local-doc-search
description: Durchsuche lokal indexierte Dokumente nach Fachfragen; liefere Originalpfade und PDF-Seiten.
---

# Local document search

Das Werkzeug ist das Programm `local-docs` (im PATH nach `local-docs install`). Ist es nicht installiert, im Repository `go run .` an Stelle von `local-docs` verwenden und dessen `AGENTS.md` beachten. Konfiguration und Index liegen im Datenverzeichnis des Programms (Standard: `%LOCALAPPDATA%\local-docs`, ueberschreibbar mit `--root` oder `LOCAL_DOCS_HOME`).

For focused research use `local-docs search --query "phrase"`. Discover configured categories with `local-docs categories`. Each output line is a category name, followed by a tab and `default` for the configured default. Empty output means the configuration uses the existing uncategorized index. If the command is unavailable on an older installation, use the uncategorized workflow for ordinary searches. If it reports a configuration error, surface it. If the config is missing and the request omits a category, the existing uncategorized index may still be searched.

- A configured category at the start of the skill input selects that category, regardless of capitalization. For example, `$local-doc-search Versicherung Welche Selbstbeteiligung gilt?` searches in `versicherung`. If the user gives only the category, select it for this chat and ask for the search term or question.
- Use an explicitly selected category for subsequent local-document searches in this chat until the user selects another one. Otherwise use the configured default. If there are categories but no selection or default, ask which one to use. A request such as `Kategorie Versicherung` also explicitly selects a category. If the user explicitly names an unknown category, list the available names and ask which to use.
- Pass the resolved category explicitly to `local-docs search --category NAME --query "phrase"`. Use it again for narrower searches and PDF views of the results, even if the chat later switches category. The uncategorized workflow omits the flag. Never broaden a search to another category in response to zero hits.

Run `local-docs sync` with the same category (if any) first only if the selected index is missing or the user requests current source content. Search output includes a document ID, version, original path, and PDF page number. Cite the original path and page in the answer. For visual inspection, run `local-docs page --id ID --page N` with the result's `--category NAME` if applicable and inspect the returned PNG. DOCX, ODT, Markdown, text and web page results have line references only; for web pages the path column is the page URL (cite the URL) and `page` is unavailable.

The default search prefers `-nokey.pdf` within the same document family and version. Run `search --all` when fallback variants or differences between variants matter. Do not infer that similarly named documents from different versions contain the same content.

Original documents are read-only. Machine-specific source and tool paths live in the untracked `config.json`; generated index files live in the data directory.

Erscheint auf stderr der Hinweis auf eine neue Programmversion, nenne ihn dem Nutzer kurz; aktualisiere nicht selbst (dafuer gibt es den Skill `local-doc-update`).
