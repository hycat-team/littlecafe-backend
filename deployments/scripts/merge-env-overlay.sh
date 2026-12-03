#!/usr/bin/env sh
# Merge per-developer overrides into a generated dotenv file.
#
# Usage: merge-env-overlay.sh <target-file> <overlay-file> [example-file]
#
# - The overlay may be absent; a missing overlay is a no-op.
# - Every overlay key must be documented in the example file (default:
#   deployments/env/local.env.example), so typos fail instead of being ignored.
# - Overlay lines that are not KEY=VALUE (comments, blank lines) are ignored.
# - Values replace the target values in place; order and comments stay.
# - The target is replaced atomically with mode 600; values are never printed.
set -eu

usage() {
  printf 'usage: merge-env-overlay.sh <target-file> <overlay-file> [example-file]\n' >&2
  exit 64
}

fail() { printf 'merge-env-overlay: %s\n' "$*" >&2; exit 1; }

[ "$#" -ge 2 ] || usage

target=$1
overlay=$2
example=${3:-deployments/env/local.env.example}

[ -f "$target" ] || fail "target not found: $target"
[ -f "$example" ] || fail "example not found: $example"

# No overlay file means nothing to do.
[ -f "$overlay" ] || exit 0

if ! tr -d '\r' <"$overlay" | cmp -s - "$overlay"; then
  fail "$overlay contains CR bytes; save it with LF endings"
fi

if grep -q '^sops_' "$overlay"; then
  fail "$overlay contains SOPS metadata keys"
fi

key_re='^[A-Za-z_][A-Za-z0-9_]*='
extract_keys() { grep -aoE "$key_re" "$1" | sed 's/=$//' | sort -u; }

tmp=$(mktemp -d)
merged=""
cleanup() { rm -rf "$tmp"; [ -z "$merged" ] || rm -f "$merged"; }
trap cleanup EXIT

extract_keys "$overlay" >"$tmp/overlay.keys"
extract_keys "$example" >"$tmp/example.keys"

unknown=$(comm -23 "$tmp/overlay.keys" "$tmp/example.keys")
if [ -n "$unknown" ]; then
  printf 'merge-env-overlay: %s has keys not documented in %s:\n%s\n' \
    "$overlay" "$example" "$unknown" >&2
  exit 1
fi

duplicates=$(grep -aoE "$key_re" "$overlay" | sed 's/=$//' | sort | uniq -d)
if [ -n "$duplicates" ]; then
  printf 'merge-env-overlay: %s declares keys more than once:\n%s\n' \
    "$overlay" "$duplicates" >&2
  exit 1
fi

target_dir=$(cd "$(dirname "$target")" && pwd)
umask 077
merged=$(mktemp "${target_dir}/.envmerge.XXXXXX")

# shellcheck disable=SC2016
OVERLAY_FILE=$overlay awk '
  function fail(msg) {
    printf "merge-env-overlay: %s\n", msg > "/dev/stderr"
    exit 1
  }
  BEGIN {
    overlay = ENVIRON["OVERLAY_FILE"]
    while ((getline line < overlay) > 0) {
      sub(/\r$/, "", line)
      if (line ~ /^[A-Za-z_][A-Za-z0-9_]*=/) {
        eq = index(line, "=")
        ov[substr(line, 1, eq - 1)] = substr(line, eq + 1)
      }
    }
    close(overlay)
  }
  {
    line = $0
    sub(/\r$/, "", line)
    if (line ~ /^[A-Za-z_][A-Za-z0-9_]*=/) {
      eq = index(line, "=")
      key = substr(line, 1, eq - 1)
      if (key in ov) {
        print key "=" ov[key]
        seen[key] = 1
      } else {
        print line
      }
    } else {
      print line
    }
  }
  END {
    for (key in ov) {
      if (!(key in seen)) {
        fail("key not found in target: " key)
      }
    }
  }
' "$target" >"$merged" || exit 1

chmod 600 "$merged" 2>/dev/null || true
mv "$merged" "$target"
merged=""

printf 'merge-env-overlay: applied %s override(s) from %s\n' \
  "$(wc -l <"$tmp/overlay.keys" | tr -d ' ')" "$overlay"
