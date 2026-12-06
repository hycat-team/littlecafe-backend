#!/usr/bin/env bash
# Restart only the services whose certificates changed, then verify the stack.
# On a health failure, restore the previous certificate material when available.
set -Eeuo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=certs-lib.sh
. "$SCRIPT_DIR/certs-lib.sh"

usage() {
  cat >&2 <<'EOF'
usage: cert-rollout.sh --compose-file <file> --env-file <file> --deploy-env-file <file> \
  --changes-file <file> [--wait-timeout <seconds>]

--changes-file is the TSV output of ensure-certs.sh:
  service<TAB>role<TAB>cert-path<TAB>key-path
EOF
  exit 64
}

compose_file=""
env_file=""
deploy_file=""
changes_file=""
wait_timeout=180

while [ "$#" -gt 0 ]; do
  case "$1" in
    --compose-file) compose_file=${2:-}; shift 2 ;;
    --env-file) env_file=${2:-}; shift 2 ;;
    --deploy-env-file) deploy_file=${2:-}; shift 2 ;;
    --changes-file) changes_file=${2:-}; shift 2 ;;
    --wait-timeout) wait_timeout=${2:-}; shift 2 ;;
    --help|-h) usage ;;
    *) cert_die "unknown argument: $1" ;;
  esac
done

[ -n "$compose_file" ] || usage
[ -n "$env_file" ] || usage
[ -n "$deploy_file" ] || usage
[ -n "$changes_file" ] || usage
[ -f "$compose_file" ] || cert_die "compose file not found: $compose_file"
[ -f "$env_file" ] || cert_die "env file not found: $env_file"
[ -f "$deploy_file" ] || cert_die "deploy env file not found: $deploy_file"
[ -s "$changes_file" ] || { cert_log "no certificate changes to roll out"; exit 0; }

work_dir=$(mktemp -d)
trap 'rm -rf -- "$work_dir"' EXIT
umask 077

dc=(docker compose --env-file "$env_file" --env-file "$deploy_file" -f "$compose_file")
services=()
while IFS= read -r service; do
  [ -n "$service" ] && services+=("$service")
done < <(cut -f1 "$changes_file" | sort -u)
[ "${#services[@]}" -gt 0 ] || { cert_log "no services to restart"; exit 0; }

cert_log "restarting certificate consumers: ${services[*]}"
"${dc[@]}" up -d --no-deps --force-recreate --wait --wait-timeout "$wait_timeout" "${services[@]}"
"${dc[@]}" up -d --no-deps --force-recreate nginx

"${dc[@]}" config --format json > "$work_dir/config.json"
api_domain=$(jq -r '.services.nginx.environment.API_DOMAIN // empty' "$work_dir/config.json")
https_port=$(jq -r '.services.nginx.environment.HTTPS_PORT // empty' "$work_dir/config.json")
[ -n "$api_domain" ] || cert_die "cannot resolve nginx API_DOMAIN from compose config"
[ -n "$https_port" ] || cert_die "cannot resolve nginx HTTPS_PORT from compose config"

check_health() {
  local attempt
  for attempt in $(seq 1 12); do
    if curl -fsS --max-time 10 \
      --resolve "${api_domain}:${https_port}:127.0.0.1" \
      "https://${api_domain}:${https_port}/api/v1/health" >/dev/null; then
      return 0
    fi
    sleep 5
  done
  return 1
}

if check_health; then
  cert_log "certificate rollout healthy: ${api_domain}:${https_port}"
  exit 0
fi

cert_warn "health check failed after certificate rollout; restoring previous certificate material"
while IFS=$'\t' read -r service role cert_path key_path; do
  [ -n "${service:-}" ] || continue
  if [ -f "${cert_path}.prev" ]; then mv "${cert_path}.prev" "$cert_path"; fi
  if [ -f "${key_path}.prev" ]; then mv "${key_path}.prev" "$key_path"; fi
done < "$changes_file"

"${dc[@]}" up -d --no-deps --force-recreate --wait --wait-timeout "$wait_timeout" "${services[@]}"
"${dc[@]}" up -d --no-deps --force-recreate nginx
if check_health; then
  cert_warn "restored previous certificates and health recovered"
  exit 1
fi
cert_die "health check still failing after restoring previous certificates"
