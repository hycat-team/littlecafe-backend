#!/usr/bin/env bash
# Shared helpers for LittleCafe mTLS certificate lifecycle automation.
# These functions are sourced by bootstrap/ensure/check scripts; they never
# print private key material.

CERT_CONTAINER_DIR="/run/littlecafe/certs"
CERT_DEFAULT_DAYS="${LITTLECAFE_CERT_DAYS:-90}"
CA_DEFAULT_DAYS="${LITTLECAFE_CA_DAYS:-3650}"
CERT_DEFAULT_RENEW_DAYS="${LITTLECAFE_RENEW_BEFORE_DAYS:-30}"

CERT_TMP_DIRS=()

cert_log() { printf '==> %s\n' "$*"; }
cert_warn() { printf 'WARN: %s\n' "$*" >&2; }
cert_die() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

cert_cleanup() {
  local dir
  for dir in "${CERT_TMP_DIRS[@]:-}"; do
    if [ -n "$dir" ]; then
      rm -rf -- "$dir"
    fi
  done
}

cert_require_cmd() {
  command -v "$1" >/dev/null 2>&1 || cert_die "required command not found: $1"
}

cert_config_certs_dir() {
  local json=$1 sources count
  sources=$(jq -r --arg target "$CERT_CONTAINER_DIR" \
    '[.services[]?.volumes[]? | select(.target == $target) | .source] | unique | .[]' "$json")
  count=$(printf '%s\n' "$sources" | sed '/^$/d' | wc -l | tr -d ' ')
  [ "$count" -ge 1 ] || cert_die "no ${CERT_CONTAINER_DIR} volume found in compose config"
  [ "$count" -eq 1 ] || cert_die "multiple ${CERT_CONTAINER_DIR} volume sources found in compose config"
  printf '%s\n' "$sources" | sed -n '1p'
}

