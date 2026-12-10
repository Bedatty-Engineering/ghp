#!/usr/bin/env bash
# Install ghp from this checkout or a versioned GitHub Release package.

set -euo pipefail

readonly repository='Bedatty-Engineering/ghp'
install_dir="${GHP_INSTALL_DIR:-${1:-$HOME/.local/bin}}"
script_dir=$(cd "$(dirname "${BASH_SOURCE[0]:-}")" 2>/dev/null && pwd || true)
source_file="$script_dir/../ghp"
work_dir=$(mktemp -d)
trap 'rm -rf "$work_dir"' EXIT

verify_checksum() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 -c checksums.txt
  elif command -v sha256sum >/dev/null 2>&1; then
    sha256sum -c checksums.txt
  else
    printf 'ghp installer: shasum or sha256sum is required to verify the release.\n' >&2
    return 1
  fi
}

download_release() {
  local version="$1" base_url
  if [[ "$version" == 'latest' ]]; then
    base_url="https://github.com/$repository/releases/latest/download"
  elif [[ "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    base_url="https://github.com/$repository/releases/download/$version"
  else
    printf 'ghp installer: GHP_VERSION must be latest or a stable tag such as v1.2.3.\n' >&2
    return 1
  fi
  command -v curl >/dev/null 2>&1 || {
    printf 'ghp installer: curl is required to download ghp.\n' >&2
    return 1
  }
  curl -fsSL "$base_url/ghp.tar.gz" -o "$work_dir/ghp.tar.gz"
  curl -fsSL "$base_url/checksums.txt" -o "$work_dir/checksums.txt"
  (cd "$work_dir" && verify_checksum)
  tar -xzf "$work_dir/ghp.tar.gz" -C "$work_dir" ghp
}

requested_version="${GHP_VERSION:-}"
if [[ -f "$source_file" && -z "$requested_version" ]]; then
  cp "$source_file" "$work_dir/ghp"
else
  download_release "${requested_version:-latest}"
fi

if [[ ! -s "$work_dir/ghp" ]] || ! head -n 1 "$work_dir/ghp" | grep -q '^#!/usr/bin/env bash$'; then
  printf 'ghp installer: package does not contain a valid ghp executable.\n' >&2
  exit 1
fi
bash -n "$work_dir/ghp"

mkdir -p "$install_dir"
install -m 755 "$work_dir/ghp" "$install_dir/ghp"
printf 'Installed ghp to %s/ghp\n' "$install_dir"
case ":${PATH}:" in
  *":${install_dir}:"*) ;;
  *) printf 'Add this directory to PATH: %s\n' "$install_dir" ;;
esac
