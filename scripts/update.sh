#!/usr/bin/env bash
# Download a versioned ghp GitHub Release and replace the installed executable atomically.

set -euo pipefail

readonly repository='Bedatty-Engineering/ghp'
install_dir="${GHP_INSTALL_DIR:-${1:-$HOME/.local/bin}}"
target="$install_dir/ghp"
version="${GHP_VERSION:-latest}"

if [[ ! -x "$target" ]]; then
  printf 'ghp updater: no executable found at %s\n' "$target" >&2
  printf 'Install ghp first with scripts/install.sh.\n' >&2
  exit 1
fi

command -v curl >/dev/null 2>&1 || {
  printf 'ghp updater: curl is required to download a release.\n' >&2
  exit 1
}
if [[ "$version" == 'latest' ]]; then
  base_url="https://github.com/$repository/releases/latest/download"
elif [[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  base_url="https://github.com/$repository/releases/download/$version"
else
  printf 'ghp updater: GHP_VERSION must be latest or a stable tag such as v1.2.3.\n' >&2
  exit 1
fi

work_dir=$(mktemp -d "$install_dir/.ghp-update.XXXXXX")
trap 'rm -rf "$work_dir"' EXIT
curl -fsSL "$base_url/ghp.tar.gz" -o "$work_dir/ghp.tar.gz"
curl -fsSL "$base_url/checksums.txt" -o "$work_dir/checksums.txt"
if command -v shasum >/dev/null 2>&1; then
  (cd "$work_dir" && shasum -a 256 -c checksums.txt)
elif command -v sha256sum >/dev/null 2>&1; then
  (cd "$work_dir" && sha256sum -c checksums.txt)
else
  printf 'ghp updater: shasum or sha256sum is required to verify the release.\n' >&2
  exit 1
fi
tar -xzf "$work_dir/ghp.tar.gz" -C "$work_dir" ghp

if [[ ! -s "$work_dir/ghp" ]] || ! head -n 1 "$work_dir/ghp" | grep -q '^#!/usr/bin/env bash$'; then
  printf 'ghp updater: release package does not contain a valid ghp executable.\n' >&2
  exit 1
fi
bash -n "$work_dir/ghp"

if cmp -s "$target" "$work_dir/ghp"; then
  printf 'ghp is already up to date.\n'
  exit 0
fi
chmod 755 "$work_dir/ghp"
mv -f "$work_dir/ghp" "$target"
printf 'Updated ghp at %s\n' "$target"