cert_config_rows() {
  local json=$1
  jq -r '
    def envmap:
      if type == "object" then .
      elif type == "array" then map(split("=") | {key: .[0], value: (.[1:] | join("="))}) | from_entries
      else {} end;
    .services | to_entries[] |
    .key as $svc |
    ((.value.environment // {}) | envmap) as $env |
    [
      {role:"server", cert:($env.GRPC_TLS_CERT_FILE // ""), key:($env.GRPC_TLS_KEY_FILE // ""), ca:($env.GRPC_TLS_CA_FILE // "")},
      {role:"client", cert:($env.GRPC_CLIENT_TLS_CERT_FILE // ""), key:($env.GRPC_CLIENT_TLS_KEY_FILE // ""), ca:($env.GRPC_CLIENT_TLS_CA_FILE // "")}
    ][] |
    select(.cert != "") |
    [$svc, .role, .cert, .key, .ca] | @tsv
  ' "$json"
}

cert_config_mtls_required_without_certs() {
  local json=$1
  jq -r '
    def envmap:
      if type == "object" then .
      elif type == "array" then map(split("=") | {key: .[0], value: (.[1:] | join("="))}) | from_entries
      else {} end;
    .services | to_entries[] |
    ((.value.environment // {}) | envmap) as $env |
    select(($env.GRPC_MTLS_REQUIRED // "") == "true") |
    select((($env.GRPC_TLS_CERT_FILE // "") == "") and (($env.GRPC_CLIENT_TLS_CERT_FILE // "") == "")) |
    .key
  ' "$json"
}

cert_container_basename() {
  local path=$1 label=$2 base
  case "$path" in
    "$CERT_CONTAINER_DIR"/*) ;;
    *) cert_die "${label} path must be under ${CERT_CONTAINER_DIR}: ${path}" ;;
  esac
  base=$(basename -- "$path")
  case "$base" in
    ""|.*|*[!A-Za-z0-9._-]*) cert_die "invalid ${label} basename: ${path}" ;;
  esac
  printf '%s\n' "$base"
}

cert_validate_ca() {
  local dir=$1 mode cert_pub key_pub
  [ -f "$dir/ca.crt" ] || cert_die "CA certificate missing: $dir/ca.crt"
  [ -f "$dir/ca.key" ] || cert_die "CA private key missing: $dir/ca.key"
  openssl x509 -in "$dir/ca.crt" -noout -checkend 0 >/dev/null 2>&1 || cert_die "CA certificate is expired"
  cert_pub=$(openssl x509 -in "$dir/ca.crt" -noout -pubkey 2>/dev/null) || cert_die "cannot read CA certificate"
  key_pub=$(openssl pkey -in "$dir/ca.key" -pubout 2>/dev/null) || cert_die "cannot read CA private key"
  [ "$cert_pub" = "$key_pub" ] || cert_die "CA certificate and private key do not match"
  mode=$(stat -c '%a' "$dir/ca.key")
  if (( (8#$mode & 077) != 0 )); then
    cert_die "CA private key permissions are too open (${mode}); expected 600"
  fi
}

cert_subject_cn() {
  local cert=$1
  openssl x509 -in "$cert" -noout -subject -nameopt RFC2253 2>/dev/null |
    sed -n 's/^subject=//p' |
    sed -n 's/.*CN=\([^,]*\).*/\1/p'
}

cert_validate_material() {
  local cert=$1 key=$2 ca=$3 cn=$4 role=$5 min_days=${6:-0}
  local actual_cn eku san cert_pub key_pub cert_mode key_mode

  [ -f "$ca" ] || { echo "missing CA certificate: $ca" >&2; return 1; }
  [ -f "$cert" ] || { echo "missing certificate: $cert" >&2; return 1; }
  [ -f "$key" ] || { echo "missing private key: $key" >&2; return 1; }

  openssl x509 -in "$cert" -noout -checkend $((min_days * 86400)) >/dev/null 2>&1 ||
    { echo "certificate expired or expires within ${min_days} days: $cert" >&2; return 1; }
  openssl verify -CAfile "$ca" "$cert" >/dev/null 2>&1 ||
    { echo "certificate is not signed by the configured CA: $cert" >&2; return 1; }

  actual_cn=$(cert_subject_cn "$cert")
  [ "$actual_cn" = "$cn" ] ||
    { echo "certificate CN mismatch for $cert: got '${actual_cn}', want '${cn}'" >&2; return 1; }

  eku=$(openssl x509 -in "$cert" -noout -ext extendedKeyUsage 2>/dev/null || true)
  case "$role" in
    server)
      printf '%s' "$eku" | grep -q 'TLS Web Server Authentication' ||
        { echo "certificate is missing serverAuth EKU: $cert" >&2; return 1; }
      ;;
    client)
      printf '%s' "$eku" | grep -q 'TLS Web Client Authentication' ||
        { echo "certificate is missing clientAuth EKU: $cert" >&2; return 1; }
      ;;
    *) cert_die "unknown certificate role: $role" ;;
  esac

  san=$(openssl x509 -in "$cert" -noout -ext subjectAltName 2>/dev/null || true)
  printf '%s' "$san" | grep -q "DNS:${cn}" ||
    { echo "certificate is missing SAN DNS:${cn}: $cert" >&2; return 1; }
  if [ "$role" = "server" ]; then
    printf '%s' "$san" | grep -q "DNS:${cn}.littlecafe.internal" ||
      { echo "certificate is missing SAN DNS:${cn}.littlecafe.internal: $cert" >&2; return 1; }
  fi

  cert_pub=$(openssl x509 -in "$cert" -noout -pubkey 2>/dev/null) ||
    { echo "cannot read certificate public key: $cert" >&2; return 1; }
  key_pub=$(openssl pkey -in "$key" -pubout 2>/dev/null) ||
    { echo "cannot read private key: $key" >&2; return 1; }
  [ "$cert_pub" = "$key_pub" ] ||
    { echo "certificate and private key do not match: $cert" >&2; return 1; }

  key_mode=$(stat -c '%a' "$key")
  if (( (8#$key_mode & 077) != 0 )); then
    echo "private key permissions are too open (${key_mode}): $key" >&2
    return 1
  fi
  cert_mode=$(stat -c '%a' "$cert")
  if (( (8#$cert_mode & 022) != 0 )); then
    echo "certificate permissions allow group/world write (${cert_mode}): $cert" >&2
    return 1
  fi
  return 0
}

cert_validate_quiet() {
  cert_validate_material "$@" 2>/dev/null
}

cert_fix_permissions() {
  local cert=$1 key=$2 dir=$3
  if [ -d "$dir" ]; then chmod 700 "$dir"; fi
  if [ -f "$cert" ]; then chmod 644 "$cert"; fi
  if [ -f "$key" ]; then chmod 600 "$key"; fi
  if [ -f "${cert}.prev" ]; then chmod 644 "${cert}.prev"; fi
  if [ -f "${key}.prev" ]; then chmod 600 "${key}.prev"; fi
  if [ -f "${dir}/ca.crt" ]; then chmod 644 "${dir}/ca.crt"; fi
  if [ -f "${dir}/ca.key" ]; then chmod 600 "${dir}/ca.key"; fi
  return 0
}

cert_issue_material() {
  local cert_out=$1 key_out=$2 ca_dir=$3 cn=$4 role=$5
  local cert_dir tmpdir ext
  cert_dir=$(dirname -- "$cert_out")
  [ -d "$cert_dir" ] || cert_die "certificate directory does not exist: $cert_dir"
  [ -f "$ca_dir/ca.crt" ] && [ -f "$ca_dir/ca.key" ] || cert_die "CA material missing in $ca_dir"

  tmpdir=$(mktemp -d "${cert_dir}/.tmp.XXXXXX") || cert_die "cannot create temporary directory in $cert_dir"
  CERT_TMP_DIRS+=("$tmpdir")
  umask 077

  openssl genpkey -algorithm EC -pkeyopt ec_paramgen_curve:P-256 \
    -out "$tmpdir/key.pem" >/dev/null 2>&1 || cert_die "failed to generate private key for $cn"
  openssl req -new -sha256 -key "$tmpdir/key.pem" -subj "/O=LittleCafe/CN=$cn" \
    -out "$tmpdir/request.csr" >/dev/null 2>&1 || cert_die "failed to create CSR for $cn"

  if [ "$role" = "server" ]; then
    ext="basicConstraints=critical,CA:FALSE
keyUsage=critical,digitalSignature,keyAgreement
extendedKeyUsage=serverAuth
subjectAltName=DNS:${cn},DNS:${cn}.littlecafe.internal"
  else
    ext="basicConstraints=critical,CA:FALSE
keyUsage=critical,digitalSignature,keyAgreement
extendedKeyUsage=clientAuth
subjectAltName=DNS:${cn}.littlecafe.internal"
  fi
  printf '%s\n' "$ext" > "$tmpdir/extensions.cnf"

  openssl x509 -req -sha256 -in "$tmpdir/request.csr" \
    -CA "$ca_dir/ca.crt" -CAkey "$ca_dir/ca.key" \
    -CAserial "$ca_dir/ca.srl" -CAcreateserial \
    -days "$CERT_DEFAULT_DAYS" -extfile "$tmpdir/extensions.cnf" \
    -out "$tmpdir/cert.pem" >/dev/null 2>&1 || cert_die "failed to sign certificate for $cn"

  if [ -f "$cert_out" ]; then cp -p "$cert_out" "${cert_out}.prev"; fi
  if [ -f "$key_out" ]; then cp -p "$key_out" "${key_out}.prev"; fi

  mv "$tmpdir/cert.pem" "$cert_out"
  chmod 644 "$cert_out"
  mv "$tmpdir/key.pem" "$key_out"
  chmod 600 "$key_out"
  chmod 644 "$ca_dir/ca.crt"
  chmod 600 "$ca_dir/ca.key"
  if [ -f "$ca_dir/ca.srl" ]; then chmod 644 "$ca_dir/ca.srl"; fi

  if ! cert_validate_quiet "$cert_out" "$key_out" "$ca_dir/ca.crt" "$cn" "$role" 0; then
    cert_warn "issued certificate failed validation for $cn; restoring previous material"
    if [ -f "${cert_out}.prev" ]; then mv "${cert_out}.prev" "$cert_out"; else rm -f "$cert_out"; fi
    if [ -f "${key_out}.prev" ]; then mv "${key_out}.prev" "$key_out"; else rm -f "$key_out"; fi
    return 1
  fi

  cert_log "issued ${role} certificate cn=${cn} expires=$(openssl x509 -in "$cert_out" -noout -enddate | cut -d= -f2) fingerprint=$(openssl x509 -in "$cert_out" -noout -fingerprint -sha256 | cut -d= -f2)"
  return 0
}
