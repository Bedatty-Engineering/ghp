#!/usr/bin/env bash
# Install ghp from a checkout or a checksummed GitHub Release archive.
set -euo pipefail

readonly repo='Bedatty-Engineering/ghp'
install_dir="${GHP_INSTALL_DIR:-${1:-$HOME/.local/bin}}"
data_dir="${GHP_DATA_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/ghp}"
requested_version="${GHP_VERSION:-latest}"
script_path="${BASH_SOURCE[0]:-}"
repo_root=''
if [[ -n "$script_path" && "$script_path" != /dev/stdin && -f "$script_path" ]]; then
  script_dir=$(cd "$(dirname "$script_path")" && pwd)
  repo_root=$(cd "$script_dir/.." && pwd)
fi
work_dir=$(mktemp -d "${TMPDIR:-/tmp}/ghp-install.XXXXXX")
trap 'rm -rf "$work_dir"' EXIT
package_dir="$work_dir/package"
mkdir -p "$package_dir"

if [[ "$requested_version" != latest && ! "$requested_version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  printf 'ghp installer: GHP_VERSION must be latest or a stable tag such as v1.2.3.\n' >&2
  exit 1
fi

if [[ -n "$repo_root" && -f "$repo_root/go.mod" && -f "$repo_root/cmd/ghp/main.go" && -z "${GHP_VERSION:-}" ]]; then
  command -v go >/dev/null 2>&1 || { printf 'ghp installer: Go is required to build from source.\n' >&2; exit 1; }
  (cd "$repo_root" && go build -trimpath -o "$package_dir/ghp" ./cmd/ghp)
  cp "$repo_root/shell/ghp.sh" "$package_dir/ghp.sh"
else
  command -v curl >/dev/null 2>&1 || { printf 'ghp installer: curl is required to download ghp.\n' >&2; exit 1; }
  command -v tar >/dev/null 2>&1 || { printf 'ghp installer: tar is required to extract the release archive.\n' >&2; exit 1; }
  case "$(uname -s)" in
    Darwin) platform_os='darwin' ;;
    Linux) platform_os='linux' ;;
    *) printf 'ghp installer: use scripts/install.ps1 on Windows.\n' >&2; exit 1 ;;
  esac
  case "$(uname -m)" in
    x86_64|amd64) platform_arch='amd64' ;;
    arm64|aarch64) platform_arch='arm64' ;;
    *) printf 'ghp installer: unsupported CPU architecture: %s\n' "$(uname -m)" >&2; exit 1 ;;
  esac
  archive_name="ghp_${platform_os}_${platform_arch}.tar.gz"
  if [[ "$requested_version" == latest ]]; then
    download_base="https://github.com/$repo/releases/latest/download"
  else
    download_base="https://github.com/$repo/releases/download/$requested_version"
  fi
  curl -fsSL "$download_base/$archive_name" -o "$work_dir/$archive_name"
  curl -fsSL "$download_base/checksums.txt" -o "$work_dir/checksums.txt"
  expected_checksum=$(awk -v name="$archive_name" '$2 == name { print $1 }' "$work_dir/checksums.txt")
  [[ "$expected_checksum" =~ ^[[:xdigit:]]{64}$ ]] || { printf 'ghp installer: release checksum is missing or invalid.\n' >&2; exit 1; }
  if command -v sha256sum >/dev/null 2>&1; then
    actual_checksum=$(sha256sum "$work_dir/$archive_name" | awk '{ print $1 }')
  elif command -v shasum >/dev/null 2>&1; then
    actual_checksum=$(shasum -a 256 "$work_dir/$archive_name" | awk '{ print $1 }')
  else
    printf 'ghp installer: sha256sum or shasum is required to verify the release archive.\n' >&2; exit 1
  fi
  [[ "$actual_checksum" == "$expected_checksum" ]] || { printf 'ghp installer: release archive checksum does not match.\n' >&2; exit 1; }
  # Older releases accidentally contain a regular archive entry named ".".
  # Ignore it so extraction works with BSD tar as well as GNU tar.
  tar -xzf "$work_dir/$archive_name" -C "$package_dir" --exclude='.'
  if [[ ! -f "$package_dir/ghp.sh" ]]; then
    shell_ref="$requested_version"
    [[ "$shell_ref" != latest ]] || shell_ref=main
    curl -fsSL "https://raw.githubusercontent.com/$repo/$shell_ref/shell/ghp.sh" -o "$package_dir/ghp.sh"
  fi
fi

[[ -s "$package_dir/ghp" && -f "$package_dir/ghp.sh" ]] || { printf 'ghp installer: package is missing the binary or shell integration.\n' >&2; exit 1; }
mkdir -p "$install_dir" "$data_dir"
temporary_binary=$(mktemp "$install_dir/.ghp-install.XXXXXX")
temporary_integration=$(mktemp "$data_dir/.ghp-install.XXXXXX")
trap 'rm -f "$temporary_binary" "$temporary_integration"; rm -rf "$work_dir"' EXIT
cp "$package_dir/ghp" "$temporary_binary"
cp "$package_dir/ghp.sh" "$temporary_integration"
chmod 755 "$temporary_binary"
chmod 644 "$temporary_integration"
mv -f "$temporary_binary" "$install_dir/ghp"
mv -f "$temporary_integration" "$data_dir/ghp.sh"
printf 'Installed ghp to %s/ghp\n' "$install_dir"
printf 'Installed Bash/Zsh integration to %s/ghp.sh\n' "$data_dir"
rc_file=''
case "${SHELL##*/}" in
  zsh) rc_file="$HOME/.zshrc" ;;
  bash)
    if [[ "$(uname -s)" == Darwin ]]; then rc_file="$HOME/.bash_profile"; else rc_file="$HOME/.bashrc"; fi
    ;;
esac
if [[ -n "$rc_file" ]]; then
  touch "$rc_file"
  source_line="source \"$data_dir/ghp.sh\""
  if ! grep -Fqx "$source_line" "$rc_file"; then printf '\n%s\n' "$source_line" >> "$rc_file"; fi
  path_line="export PATH=\"$install_dir:\$PATH\""
  if [[ ":$PATH:" != *":$install_dir:"* ]] && ! grep -Fqx "$path_line" "$rc_file"; then printf '%s\n' "$path_line" >> "$rc_file"; fi
  printf 'Configured %s for ghp and PATH.\n' "$rc_file"
else
  printf 'Add %s to PATH and source %s/ghp.sh in your shell startup file.\n' "$install_dir" "$data_dir"
fi
if command -v codex >/dev/null 2>&1 || command -v claude >/dev/null 2>&1; then
  "$install_dir/ghp" agent setup
else
  printf 'No Codex or Claude Code CLI found. Install one, then run: %s/ghp agent setup\n' "$install_dir"
fi
printf 'Restart your terminal and agent client to load the setup.\n'
