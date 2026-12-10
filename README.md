<table>
<tr>
<td><img src="https://github.com/Bedatty-Engineering.png" alt="Bedatty Engineering" width="72" /></td>
<td><h1>ghp</h1><p>A GitHub CLI account switcher with interactive selection and SSH signing key setup.</p></td>
</tr>
</table>

[![Bash](https://img.shields.io/badge/Bash-3.2%2B-4EAA25?logo=gnubash&logoColor=white)](https://www.gnu.org/software/bash/)
[![Interactive picker](https://img.shields.io/badge/interactive-fzf-FFB000?logo=terminal&logoColor=white)](https://github.com/junegunn/fzf)
[![License](https://img.shields.io/badge/license-MIT-2ea44f)](./LICENSE)
[![GitHub CLI](https://img.shields.io/badge/GitHub%20CLI-accounts-181717?logo=github)](https://cli.github.com/)

`ghp` is a small command line account manager for [GitHub CLI](https://cli.github.com/).
Use it to switch between accounts already authenticated with `gh`, add another
account, or create an SSH signing key for an account.

## 🧭 How it works

```mermaid
flowchart LR
    User[👩‍💻 Developer] --> Menu[🎛️ ghp menu or command]
    Menu --> Host[🌐 GitHub host]
    Host --> Account[👤 Selected account]
    Account --> Auth[🔐 GitHub CLI authentication]
    Menu --> Key[🔑 Optional SSH signing key setup]
    Auth --> Shell[🖥️ Current shell session]
```

`ghp` uses accounts already authenticated with GitHub CLI. The shell integration
applies the selected account and host to the current terminal; `ghp signing-key`
creates or reuses a local SSH key and prints the steps to add its public key.

## 📚 Contents

- [How it works](#-how-it-works)
- [Features](#-features)
- [Requirements](#-requirements)
- [Install](#-install)
- [Update](#-update)
- [Usage](#-usage)
- [GitHub Enterprise](#-github-enterprise)
- [SSH signing keys](#-ssh-signing-keys)
- [Changelog](#-changelog)
- [Maintainer automation](#-maintainer-automation)
- [Privacy](#-privacy)
- [License](#-license)

## ✨ Features

- Switch accounts directly or choose one from an interactive `fzf` menu.
- List accounts and inspect the active account's authentication status.
- Start or end a GitHub CLI login session.
- Create or reuse an Ed25519 SSH key for GitHub commit signing.
- Target GitHub Enterprise with `GH_HOST`.
- Install as a single executable; no build step or dotfiles repository required.

## ✅ Requirements

| Dependency | Needed for |
| --- | --- |
| Bash 3.2 or later | Running `ghp` (available by default on macOS and Linux) |
| [GitHub CLI](https://cli.github.com/) | Account and authentication commands |
| [fzf](https://github.com/junegunn/fzf) | Interactive account picker |
| `ssh-keygen` | `ghp signing-key` |
| `curl` | Downloading versioned release packages |
| `shasum` or `sha256sum` | Verifying downloaded release packages |

Authenticate accounts with `gh auth login` before switching between them.

## 📦 Install

Install the latest stable release directly:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/install.sh | bash
```

To pin a stable version, set `GHP_VERSION`:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/install.sh | GHP_VERSION=v1.2.3 bash
```

To choose another installation directory, set `GHP_INSTALL_DIR`:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/install.sh | GHP_INSTALL_DIR="$HOME/bin" bash
```

You can also clone the repository and install from the checkout:

```sh
git clone https://github.com/Bedatty-Engineering/ghp.git
cd ghp
./scripts/install.sh
```

The installer copies `ghp` to `~/.local/bin`. Add that directory to `PATH` if
it is not already there. A checkout installs the checked-out `ghp` by default;
set `GHP_VERSION=latest` or a version tag to install a release package instead.
To install somewhere else, pass a destination:

```sh
./scripts/install.sh "$HOME/bin"
```

## 🔄 Update

Update the installed command to the latest stable release:

```sh
./scripts/update.sh
```

Or run the updater directly from GitHub, optionally pinning a stable version:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/update.sh | bash
```

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/update.sh | GHP_VERSION=v1.2.3 bash
```

For a custom installation directory, pass it as an argument or set
`GHP_INSTALL_DIR`. The updater checks for an existing installation, verifies
the archive checksum, and validates the executable before replacing it.

Remove the default installation from a checkout with:

```sh
./scripts/uninstall.sh
```

For a custom directory, pass the path or set `GHP_INSTALL_DIR`. The remote
uninstaller is also available:

```sh
curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/uninstall.sh | bash
```

You can also run `./ghp` directly from a checkout without installing it.

## 🚀 Usage

```sh
ghp                          # Open the interactive menu
ghp use <account>            # Switch to an account
ghp list                     # List authenticated accounts
ghp status                   # Show the active account and auth status
ghp login                    # Authenticate another account
ghp logout [account]         # Log out (defaults to the active account)
ghp signing-key [account]    # Create or reuse an SSH signing key
ghp help                     # Show all commands
```

The interactive menu needs `fzf`. All other commands work without it.

## 🌐 GitHub Enterprise

Set `GH_HOST` for a single command or export it for the shell session:

```sh
GH_HOST=github.example.com ghp status
export GH_HOST=github.example.com
```

The default host is `github.com`.

## 🔑 SSH signing keys

`ghp signing-key [account]` creates a new Ed25519 key under `~/.ssh` or updates
the comment on an existing generated key for that host and account. The command
prints the steps to add the public key to GitHub as a **Signing Key**. It does
not upload keys; keep the private key file private. On macOS, use the printed
`pbcopy` command to copy the public key. On Linux, display it with
`cat ~/.ssh/<public-key-file>` and copy the output.

## 📝 Changelog

See [CHANGELOG.md](CHANGELOG.md) for stable release notes. Releases publish a
`ghp.tar.gz` package and `checksums.txt`; `scripts/install.sh` and
`scripts/update.sh` verify the package checksum before installing it. Use
`GHP_VERSION=latest` or a stable tag such as `v1.2.3` to select a release.
The changelog is updated automatically when a stable GitHub Release is published.

## ⚙️ Maintainer automation

Shared workflows in
[`modules-hub`](https://github.com/Bedatty-Engineering/modules-hub) validate
pull requests, approve allowlisted authors as `bedatty-bot`, sync labels, and
run weekly maintenance. Stale PRs and issues close 7 days after receiving the
stale label. Manual maintenance runs preview changes by default.

Stable GitHub Releases update the changelog. The manual backmerge uses
`main → dev` only when the `dev` branch exists.

## 🔒 Privacy

The repository contains no account names, authentication data, or
machine-specific paths. Authentication stays in GitHub CLI. Generated signing
keys stay on the local machine.

## 📄 License

MIT. See [LICENSE](LICENSE).

---

<p align="center">
  <a href="https://github.com/Bedatty-Engineering"><strong>Bedatty Engineering</strong></a> — personal projects and experiments<br />
  <sub>Thank you for stopping by.</sub>
</p>
