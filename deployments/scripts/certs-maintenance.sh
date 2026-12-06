#!/usr/bin/env bash
# Scheduled certificate maintenance: ensure missing/renewed leaf certificates,
# validate them, and restart only the affected services with health/rollback.
set -Eeuo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=certs-lib.sh
. "$SCRIPT_DIR/certs-lib.sh"

usage() {
  cat >&2 <<'EOF'
usage: certs-maintenance.sh <compose-file> <env-file> <deploy-env-file>

Runs ensure-certs.sh (apply), certs-check.sh, and cert-rollout.sh on the VPS.
It shares the deploy lock with deploy-release.sh, so it never races a deploy.
EOF
  exit 64
}

[ "$#" -eq 3 ] || usage
compose_file=$1
env_file=$2
deploy_file=$3
[ -f "$compose_file" ] || cert_die "compose file not found: $compose_file"
[ -f "$env_file" ] || cert_die "env file not found: $env_file"
[ -f "$deploy_file" ] || cert_die "deploy env file not found: $deploy_file"

cert_require_cmd docker
cert_require_cmd jq
cert_require_cmd openssl

if command -v flock >/dev/null 2>&1; then
  exec 9>"${deploy_file}.lock"
  flock -n 9 || cert_die "another deploy or certificate operation is running for ${deploy_file}"
fi

work_dir=$(mktemp -d)
trap 'rm -rf -- "$work_dir"' EXIT
umask 077

dc=(docker compose --env-file "$env_file" --env-file "$deploy_file" -f "$compose_file")
"${dc[@]}" config --format json > "$work_dir/config.json"

bash "$SCRIPT_DIR/ensure-certs.sh" \
  --config-json "$work_dir/config.json" \
  --apply \
  --changes-file "$work_dir/changes.tsv"

bash "$SCRIPT_DIR/certs-check.sh" --config-json "$work_dir/config.json"

if [ -s "$work_dir/changes.tsv" ]; then
  bash "$SCRIPT_DIR/cert-rollout.sh" \
    --compose-file "$compose_file" \
    --env-file "$env_file" \
    --deploy-env-file "$deploy_file" \
    --changes-file "$work_dir/changes.tsv"
else
  cert_log "no certificate changes; nothing to restart"
fi

cert_log "certificate maintenance completed"
