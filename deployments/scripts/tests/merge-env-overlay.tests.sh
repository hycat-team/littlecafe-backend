#!/usr/bin/env bash
# Tests for merge-env-overlay.sh. No age key or sops install is required.
set -eu

root=$(cd "$(dirname "$0")/../../.." && pwd)
script="$root/deployments/scripts/merge-env-overlay.sh"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }

cat >"$tmp/example.env" <<'EOF'
# header comment
ALPHA=example
BETA=example

GAMMA=example
EOF

fresh_target() {
  cat >"$tmp/target.env" <<'EOF'
# header comment
ALPHA=from-target
BETA=from-target

GAMMA=from-target
EOF
}

# 1. Overrides replace values in place and keep order/comments.
fresh_target
cat >"$tmp/overlay.env" <<'EOF'
# per-developer overrides
BETA=local value
EOF
sh "$script" "$tmp/target.env" "$tmp/overlay.env" "$tmp/example.env" >/dev/null
grep -qx 'BETA=local value' "$tmp/target.env" || fail "overlay value not applied"
grep -qx 'ALPHA=from-target' "$tmp/target.env" || fail "non-overlay value changed"
grep -qx 'GAMMA=from-target' "$tmp/target.env" || fail "non-overlay value changed"
[ "$(head -n1 "$tmp/target.env")" = "# header comment" ] || fail "comment lost"

# 2. A missing overlay is a no-op.
fresh_target
before=$(cat "$tmp/target.env")
sh "$script" "$tmp/target.env" "$tmp/missing.env" "$tmp/example.env" >/dev/null
[ "$before" = "$(cat "$tmp/target.env")" ] || fail "missing overlay modified the target"

# 3. Unknown overlay keys fail and leave the target untouched.
fresh_target
before=$(cat "$tmp/target.env")
printf 'NOT_IN_EXAMPLE=1\n' >"$tmp/overlay.env"
if sh "$script" "$tmp/target.env" "$tmp/overlay.env" "$tmp/example.env" >/dev/null 2>&1; then
  fail "unknown overlay key was accepted"
fi
[ "$before" = "$(cat "$tmp/target.env")" ] || fail "failed merge modified the target"

# 4. A documented key missing from the target fails.
cat >"$tmp/partial.env" <<'EOF'
ALPHA=from-target
BETA=from-target
EOF
printf 'GAMMA=1\n' >"$tmp/overlay.env"
if sh "$script" "$tmp/partial.env" "$tmp/overlay.env" "$tmp/example.env" >/dev/null 2>&1; then
  fail "missing target key was accepted"
fi

# 5. Duplicate overlay keys fail.
fresh_target
printf 'BETA=1\nBETA=2\n' >"$tmp/overlay.env"
if sh "$script" "$tmp/target.env" "$tmp/overlay.env" "$tmp/example.env" >/dev/null 2>&1; then
  fail "duplicate overlay keys were accepted"
fi

# 6. CRLF overlays fail.
fresh_target
printf 'BETA=1\r\n' >"$tmp/overlay.env"
if sh "$script" "$tmp/target.env" "$tmp/overlay.env" "$tmp/example.env" >/dev/null 2>&1; then
  fail "CRLF overlay was accepted"
fi

printf 'merge-env-overlay: OK\n'
