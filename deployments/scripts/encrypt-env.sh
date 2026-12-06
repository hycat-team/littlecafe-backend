#!/usr/bin/env sh
# Encrypt a root plaintext env file back into its committed SOPS file.
#
# Usage:
#   ENV=staging encrypt-env.sh
#   ENV=production encrypt-env.sh
#   ENV=local encrypt-env.sh
#
# The plaintext source is .env (local) or .env.<env> (staging/production).
# It must match deployments/env/<env>.env.example key-for-key and in the same
# order. Values are never printed.
set -eu

usage() {
  printf 'usage: ENV=local|staging|production encrypt-env.sh\n' >&2
  exit 64
}

fail() {
  printf 'env-encrypt: %s\n' "$*" >&2
  exit 1
}

ENV=${ENV:-}
[ -n "$ENV" ] || usage

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/../.." && pwd)
cd "$REPO_ROOT"

case "$ENV" in
  local) plain=.env ;;
  staging|production) plain=".env.${ENV}" ;;
  *) usage ;;
esac

example="deployments/env/${ENV}.env.example"
enc="deployments/env/${ENV}.env.enc"
[ -f "$plain" ] || fail "missing plaintext source: $plain"
[ -f "$example" ] || fail "missing example: $example"

if [ "$ENV" = "local" ] && [ -f .env.local ] && [ "${ALLOW_LOCAL_OVERRIDES:-false}" != "true" ]; then
  fail ".env.local exists; run make env-decrypt ENV=local first or set ALLOW_LOCAL_OVERRIDES=true"
fi

if ! tr -d '\r' <"$plain" | cmp -s - "$plain"; then
  fail "$plain contains CR bytes; save it with LF endings"
fi
if grep -q '^sops_' "$plain"; then
  fail "$plain contains SOPS metadata keys"
fi

key_re='^[A-Za-z_][A-Za-z0-9_]*='
extract_keys() { grep -aoE "$key_re" "$1" | sed 's/=$//'; }

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

extract_keys "$example" >"$tmp/example.keys"
extract_keys "$plain" >"$tmp/plain.keys"

if ! diff -u "$tmp/example.keys" "$tmp/plain.keys" >"$tmp/keys.diff"; then
  printf 'env-encrypt: %s does not match %s (missing/extra keys or wrong order):\n' "$plain" "$example" >&2
  cat "$tmp/keys.diff" >&2
  exit 1
fi

duplicates=$(sort "$tmp/plain.keys" | uniq -d)
if [ -n "$duplicates" ]; then
  printf 'env-encrypt: %s has duplicate keys:\n%s\n' "$plain" "$duplicates" >&2
  exit 1
fi

tmp_enc="${enc}.tmp.$$"
cleanup() { rm -rf "$tmp"; rm -f "$tmp_enc"; }
trap cleanup EXIT

SOPS_MODE=${SOPS_MODE:-binary} sh "$SCRIPT_DIR/sops-run.sh" \
  encrypt --input-type dotenv --output-type dotenv \
  --filename-override "$enc" "$plain" >"$tmp_enc"

chmod 600 "$tmp_enc" 2>/dev/null || true
mv "$tmp_enc" "$enc"
printf 'env-encrypt: wrote %s (%s keys)\n' "$enc" "$(grep -c . "$tmp/plain.keys" || true)"
