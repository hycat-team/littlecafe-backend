#!/usr/bin/env sh
# Seed the local development admin through the canonical Go CLI.
#
# EMAIL, PASS and NAME are required; the Make target supplies local defaults.
# The database password is read from .env so this script only targets the
# Compose Postgres published on 127.0.0.1.
set -eu

root=$(cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$root"

[ -f .env ] || {
  echo "seed-admin-local: .env not found; run make env-local first" >&2
  exit 1
}

read_env() {
  sed -n "s/^$1=//p" .env | tr -d '\r' | sed -n '1p'
}

db_password=$(read_env COMMERCE_DB_PASSWORD)
[ -n "$db_password" ] || {
  echo "seed-admin-local: COMMERCE_DB_PASSWORD missing from .env" >&2
  exit 1
}

email=${EMAIL:?EMAIL is required}
password=${PASS:?PASS is required}
display_name=${NAME:?NAME is required}

printf 'seed-admin-local: ensuring local admin (local database only)\n'

CONFIG_BASE=configs/base.yaml \
CONFIG_OVERLAY=configs/commerce.yaml \
SERVER_ENV=development \
DB_HOST=127.0.0.1 \
DB_USER=littlecafe_commerce \
DB_PASSWORD="$db_password" \
DB_NAME=littlecafe_commerce \
SEED_ADMIN_EMAIL="$email" \
SEED_ADMIN_PASSWORD="$password" \
SEED_ADMIN_DISPLAY_NAME="$display_name" \
go run ./services/commerce/cmd/seed-admin
