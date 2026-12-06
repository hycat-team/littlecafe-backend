#!/usr/bin/env sh
# Validate encrypted env files without decrypting them.
#
# Checks:
# - every key documented in the example file exists in the encrypted file;
# - no unexpected extra keys;
# - the key order matches the example file (new keys must be inserted in their
#   section, never appended at the end);
# - no duplicate keys;
# - no CR bytes;
# - SOPS metadata is present.
#
# Templates live next to the encrypted files:
# deployments/env/<env>.env.example.
#
# Run from the repository root. No age key is required.
set -eu

ENV_DIR=${ENV_DIR:-deployments/env}
ENVS=${ENVS:-"local production staging"}

fail() { printf 'env-check: %s\n' "$*" >&2; exit 1; }

extract_keys() {
  grep -aoE '^[A-Za-z_][A-Za-z0-9_]*=' "$1" | sed 's/=$//' | grep -v '^sops_'
}

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

status=0
for env in $ENVS; do
  enc="${ENV_DIR}/${env}.env.enc"
  example="${ENV_DIR}/${env}.env.example"

  [ -f "$enc" ] || fail "missing encrypted file: $enc"
  [ -f "$example" ] || fail "missing example file: $example"

  if LC_ALL=C grep -q "$(printf '\r')" "$enc"; then
    fail "$enc contains CR bytes; commit with LF endings"
  fi

  if ! grep -q '^sops_mac=' "$enc"; then
    fail "$enc has no SOPS metadata (not encrypted?)"
  fi

  extract_keys "$enc" >"$tmp/enc.${env}"
  extract_keys "$example" >"$tmp/example.${env}"

  enc_dups=$(sort "$tmp/enc.${env}" | uniq -d)
  if [ -n "$enc_dups" ]; then
    printf 'env-check: %s has duplicate keys:\n%s\n' "$enc" "$enc_dups" >&2
    status=1
  fi
  example_dups=$(sort "$tmp/example.${env}" | uniq -d)
  if [ -n "$example_dups" ]; then
    printf 'env-check: %s has duplicate keys:\n%s\n' "$example" "$example_dups" >&2
    status=1
  fi

  if ! diff -u "$tmp/example.${env}" "$tmp/enc.${env}" >"$tmp/diff.${env}"; then
    printf 'env-check: %s does not match %s (missing/extra keys or wrong order):\n' "$enc" "$example" >&2
    cat "$tmp/diff.${env}" >&2
    status=1
  fi

  printf 'env-check: %s OK (%s keys)\n' "$enc" "$(grep -c . "$tmp/enc.${env}" || true)"
done

[ "$status" -eq 0 ] || exit 1
