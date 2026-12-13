#!/usr/bin/env bash
# Remove the ghp binary and Bash/Zsh integration.
set -euo pipefail
install_dir="${GHP_INSTALL_DIR:-${1:-$HOME/.local/bin}}"
data_dir="${GHP_DATA_DIR:-${XDG_DATA_HOME:-$HOME/.local/share}/ghp}"
if [[ -x "$install_dir/ghp" ]]; then
  "$install_dir/ghp" agent remove || printf 'Could not remove ghp MCP settings automatically; remove the ghp server from Codex/Claude manually.\n' >&2
fi
for target in "$install_dir/ghp" "$data_dir/ghp.sh"; do
  if [[ -f "$target" || -L "$target" ]]; then
    rm -f "$target"
    printf 'Removed %s\n' "$target"
  else
    printf 'Not installed: %s\n' "$target"
  fi
done

rc_file=''
case "${SHELL##*/}" in
  zsh) rc_file="$HOME/.zshrc" ;;
  bash)
    if [[ "$(uname -s)" == Darwin ]]; then rc_file="$HOME/.bash_profile"; else rc_file="$HOME/.bashrc"; fi
    ;;
esac
if [[ -n "$rc_file" && -f "$rc_file" ]]; then
  source_line="source \"$data_dir/ghp.sh\""
  path_line="export PATH=\"$install_dir:\$PATH\""
  if grep -Fqx "$source_line" "$rc_file" || grep -Fqx "$path_line" "$rc_file"; then
    temporary_rc=$(mktemp "${rc_file}.tmp.XXXXXX")
    grep -Fvx -e "$source_line" -e "$path_line" "$rc_file" > "$temporary_rc" || true
    cat "$temporary_rc" > "$rc_file"
    rm -f "$temporary_rc"
    printf 'Removed ghp setup lines from %s\n' "$rc_file"
  fi
fi
