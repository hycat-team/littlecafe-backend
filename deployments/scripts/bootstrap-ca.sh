#!/usr/bin/env bash
# Bootstrap the per-environment private CA once. Normal certificate issuance
# and renewal is handled by ensure-certs.sh using this stable CA.
set -Eeuo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "$0")" && pwd)
# shellcheck source=certs-lib.sh
. "$SCRIPT_DIR/certs-lib.sh"
trap cert_cleanup EXIT

usage() {
  cat >&2 <<'EOF'
usage: bootstrap-ca.sh <absolute-certs-dir>

Creates ca.crt/ca.key if the directory has no CA yet. Existing CA material is
never overwritten; use rotate-mtls-certs.sh for a planned CA rotation.
EOF
  exit 64
}

[ "$#" -eq 1 ] || usage
certs_dir=$1
case "$certs_dir" in
  /*) ;;
  *) cert_die "certificate directory must be an absolute path: $certs_dir" ;;
esac

cert_require_cmd openssl
if [ -e "$certs_dir/ca.crt" ] || [ -e "$certs_dir/ca.key" ]; then
  cert_die "CA already exists in $certs_dir; refusing to overwrite it"
fi

mkdir -p -- "$certs_dir"
chmod 700 "$certs_dir"
umask 077

openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 \
  -out "$certs_dir/ca.key" >/dev/null 2>&1 || cert_die "failed to generate CA private key"
openssl req -x509 -new -sha256 -key "$certs_dir/ca.key" \
  -days "$CA_DEFAULT_DAYS" \
  -subj "/O=LittleCafe/CN=LittleCafe Private CA" \
  -out "$certs_dir/ca.crt" >/dev/null 2>&1 || cert_die "failed to generate CA certificate"

chmod 600 "$certs_dir/ca.key"
chmod 644 "$certs_dir/ca.crt"
chmod 700 "$certs_dir"

cert_log "CA created in $certs_dir"
openssl x509 -in "$certs_dir/ca.crt" -noout -subject -issuer -dates
cert_log "certificate fingerprint: $(openssl x509 -in "$certs_dir/ca.crt" -noout -fingerprint -sha256 | cut -d= -f2)"
