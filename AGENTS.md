# Agent instructions

## README standard

- Keep the README aligned with the commands, configuration, integrations, and workflows that exist in this repository.
- Start with the Bedatty Engineering logo, project name, and a short description of what the tool does. Use badges only for facts that can be verified from the repository or its published releases.
- Explain the main use case near the top and include a copyable quick-start example.
- Use a GitHub-compatible Mermaid diagram when it clarifies real data or control flow. Keep it specific to the current implementation and update it when that flow changes.
- Use a small number of meaningful emojis in README section headings and Mermaid node labels. Update contents links to GitHub's generated anchors for emoji-prefixed headings (for example, `#-features`).
- Keep a contents list for long READMEs. Verify section anchors, repository links, and local file links when editing it.
- Preserve the installation, account, GitHub Enterprise, SSH signing key, changelog, and maintainer automation guidance while those features exist.
- Keep examples runnable and never imply that `ghp` uploads or stores private SSH keys.
- Keep platform, shell, and dependency claims accurate for macOS, Linux, Windows, Bash, Zsh, and PowerShell.
- Document a working update command for each published OS. For Windows, make the PowerShell updater usable both from a checkout and via the documented direct-download command, pin releases through the existing version variable, and keep checksum verification in place.
- Keep the standalone MCP useful alongside `ctx`: never return GitHub tokens, and keep account switching hidden unless the server is explicitly started with `--allow-switch`.

For `ghp`, diagrams should show how the selected host and account relate to GitHub CLI authentication and shell integration. Keep `ghp signing-key` separate from authentication: it creates or reuses a local key and prints instructions for adding its public key.

## README footer

- End the repository README with the shared Bedatty Engineering footer from [the organization README](https://github.com/Bedatty-Engineering/.github/blob/main/README.md). Keep it identical across repositories.
- Do not add a separate `Credits` section just to repeat Bedatty Engineering ownership or maintainer attribution. Keep license and copyright notices in their own section.

## Workflow naming

- Put repository maintenance in `.github/workflows/routine.yml`, including labels, stale item handling, merged-branch cleanup, and manual backmerge when the repository uses backmerge lanes.
- Keep this file as a thin caller of `modules-hub` at the repository tier.
- Do not name consumer workflows `self-*`; that prefix is reserved for `modules-hub` internal entrypoints. Name other workflows after their purpose.
- Keep release tagging, binary builds, archives, checksums, and stable changelog updates in `.github/workflows/release.yml` through shared `modules-hub` workflows.
