#!/usr/bin/env bash
# Self-test for the mTLS certificate lifecycle scripts. Uses a temporary CA and
# a rendered-compose fixture; never touches a real environment or Docker.
set -Eeuo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "$0")" && pwd)
SCRIPTS_DIR=$(cd -- "$SCRIPT_DIR/.." && pwd)
# shellcheck source=../certs-lib.sh
. "$SCRIPTS_DIR/certs-lib.sh"

tmp_dir=$(mktemp -d)
cleanup() { rm -rf -- "$tmp_dir"; }
trap cleanup EXIT
umask 077

certs_dir="$tmp_dir/certs"
config="$tmp_dir/config.json"
config_extra="$tmp_dir/config-extra.json"
mkdir -p "$certs_dir"
chmod 700 "$certs_dir"

fail() {
  printf 'FAIL: %s\n' "$*" >&2
  exit 1
}

assert_file() {
  [ -f "$1" ] || fail "missing file: $1"
}

assert_change() {
  [ -s "$1" ] || fail "expected certificate changes in $1"
}

assert_no_change() {
  [ ! -s "$1" ] || fail "expected no certificate changes in $1: $(cat "$1")"
}

cat > "$config" <<'JSON'
{
  "services": {
    "commerce": {
      "environment": {
        "GRPC_TLS_CA_FILE": "/run/littlecafe/certs/ca.crt",
        "GRPC_TLS_CERT_FILE": "/run/littlecafe/certs/commerce.crt",
        "GRPC_TLS_KEY_FILE": "/run/littlecafe/certs/commerce.key"
      }
    },
    "platform": {
      "environment": {
        "GRPC_TLS_CA_FILE": "/run/littlecafe/certs/ca.crt",
        "GRPC_TLS_CERT_FILE": "/run/littlecafe/certs/platform.crt",
        "GRPC_TLS_KEY_FILE": "/run/littlecafe/certs/platform.key",
        "GRPC_CLIENT_TLS_CA_FILE": "/run/littlecafe/certs/ca.crt",
        "GRPC_CLIENT_TLS_CERT_FILE": "/run/littlecafe/certs/platform-client.crt",
        "GRPC_CLIENT_TLS_KEY_FILE": "/run/littlecafe/certs/platform-client.key"
      }
    }
  }
}
JSON

cert_log "bootstrap test CA"
bash "$SCRIPTS_DIR/bootstrap-ca.sh" "$certs_dir"
assert_file "$certs_dir/ca.crt"
assert_file "$certs_dir/ca.key"

cert_log "ensure initial certificates"
bash "$SCRIPTS_DIR/ensure-certs.sh" \
  --config-json "$config" \
  --certs-dir "$certs_dir" \
  --apply \
  --changes-file "$tmp_dir/changes-initial.tsv"
assert_change "$tmp_dir/changes-initial.tsv"
assert_file "$certs_dir/commerce.crt"
assert_file "$certs_dir/commerce.key"
assert_file "$certs_dir/platform.crt"
assert_file "$certs_dir/platform-client.crt"

[ "$(cert_subject_cn "$certs_dir/commerce.crt")" = "commerce" ] || fail "wrong commerce CN"
[ "$(cert_subject_cn "$certs_dir/platform-client.crt")" = "platform-client" ] || fail "wrong platform client CN"
openssl x509 -in "$certs_dir/commerce.crt" -noout -ext extendedKeyUsage | grep -q 'TLS Web Server Authentication' ||
  fail "commerce missing serverAuth"
openssl x509 -in "$certs_dir/platform-client.crt" -noout -ext extendedKeyUsage | grep -q 'TLS Web Client Authentication' ||
  fail "platform-client missing clientAuth"
openssl x509 -in "$certs_dir/platform-client.crt" -noout -ext subjectAltName | grep -q 'DNS:platform-client.littlecafe.internal' ||
  fail "platform-client missing internal SAN"

