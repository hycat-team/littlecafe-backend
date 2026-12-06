#!/bin/sh
set -eu

SCRIPT_DIR=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
REPO_ROOT=$(CDPATH= cd -- "$SCRIPT_DIR/../.." && pwd)
OPENAPI_DIR="$REPO_ROOT/contracts/openapi"

# OpenAPI `x-error-codes` is the single source of truth for business error codes
# (see littlecafe-docs/api/error-codes.md). ERROR_CODES_FILE is an optional
# legacy index, used only when a caller explicitly sets it.
REGISTRY_FILE=${ERROR_CODES_FILE:-}

code_pattern='(IDENTITY|ORDER|ACTIVITY|WALLET|AI|NOTIFICATION|REPORTING)_[0-9]{4}'

openapi_codes=$(find "$OPENAPI_DIR" -type f \( -name '*.yaml' -o -name '*.yml' \) -exec grep -hoE "$code_pattern" {} + 2>/dev/null | sort -u || true)

if [ -z "$openapi_codes" ]; then
    echo "error-codes-check: no business error codes declared in OpenAPI."
    exit 0
fi

failed=0

for code in $openapi_codes; do
    prefix=${code%_*}
    case "$prefix" in
        IDENTITY|ORDER|ACTIVITY|WALLET|AI|NOTIFICATION|REPORTING) ;;
        *)
            echo "error-codes-check: $code has an unknown prefix" >&2
            failed=1
            ;;
    esac
    case "$code" in
        *_0000)
            echo "error-codes-check: $code must start at 0001" >&2
            failed=1
            ;;
    esac
done

if [ -n "$REGISTRY_FILE" ]; then
    if [ ! -f "$REGISTRY_FILE" ]; then
        echo "error-codes-check: configured registry not found at $REGISTRY_FILE" >&2
        exit 1
    fi

    registry_codes=$(awk -F'|' '/^\| *[A-Z]+_[0-9]{4} *\|/ {gsub(/ /, "", $2); print $2}' "$REGISTRY_FILE" | sort -u)

    for code in $openapi_codes; do
        if ! grep -Eq "^\|[[:space:]]*$code[[:space:]]*\|" "$REGISTRY_FILE"; then
            echo "error-codes-check: $code is used in OpenAPI but missing from $REGISTRY_FILE" >&2
            failed=1
        fi
    done

    for code in $registry_codes; do
        if ! printf '%s\n' "$openapi_codes" | grep -qx "$code"; then
            echo "error-codes-check: $code is registered but not used by any OpenAPI contract" >&2
            failed=1
        fi
    done
fi

if [ "$failed" -ne 0 ]; then
    exit 1
fi

echo "error-codes-check: OpenAPI x-error-codes are valid."
