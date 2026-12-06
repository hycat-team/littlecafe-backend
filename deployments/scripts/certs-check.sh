#!/usr/bin/env bash
# Validate the complete mTLS certificate set for a rendered compose config.
# Read-only: never writes or rotates certificates.
set -Eeuo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=certs-lib.sh
. "$SCRIPT_DIR/certs-lib.sh"

usage() {
  cat >&2 <<'EOF'
usage: certs-check.sh --config-json <file> [options]

Options:
  --config-json <file>   docker compose config --format json output
  --certs-dir <dir>      override certificate directory (default: volume mount)
  --min-days <n>         also fail when a certificate expires within n days
  --help                 show this help
EOF
  exit 64
}

config_json=""
certs_dir=""
min_days=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --config-json) config_json=${2:-}; shift 2 ;;
    --certs-dir) certs_dir=${2:-}; shift 2 ;;
    --min-days) min_days=${2:-}; shift 2 ;;
    --help|-h) usage ;;
    *) cert_die "unknown argument: $1" ;;
  esac
done

[ -n "$config_json" ] || usage
[ -f "$config_json" ] || cert_die "compose config JSON not found: $config_json"
case "$min_days" in
  ''|*[!0-9]*) cert_die "--min-days must be a non-negative integer" ;;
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

failures=0
fail() {
  failures=$((failures + 1))
  printf 'FAIL: %s\n' "$*" >&2
}

cert_validate_ca "$certs_dir"

required_missing=$(cert_config_mtls_required_without_certs "$config_json" || true)
if [ -n "$required_missing" ]; then
  fail "services require mTLS but have no certificate paths: $(printf '%s' "$required_missing" | paste -sd, -)"
fi

declare -A seen=()
rows=$(cert_config_rows "$config_json")
if [ -z "$rows" ]; then
  fail "no gRPC certificate configuration found in compose config"
fi

while IFS=$'\t' read -r service role cert_path key_path ca_path; do
  [ -n "${service:-}" ] || continue
  [ -n "$key_path" ] || { fail "missing private-key path for ${service}/${role}"; continue; }
  [ -n "$ca_path" ] || { fail "missing CA path for ${service}/${role}"; continue; }

  cert_base=$(cert_container_basename "$cert_path" "${service} ${role} certificate")
  key_base=$(cert_container_basename "$key_path" "${service} ${role} private key")
  ca_base=$(cert_container_basename "$ca_path" "${service} ${role} CA")
  case "$cert_base" in
    *.crt) ;;
    *) fail "certificate path must end in .crt: $cert_path"; continue ;;
  esac
  [ "$key_base" = "${cert_base%.crt}.key" ] ||
    { fail "certificate/key basename mismatch for ${service}/${role}: ${cert_base} vs ${key_base}"; continue; }
  [ "$ca_base" = "ca.crt" ] ||
    { fail "CA path must use ca.crt for ${service}/${role}: ${ca_path}"; continue; }

  case "$role" in
    server|client) ;;
    *) fail "unsupported certificate role for ${service}: ${role}"; continue ;;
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

  if error=$(cert_validate_material "$cert_host" "$key_host" "$ca_host" "$cn" "$role" "$min_days" 2>&1); then
    continue
  fi
  fail "${service} ${role} ${cn}: ${error}"
done <<< "$rows"

if [ "$failures" -ne 0 ]; then
  cert_die "certificate validation failed with ${failures} issue(s)"
fi
cert_log "all mTLS certificates are valid"
