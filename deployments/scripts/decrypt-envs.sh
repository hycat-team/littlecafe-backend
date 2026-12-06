#!/usr/bin/env sh
# Decrypt the SOPS env files into reviewable root files.
#
# Usage:
#   decrypt-envs.sh                 # local, staging, production
#   ENVS="staging" decrypt-envs.sh  # one or more environments
#
# Outputs:
#   local      -> .env
#   staging    -> .env.staging
#   production -> .env.production
#
# The output is rendered in example key order and mode 600. Values are never
# printed. For local development use `make env-local` when .env.local overrides
# must be applied as well.
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/../.." && pwd)
cd "$REPO_ROOT"

ENVS=${ENVS:-"local staging production"}
SOPS_MODE=${SOPS_MODE:-binary}
apply_env="$SCRIPT_DIR/apply-env.sh"

for env in $ENVS; do
  case "$env" in
    local) target=.env ;;
    staging|production) target=".env.${env}" ;;
    *)
      printf 'env-decrypt: unsupported environment: %s\n' "$env" >&2
      exit 64
      ;;
  esac

  enc="deployments/env/${env}.env.enc"
  example="deployments/env/${env}.env.example"
  [ -f "$enc" ] || { printf 'env-decrypt: missing %s\n' "$enc" >&2; exit 1; }
  [ -f "$example" ] || { printf 'env-decrypt: missing %s\n' "$example" >&2; exit 1; }

  SOPS_MODE="$SOPS_MODE" sh "$apply_env" "$enc" "$target" "$example"
  printf 'env-decrypt: %s -> %s\n' "$enc" "$target"
done

if [ -f .env.local ]; then
  printf 'env-decrypt: note: .env contains the raw shared local values; run make env-local-refresh to apply .env.local\n'
fi
