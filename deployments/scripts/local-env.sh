#!/usr/bin/env sh
# Materialize the local .env from the shared SOPS file and per-dev overrides.
#
# Usage: local-env.sh [--refresh]
#
# - Decrypts deployments/env/local.env.enc with the developer's age key.
# - Renders .env in deployments/env/local.env.example order, then merges .env.local overrides.
# - Without --refresh, falls back to deployments/env/local.env.example when the shared file or the
#   age key is unavailable: creates .env when missing, leaves it untouched
#   otherwise.
# - With --refresh, an unavailable shared file or key is an error.
#
# Never prints secret values.
set -eu

usage() {
  printf 'usage: local-env.sh [--refresh]\n' >&2
  exit 64
}

fail() { printf 'local-env: %s\n' "$*" >&2; exit 1; }

refresh=0
case "${1:-}" in
  "") ;;
  --refresh) refresh=1 ;;
  *) usage ;;
esac

enc=deployments/env/local.env.enc
example=deployments/env/local.env.example
overlay=.env.local

[ -f "$example" ] || fail "$example not found (run from the repository root)"

script_dir=$(cd "$(dirname "$0")" && pwd)
sops_run="${script_dir}/sops-run.sh"
apply_env="${script_dir}/apply-env.sh"
merge_overlay="${script_dir}/merge-env-overlay.sh"

shared_ready=0
if [ -f "$enc" ]; then
  if SOPS_MODE=${SOPS_MODE:-binary} sh "$sops_run" decrypt \
    --input-type dotenv --output-type dotenv "$enc" >/dev/null 2>&1; then
    shared_ready=1
  fi
fi

if [ "$shared_ready" -eq 1 ]; then
  sh "$apply_env" "$enc" .env "$example"
  sh "$merge_overlay" .env "$overlay" "$example"
  sh scripts/env/check-local-env.sh
  printf 'local-env: refreshed .env from %s\n' "$enc"
  printf 'local-env: machine-specific overrides belong in %s (gitignored)\n' "$overlay"
  exit 0
fi

if [ "$refresh" -eq 1 ]; then
  fail "cannot decrypt $enc; install sops/age and run scripts/env/init-dev-key.*"
fi

if [ -f .env ]; then
  printf 'local-env: %s is unavailable (missing file or no age key); leaving .env untouched\n' "$enc"
  printf 'local-env: run "make env-local-refresh" once the key is granted\n'
  exit 0
fi

cp "$example" .env
printf 'local-env: created .env from %s with placeholder values\n' "$example"
printf 'local-env: run scripts/env/init-dev-key.* and add your public key to .sops.yaml to use the shared sandbox values\n'