cert_log "ensure is idempotent"
commerce_sha_before=$(sha256sum "$certs_dir/commerce.crt" | cut -d' ' -f1)
bash "$SCRIPTS_DIR/ensure-certs.sh" \
  --config-json "$config" \
  --certs-dir "$certs_dir" \
  --apply \
  --changes-file "$tmp_dir/changes-idempotent.tsv"
assert_no_change "$tmp_dir/changes-idempotent.tsv"
commerce_sha_after=$(sha256sum "$certs_dir/commerce.crt" | cut -d' ' -f1)
[ "$commerce_sha_before" = "$commerce_sha_after" ] || fail "idempotent ensure reissued a valid cert"

cert_log "new gRPC service receives a server certificate"
jq '.services.experience = {
  "environment": {
    "GRPC_TLS_CA_FILE": "/run/littlecafe/certs/ca.crt",
    "GRPC_TLS_CERT_FILE": "/run/littlecafe/certs/experience.crt",
    "GRPC_TLS_KEY_FILE": "/run/littlecafe/certs/experience.key"
  }
}' "$config" > "$config_extra"
bash "$SCRIPTS_DIR/ensure-certs.sh" \
  --config-json "$config_extra" \
  --certs-dir "$certs_dir" \
  --apply \
  --changes-file "$tmp_dir/changes-extra.tsv"
assert_change "$tmp_dir/changes-extra.tsv"
assert_file "$certs_dir/experience.crt"
[ "$(cert_subject_cn "$certs_dir/experience.crt")" = "experience" ] || fail "wrong experience CN"

cert_log "near-expiry certificates are renewed"
commerce_sha_before=$(sha256sum "$certs_dir/commerce.crt" | cut -d' ' -f1)
bash "$SCRIPTS_DIR/ensure-certs.sh" \
  --config-json "$config_extra" \
  --certs-dir "$certs_dir" \
  --renew-before-days 100 \
  --apply \
  --changes-file "$tmp_dir/changes-renew.tsv"
assert_change "$tmp_dir/changes-renew.tsv"
commerce_sha_after=$(sha256sum "$certs_dir/commerce.crt" | cut -d' ' -f1)
[ "$commerce_sha_before" != "$commerce_sha_after" ] || fail "near-expiry cert was not renewed"

cert_log "wrong CN is replaced"
cp "$certs_dir/commerce.crt" "$certs_dir/platform-client.crt"
cp "$certs_dir/commerce.key" "$certs_dir/platform-client.key"
bash "$SCRIPTS_DIR/ensure-certs.sh" \
  --config-json "$config_extra" \
  --certs-dir "$certs_dir" \
  --apply \
  --changes-file "$tmp_dir/changes-wrong-cn.tsv"
assert_change "$tmp_dir/changes-wrong-cn.tsv"
[ "$(cert_subject_cn "$certs_dir/platform-client.crt")" = "platform-client" ] || fail "wrong CN was not replaced"

cert_log "checker accepts the complete set"
bash "$SCRIPTS_DIR/certs-check.sh" --config-json "$config_extra" --certs-dir "$certs_dir"

cert_log "checker rejects a corrupted certificate"
printf 'not a certificate\n' > "$certs_dir/commerce.crt"
if bash "$SCRIPTS_DIR/certs-check.sh" --config-json "$config_extra" --certs-dir "$certs_dir"; then
  fail "checker accepted a corrupted certificate"
fi
bash "$SCRIPTS_DIR/ensure-certs.sh" \
  --config-json "$config_extra" \
  --certs-dir "$certs_dir" \
  --apply \
  --changes-file "$tmp_dir/changes-repair.tsv"
bash "$SCRIPTS_DIR/certs-check.sh" --config-json "$config_extra" --certs-dir "$certs_dir"

cert_log "missing CA fails closed"
mv "$certs_dir/ca.crt" "$tmp_dir/ca.crt"
mv "$certs_dir/ca.key" "$tmp_dir/ca.key"
if bash "$SCRIPTS_DIR/ensure-certs.sh" --config-json "$config_extra" --certs-dir "$certs_dir" --apply; then
  fail "ensure succeeded without a CA"
fi

cert_log "all certificate lifecycle tests passed"
