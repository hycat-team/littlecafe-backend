#!/usr/bin/env bash
# Idempotently ensure every gRPC service has valid server/client certificates.
# Missing, expired, near-expiry or mismatched certificates are re-issued from
# the environment's stable CA. The CA itself is never rotated here.
set -Eeuo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=certs-lib.sh
. "$SCRIPT_DIR/certs-lib.sh"
trap cert_cleanup EXIT

usage() {
  cat >&2 <<'EOF'
usage: ensure-certs.sh --config-json <file> [options]

Options:
  --config-json <file>       docker compose config --format json output
  --certs-dir <dir>          override certificate directory (default: volume mount)
  --changes-file <file>      write changed services/cert paths as TSV
  --renew-before-days <n>    renew certificates expiring within n days (default 30)
  --apply                    write changes (default is dry-run)
  --dry-run                  only report what would change
  --help                     show this help
EOF
  exit 64
}

config_json=""
certs_dir=""
changes_file=""
renew_days=$CERT_DEFAULT_RENEW_DAYS
apply=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --config-json) config_json=${2:-}; shift 2 ;;
    --certs-dir) certs_dir=${2:-}; shift 2 ;;
    --changes-file) changes_file=${2:-}; shift 2 ;;
    --renew-before-days) renew_days=${2:-}; shift 2 ;;
    --apply) apply=1; shift ;;
    --dry-run) apply=0; shift ;;
    --help|-h) usage ;;
    *) cert_die "unknown argument: $1" ;;
  esac
done

[ -n "$config_json" ] || usage
[ -f "$config_json" ] || cert_die "compose config JSON not found: $config_json"
case "$renew_days" in
  ''|*[!0-9]*) cert_die "--renew-before-days must be a non-negative integer" ;;
esac

cert_require_cmd openssl
cert_require_cmd jq

if [ -z "$certs_dir" ]; then
  certs_dir=$(cert_config_certs_dir "$config_json")
fi
case "$certs_dir" in
  /*) ;;
  *) cert_die "certificate directory must be an absolute path: $certs_dir" ;;
esac
[ -d "$certs_dir" ] || cert_die "certificate directory does not exist: $certs_dir"
cert_validate_ca "$certs_dir"
chmod 700 "$certs_dir"
chmod 644 "$certs_dir/ca.crt"
chmod 600 "$certs_dir/ca.key"

if [ -n "$changes_file" ]; then
  changes_dir=$(dirname -- "$changes_file")
  [ -d "$changes_dir" ] || cert_die "changes file directory does not exist: $changes_dir"
  umask 077
  : > "$changes_file"
fi

if command -v flock >/dev/null 2>&1; then
  exec 9>"$certs_dir/.certs.lock"
  flock -n 9 || cert_die "another certificate operation is running in $certs_dir"
else
  cert_warn "flock is not available; continuing without a certificate lock"
fi

declare -A seen=()
changes=0
rows=$(cert_config_rows "$config_json")
if [ -z "$rows" ]; then
  cert_log "no gRPC certificate configuration found"
fi

while IFS=$'\t' read -r service role cert_path key_path ca_path; do
  [ -n "${service:-}" ] || continue
  [ -n "$key_path" ] || cert_die "missing private-key path for ${service}/${role}"
  [ -n "$ca_path" ] || cert_die "missing CA path for ${service}/${role}"

  cert_base=$(cert_container_basename "$cert_path" "${service} ${role} certificate")
  key_base=$(cert_container_basename "$key_path" "${service} ${role} private key")
  ca_base=$(cert_container_basename "$ca_path" "${service} ${role} CA")
  case "$cert_base" in
    *.crt) ;;
    *) cert_die "certificate path must end in .crt: $cert_path" ;;
  esac
  [ "$key_base" = "${cert_base%.crt}.key" ] ||
    cert_die "certificate/key basename mismatch for ${service}/${role}: ${cert_base} vs ${key_base}"
  [ "$ca_base" = "ca.crt" ] ||
    cert_die "CA path must use ca.crt for ${service}/${role}: ${ca_path}"

  case "$role" in
    server|client) ;;
    *) cert_die "unsupported certificate role for ${service}: ${role}" ;;
  esac

  cn=${cert_base%.crt}
  cert_host="${certs_dir}/${cert_base}"
  key_host="${certs_dir}/${key_base}"
  ca_host="${certs_dir}/${ca_base}"
  seen_key="${role}:${cert_host}"
  if [ -n "${seen[$seen_key]:-}" ]; then
    continue
  fi
  seen[$seen_key]=1

  if cert_validate_quiet "$cert_host" "$key_host" "$ca_host" "$cn" "$role" "$renew_days"; then
    cert_fix_permissions "$cert_host" "$key_host" "$certs_dir"
    cert_log "ok ${service} ${role} ${cn}"
    continue
  fi

  if [ "$apply" -eq 0 ]; then
    cert_log "would issue ${service} ${role} ${cn} (missing/expired/invalid)"
  else
    cert_log "issuing ${service} ${role} ${cn}"
    cert_issue_material "$cert_host" "$key_host" "$certs_dir" "$cn" "$role" ||
      cert_die "failed to issue certificate for ${service} ${role}"
  fi

  if [ -n "$changes_file" ]; then
    printf '%s\t%s\t%s\t%s\n' "$service" "$role" "$cert_host" "$key_host" >> "$changes_file"
  fi
  changes=$((changes + 1))
done <<< "$rows"

if [ -n "$changes_file" ]; then
  changed_services=$(cut -f1 "$changes_file" | sort -u | paste -sd, -)
  cert_log "changed services: ${changed_services:-none}"
fi
cert_log "certificate changes: ${changes}"
