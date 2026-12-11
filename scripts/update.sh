#!/usr/bin/env bash
# Update ghp using the same checksum-verified installer.
set -euo pipefail
install_dir="${GHP_INSTALL_DIR:-${1:-$HOME/.local/bin}}"
if [[ ! -x "$install_dir/ghp" ]]; then
  printf 'ghp updater: no executable found at %s/ghp; install ghp first.\n' "$install_dir" >&2
  exit 1
fi
script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
if [[ -f "$script_dir/install.sh" ]]; then
  GHP_INSTALL_DIR="$install_dir" "$script_dir/install.sh"
else
  curl -fsSL https://raw.githubusercontent.com/Bedatty-Engineering/ghp/main/scripts/install.sh |
    GHP_INSTALL_DIR="$install_dir" bash
fi
