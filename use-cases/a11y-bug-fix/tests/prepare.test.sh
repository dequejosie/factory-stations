#!/bin/sh
# Runs scripts/prepare.sh with fake package managers that record where and how they ran.
set -eu
here=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL: $1"; failures=$((failures + 1)); }

mkdir "$work/bin" "$work/pnpm-repo" "$work/npm-repo" "$work/yarn-repo" "$work/bare-repo"
touch "$work/pnpm-repo/pnpm-lock.yaml" "$work/npm-repo/package-lock.json" "$work/yarn-repo/yarn.lock"
for manager in pnpm npm yarn; do
  cat > "$work/bin/$manager" <<'FAKE'
#!/bin/sh
{ pwd -P; printf '%s\n' "$@"; } > "$FAKE_CALL_DIR/$(basename "$0")"
exit "${FAKE_EXIT:-0}"
FAKE
  chmod +x "$work/bin/$manager"
done

run_prepare() {
  FAKE_CALL_DIR="$work/calls" PATH="$work/bin:$PATH" STATIONS_RESULT_FILE="$work/result.json" \
    "$here/scripts/prepare.sh"
}

assert_install() {
  manager=$1 repo=$2 flag=$3
  [ "$(sed -n 1p "$work/calls/$manager")" = "$(cd "$work/$repo" && pwd -P)" ] || fail "$manager did not run in $repo"
  grep -qx -- "$flag" "$work/calls/$manager" || fail "$manager was not run with $flag"
}

mkdir "$work/calls"
export STATIONS_REPO_PATH_PNPM_REPO="$work/pnpm-repo" STATIONS_REPO_PATH_NPM_REPO="$work/npm-repo" \
  STATIONS_REPO_PATH_YARN_REPO="$work/yarn-repo"
run_prepare
assert_install pnpm pnpm-repo --frozen-lockfile
assert_install npm npm-repo ci
assert_install yarn yarn-repo --frozen-lockfile
[ "$(jq -r .outcome "$work/result.json")" = "succeeded" ] || fail "no succeeded result after a good install"

rm -f "$work/result.json"
if FAKE_EXIT=1 run_prepare; then fail "a failed install must fail the script"; fi
[ ! -e "$work/result.json" ] || fail "a failed install must not write a result"

unset STATIONS_REPO_PATH_PNPM_REPO STATIONS_REPO_PATH_NPM_REPO STATIONS_REPO_PATH_YARN_REPO
export STATIONS_REPO_PATH_BARE_REPO="$work/bare-repo"
if run_prepare 2>/dev/null; then fail "a repo with no lockfile must fail, not be skipped silently"; fi

[ "$failures" -eq 0 ] && echo "ok" || exit 1
