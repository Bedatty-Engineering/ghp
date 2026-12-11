#!/usr/bin/env bash
# Remove the ghp binary and Bash/Zsh integration.
set -euo pipefail
install_dir="${GHP_INSTALL_DIR:-${1:-$HOME/.local/bin}}"
data_dir="${GHP_DATA_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/ghp}"
for target in "$install_dir/ghp" "$data_dir/ghp.sh"; do
  if [[ -f "$target" || -L "$target" ]]; then
    rm -f "$target"
    printf 'Removed %s\n' "$target"
  else
    printf 'Not installed: %s\n' "$target"
  fi
done
