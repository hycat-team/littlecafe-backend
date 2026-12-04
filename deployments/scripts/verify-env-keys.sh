#!/usr/bin/env sh
# Report which SOPS environments the current machine can decrypt.
#
# Usage:
#   verify-env-keys.sh                 # informational: print all three
#   ENV=staging verify-env-keys.sh     # strict for one environment
#
# Never prints secret values or decrypted content.
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/../.." && pwd)
cd "$REPO_ROOT"

SOPS_MODE=${SOPS_MODE:-binary}
if [ -n "${ENV:-}" ]; then
  ENVS=$ENV
  strict=1
else
  ENVS=${ENVS:-"local staging production"}
  strict=0
fi

sops_run="$SCRIPT_DIR/sops-run.sh"
status=0

for env in $ENVS; do
  enc="deployments/env/${env}.env.enc"
  if [ ! -f "$enc" ]; then
    printf '%s: MISSING FILE\n' "$env"
    status=1
    continue
  fi
  if SOPS_MODE="$SOPS_MODE" sh "$sops_run" decrypt \
    --input-type dotenv --output-type dotenv "$enc" >/dev/null 2>&1; then
    printf '%s: OK\n' "$env"
  else
    printf '%s: NO KEY\n' "$env"
    status=1
  fi
done

if [ "$strict" -eq 1 ]; then
  exit "$status"
fi
exit 0
