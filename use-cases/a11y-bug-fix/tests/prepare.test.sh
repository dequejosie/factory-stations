#!/bin/sh
# Runs scripts/prepare.sh with a fake `pnpm` that records where and how it ran.
set -eu
here=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL: $1"; failures=$((failures + 1)); }

mkdir "$work/bin" "$work/repo"
cat > "$work/bin/pnpm" <<'FAKE'
#!/bin/sh
{ pwd -P; printf '%s\n' "$@"; } > "$FAKE_PNPM_CALL"
exit "${FAKE_PNPM_EXIT:-0}"
FAKE
chmod +x "$work/bin/pnpm"

run_prepare() {
  FAKE_PNPM_CALL="$work/call" PATH="$work/bin:$PATH" \
    STATIONS_REPO_PATH_AXE_EXTENSION="$work/repo" STATIONS_RESULT_FILE="$work/result.json" \
    "$here/scripts/prepare.sh"
}

run_prepare
[ "$(sed -n 1p "$work/call")" = "$(cd "$work/repo" && pwd -P)" ] || fail "pnpm did not run in the repo checkout"
grep -qx -- "install" "$work/call" && grep -qx -- "--frozen-lockfile" "$work/call" || fail "pnpm was not run as: pnpm install --frozen-lockfile"
[ "$(jq -r .outcome "$work/result.json")" = "succeeded" ] || fail "no succeeded result after a good install"

rm -f "$work/result.json"
if FAKE_PNPM_EXIT=1 run_prepare; then fail "a failed install must fail the script"; fi
[ ! -e "$work/result.json" ] || fail "a failed install must not write a result"

[ "$failures" -eq 0 ] && echo "ok" || exit 1
