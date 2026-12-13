<table>
<tr>
<td><img src="https://github.com/Bedatty-Engineering.png" alt="Bedatty Engineering" width="72" /></td>
<td><h1>ghp</h1><p>A cross-platform GitHub CLI account switcher with interactive selection and SSH signing-key setup.</p></td>
</tr>
</table>

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Interactive picker](https://img.shields.io/badge/interactive-fzf-FFB000?logo=terminal&logoColor=white)](https://github.com/junegunn/fzf)
[![Platforms](https://img.shields.io/badge/platforms-macOS%20%7C%20Linux%20%7C%20Windows-0078D4)](#-install)
[![License](https://img.shields.io/badge/license-MIT-2ea44f)](./LICENSE)

`ghp` manages accounts already authenticated with [GitHub CLI](https://cli.github.com/). Switch accounts, log in or out, inspect authentication, and create SSH signing keys from one command. Release binaries run on macOS, Linux, and Windows; shell wrappers are provided for Bash, Zsh, and PowerShell.

## 🧭 How it works

```mermaid
flowchart LR
    User[👩‍💻 Developer] --> Ghp[🧭 ghp command or menu]
    Ghp -->|list and switch| Gh[🔐 GitHub CLI auth]
    Ghp -->|optional| Fzf[🔎 fzf picker]
    Ghp -->|signing key| SSH[🗝️ ssh-keygen]
    Shell[🖥️ Bash, Zsh, or PowerShell] --> Ghp
```

`ghp` leaves authentication and token storage to `gh`. `GH_HOST` selects a GitHub Enterprise host; otherwise it uses `github.com`.

## 📚 Contents

- [How it works](#-how-it-works)
- [Features](#-features)
- [Requirements](#-requirements)
- [Install](#-install)
- [Shell integration](#-shell-integration)
- [Update](#-update)
- [Usage](#-usage)
- [AI agents](#-ai-agents)
- [GitHub Enterprise](#-github-enterprise)
- [SSH signing keys](#-ssh-signing-keys)
- [Build from source](#-build-from-source)
- [Uninstall](#-uninstall)
- [Changelog](#-changelog)
- [Maintainer automation](#-maintainer-automation)
- [Privacy](#-privacy)
- [License](#-license)

## ✨ Features

- Switch between accounts authenticated in GitHub CLI, by name or interactively.
- List accounts and inspect the active account's authentication status.
- Start or end a GitHub CLI login session.
- Create or reuse an Ed25519 SSH key for GitHub commit signing.
- Target GitHub Enterprise with `GH_HOST`.
- Run native release binaries on macOS, Linux, and Windows.
- Let MCP clients inspect authenticated accounts without returning tokens.

## ✅ Requirements

| Dependency | Needed for |
| --- | --- |
| macOS, Linux, or Windows (amd64 or arm64) | Running a matching release binary |
| [GitHub CLI](https://cli.github.com/) | Account and authentication commands |
| [fzf](https://github.com/junegunn/fzf) | Interactive account picker only |
| `ssh-keygen` | `ghp signing-key` |
| Bash/Zsh on macOS/Linux or PowerShell on Windows | Optional shell wrapper |

Authenticate accounts with `gh auth login` before switching between them.

## 📦 Install

### macOS and Linux

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/install.sh | bash
```

Pin a stable version with `GHP_VERSION=v0.3.0`. The installer verifies the downloaded archive against the release checksum before replacing files.

### Windows PowerShell

```powershell
# From a checkout:
./scripts/install.ps1

# Direct download; omit GHP_VERSION to install latest:
irm https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/install.ps1 | iex
```

Set `$env:GHP_VERSION = 'v0.3.0'` before running the installer to pin a version. The installer verifies the archive, adds its directory to `PATH`, configures the PowerShell profile, and registers the user-scope MCP when Codex or Claude Code is installed.

### From a checkout

```sh
git clone https://github.com/Bedatty-Engineering/ghp.git
cd ghp
./scripts/install.sh
```

Go is required to build from a checkout. Or build with `make build`.

## 🐚 Shell integration

The wrappers make invocation consistent in the current shell; account switching itself is persisted by GitHub CLI. The installer configures the shell startup file automatically. For a custom installation or manual setup, add this to `~/.bashrc` or `~/.zshrc`:

```sh
source "$HOME/.local/share/ghp/ghp.sh"
```

For a custom Windows installation, add this to your PowerShell profile:

```powershell
. "$HOME/.local/bin/ghp.ps1"
```

Restart the shell or source the profile once. All command output and exit status come from the `ghp` executable.

## 🔄 Update

On macOS and Linux, run `./scripts/update.sh` from a checkout or fetch it directly:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/update.sh | bash
```

On Windows PowerShell, update directly from GitHub:

```powershell
irm https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/update.ps1 | iex
```

Set `$env:GHP_VERSION = 'v0.3.0'` before running the command to pin a stable
release. You can also run `./scripts/update.ps1` from a checkout. The updater
uses the matching Windows architecture archive and verifies SHA-256 before
replacing the installed executable and wrapper.

## 🚀 Usage

```sh
ghp                          # Open the interactive menu
ghp use <account>            # Switch to an account
ghp list                     # List authenticated accounts
ghp status                   # Show active account and auth status
ghp login                    # Authenticate another account
ghp logout [account]         # Log out (defaults to the active account)
ghp signing-key [account]    # Create or reuse an SSH signing key
ghp mcp                      # Start the read-only MCP server for agents
ghp agent setup              # Register ghp globally for Codex/Claude Code
ghp agent remove             # Remove managed agent registration
ghp help                     # Show all commands
```

The interactive menu needs `fzf`. Other commands work without it.

## 🤖 AI agents

`ghp mcp` exposes `ghp.accounts.list` and `ghp.account.status` over stdio.
They report usernames and authentication status for `GH_HOST` or the host
provided to the tool, and never return tokens.

Install `ghp` once and run `ghp agent setup` to register its MCP at user scope
for Codex and Claude Code. The installer runs setup automatically when either
client is already installed. The registration is available across repositories
and new sessions after restarting the agent client. Use
`ghp agent setup --dry-run` to preview or `ghp agent remove` to remove the MCP
and managed instructions.

Account switching is disabled in the default MCP because it changes the active
GitHub CLI identity. `ghp agent setup` does not enable it.

## 🌐 GitHub Enterprise

Set `GH_HOST` for a command or the current shell:

```sh
GH_HOST=github.example.com ghp status
export GH_HOST=github.example.com
```

On PowerShell:

```powershell
$env:GH_HOST = 'github.example.com'
ghp status
```

## 🔑 SSH signing keys

`ghp signing-key [account]` creates an Ed25519 key in `~/.ssh` or updates the comment on an existing key for that host and account. It verifies the selected GitHub identity before writing a key and prints OS-specific instructions for copying the public key. It does not upload keys. Keep the private key file private.

## 🛠️ Build from source

```sh
make build
```

This writes `dist/ghp` on macOS/Linux. On Windows, build the native executable with `go build -trimpath -o dist/ghp.exe ./cmd/ghp`. The release workflow publishes checksummed archives for macOS, Linux, and Windows on amd64 and arm64.

## 🗑️ Uninstall

On macOS/Linux, remove the binary and Bash/Zsh wrapper directly:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/uninstall.sh | bash
```

On Windows PowerShell, remove the binary and wrapper with:

```powershell
irm https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/uninstall.ps1 | iex
```

From a checkout, you can run `./scripts/uninstall.sh` or
`./scripts/uninstall.ps1`. The uninstallers remove the managed MCP instructions
and shell startup entries. Set `GHP_INSTALL_DIR` before uninstalling if you
used a custom install directory.

## 📝 Changelog

See [CHANGELOG.md](CHANGELOG.md) for stable release notes. It is updated automatically when a stable GitHub Release is published.

## ⚙️ Maintainer automation

Shared workflows in [`modules-hub`](https://github.com/Bedatty-Engineering/modules-hub) validate pull requests, approve eligible authors as `bedatty-bot`, sync labels, and run weekly maintenance. Manual maintenance runs preview changes by default. Stable releases publish cross-platform binaries and update the changelog.

If a release was published but its changelog update failed, rerun only the
changelog update with the existing tag:

```sh
gh workflow run release.yml --repo Bedatty-Engineering/ghp --ref main \
  --field dry_run=true --field changelog_release_tag=v0.3.0
```

This does not publish another binary release.

## 🔒 Privacy

The repository contains no account names, authentication data, or machine-specific paths. `ghp` delegates authentication and token storage to GitHub CLI. Generated signing keys remain on the local machine.

## 📄 License

MIT. See [LICENSE](LICENSE).

---

<p align="center">
  <a href="https://github.com/Bedatty-Engineering"><strong>Bedatty Engineering</strong></a> — personal projects and experiments<br />
  <sub>Thank you for stopping by.</sub>
</p>
