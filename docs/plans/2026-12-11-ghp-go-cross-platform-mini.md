# ghp Go cross-platform CLI — Mini Plan

**Goal:** Replace the Bash-only ghp command with a Go CLI distributed for macOS, Linux, and Windows while preserving account switching, login/logout, interactive selection, and SSH signing-key setup.
**Scope:** `cmd/ghp`, shell wrappers, release assets, installation scripts, README, and repository workflows.
**Architecture:** Keep GitHub authentication delegated to the installed `gh` CLI. Build a small standard-library Go executable; use `fzf` only for interactive selection, and provide thin Bash/Zsh and PowerShell functions for consistent command invocation.
**Tech Stack:** Go, GitHub CLI, fzf, ssh-keygen, GitHub Actions reusable workflows from `modules-hub`.

## Phase Overview

| Phase | Milestone | Epics | Status |
|-------|-----------|-------|--------|
| 1 | Native ghp builds and documents macOS/Linux/Windows support with stable releases | 1.1, 1.2, 1.3 | Detailed |

## Streams

| Epic | Delivers | Depends on | Files |
|------|----------|------------|-------|
| 1.1 | Go command preserves existing ghp operations | none | `cmd/ghp/main.go`, `go.mod`, `Makefile`, `ghp` |
| 1.2 | Release archives and install/update/uninstall paths support the target platforms | 1.1 | `.goreleaser.yml`, `.github/workflows/release.yml`, scripts, shell integrations |
| 1.3 | User-facing docs and PR validation match the new CLI | 1.1, 1.2 | `README.md`, `CHANGELOG.md`, `.github/workflows/validate.yml`, `.github/workflows/routine.yml`, `.github/dependabot.yml`, `.github/labels.yml` |

## Contracts

- `GH_HOST` selects the GitHub host; default `github.com`.
- Commands remain `ghp`, `ghp use <account>`, `list`, `status`, `login`, `logout [account]`, and `signing-key [account]`; no command writes or exports authentication tokens.
- `gh` remains required for account operations; `fzf` is only required by the interactive menu; `ssh-keygen` is only required for signing-key setup.
- Bash/Zsh wrappers invoke the binary and preserve its exit status. PowerShell wrapper invokes `ghp.exe` and returns its exit status.

---

## Phase 1

### Epic 1.1: Go command parity

**Goal:** The Go CLI supports the current ghp command set and interactive account selection.
**Scope:** Go executable and build targets.
**Dependencies:** none
**Done when:** macOS/Linux/Windows binaries can be built and each command delegates to `gh` safely; interactive selection reports a useful missing-fzf error.
**Status:** Done

#### Task 1.1.1: Implement the ghp command in Go

- [x] Done

**Context:** The existing Bash command `ghp` queries `gh auth status`, switches accounts, supports login/logout, and creates Ed25519 signing keys. There is no Go module or test suite on `main`.

**Implementation vision:** Use `os/exec` with argument arrays, capture both output streams for parsing `gh auth status`, and use `exec.LookPath` for dependencies. Parse account/active lines from the existing gh output. Use `GH_HOST` with default `github.com`. Generate signing keys under `~/.ssh/gh-signing-<host>-<account-id>`, refuse partial key pairs, require verified API identity before key generation, and show OS-specific public-key copy instructions. Keep fzf calls without interpolated user input.

**Files:**
- Create: `cmd/ghp/main.go`
- Create: `go.mod`
- Create: `Makefile`
- Modify: `ghp` (replace shell entrypoint with source-checkout launcher)

**Verification:** `go build ./cmd/ghp` succeeds on the host; cross-target builds succeed for darwin/linux/windows amd64 and arm64.

**Done when:** the command set and error behavior are documented in `ghp help`; no token or credential is printed.

### Epic 1.2: Cross-platform release and install

**Goal:** Stable releases publish checksummed archives and installation paths work on macOS, Linux, and Windows.
**Scope:** GoReleaser config, modules-hub release workflow caller, shell wrappers, install scripts.
**Dependencies:** Epic 1.1
**Done when:** stable release builds archives for macOS/Linux/Windows and includes required shell wrappers; install/update validates SHA-256 before replacement.
**Status:** Done

#### Task 1.2.1: Add release packaging and installation support

- [x] Done

**Context:** AWSP uses `.goreleaser.yml`, a `modules-hub` Go release workflow at `tier-1`, stable changelog updates, and checksum-verified release archives.

**Implementation vision:** Follow AWSP's release workflow and artifact naming (`ghp_<os>_<arch>`, `.tar.gz` for Unix and `.zip` for Windows). Include Bash/Zsh and PowerShell wrappers and LICENSE/README. Install scripts select OS/architecture, verify `checksums.txt`, and replace the binary only after verification. Windows users can use PowerShell install/update helpers.

**Files:**
- Create: `.goreleaser.yml`
- Create: `.github/workflows/release.yml`
- Create: `shell/ghp.sh`
- Create: `shell/ghp.ps1`
- Modify: `scripts/install.sh`
- Modify: `scripts/update.sh`
- Modify: `scripts/uninstall.sh`

**Verification:** GoReleaser configuration validates locally when available; workflow YAML parses and release asset names match installer calculations.

**Done when:** README install commands are available for Unix shell and PowerShell, and assets are documented.

### Epic 1.3: Documentation and shared repository workflows

**Goal:** README and repository automation accurately describe the Go CLI and follow the modules-hub shared workflow pattern.
**Scope:** README, changelog, validation/routine callers, labels, Dependabot.
**Dependencies:** Epics 1.1 and 1.2
**Done when:** README documents supported OS/shell combinations and dependencies; PR validation and routine workflows call modules-hub at `tier-1`.
**Status:** Done

#### Task 1.3.1: Update docs and shared workflow callers

- [x] Done

**Context:** ghp currently has a Bash-focused README and no `.github` workflow files on `main`; AWSP has established thin `validate.yml`, `routine.yml`, `release.yml`, labels, and Dependabot patterns.

**Implementation vision:** Update command examples and installation steps, add a Mermaid flow showing ghp -> gh CLI -> account/session and shell invocation, preserve privacy/license sections, and use the shared Bedatty Engineering footer. Copy AWSP's shared workflow caller patterns, replacing names/scopes/descriptions with ghp facts. Start CHANGELOG with an unreleased section for this migration.

**Files:**
- Modify: `README.md`
- Create: `CHANGELOG.md`
- Create: `.github/workflows/validate.yml`
- Create: `.github/workflows/routine.yml`
- Create: `.github/dependabot.yml`
- Create: `.github/labels.yml`

**Verification:** Markdown links, Mermaid code fence, workflow refs and release commands agree with files and supported commands.

**Done when:** new-user install and workflow behavior are documented without claiming unsupported shells or platforms.
