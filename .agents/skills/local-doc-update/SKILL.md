---
name: local-doc-update
description: Check for or install a newer local-docs release on explicit request.
---

# Update local-docs

Use this skill only when the user asks to check for a new `local-docs` release or install one. Updating replaces the executable and requires a user request.

1. Run `local-docs version` to record the installed version.
2. Run `local-docs update --check`. If no new release is available, report that and stop.
3. If a new release is available, report the installed and available versions. Ask whether to install it if the user requested only a check.
4. Run `local-docs update` when the user has requested installation. The program verifies the release checksum, replaces its executable, and refreshes installed skills.
5. Report the previous and installed versions. If a change affects the index, mention `local-docs sync` and use the `local-doc-sync` skill only if the user requests a refresh.

If a network or checksum error occurs, report the error and stop. Development builds (`dev`) cannot self-update.
