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
  rm -rf "$work/calls" "$work/result.json"
  mkdir "$work/calls"
  FAKE_CALL_DIR="$work/calls" PATH="$work/bin:$PATH" STATIONS_RESULT_FILE="$work/result.json" \
    "$here/scripts/prepare.sh" "$@"
}

assert_install() {
  manager=$1 repo=$2 flag=$3
  [ "$(sed -n 1p "$work/calls/$manager")" = "$(cd "$work/$repo" && pwd -P)" ] || fail "$manager did not run in $repo"
  grep -qx -- "$flag" "$work/calls/$manager" || fail "$manager was not run with $flag"
}

assert_not_run() { [ ! -e "$work/calls/$1" ] || fail "$1 ran but $2"; }
assert_no_result() { [ ! -e "$work/result.json" ] || fail "$1 must not write a result"; }

export STATIONS_REPO_PATH_PNPM_REPO="$work/pnpm-repo" STATIONS_REPO_PATH_NPM_REPO="$work/npm-repo" \
  STATIONS_REPO_PATH_YARN_REPO="$work/yarn-repo"
run_prepare
assert_install pnpm pnpm-repo --frozen-lockfile
assert_install npm npm-repo ci
assert_install yarn yarn-repo --frozen-lockfile
assert_no_result "a good install"

run_prepare "$work/npm-repo" || fail "an install in a folder given as an argument must succeed"
assert_install npm npm-repo ci
assert_not_run pnpm "only the folder given as an argument should be installed"
assert_not_run yarn "only the folder given as an argument should be installed"
assert_no_result "an install in a folder given as an argument"

# The subshell keeps FAKE_EXIT from outliving this case: sh keeps an assignment made before a function call.
if (FAKE_EXIT=1 run_prepare); then fail "a failed install must fail the script"; fi
assert_no_result "a failed install"

unset STATIONS_REPO_PATH_PNPM_REPO STATIONS_REPO_PATH_NPM_REPO STATIONS_REPO_PATH_YARN_REPO
run_prepare "$work/yarn-repo" || fail "a folder argument must work without any STATIONS_REPO_PATH_* variable"
assert_install yarn yarn-repo --frozen-lockfile

export STATIONS_REPO_PATH_BARE_REPO="$work/bare-repo"
if run_prepare 2>/dev/null; then fail "a repo with no lockfile must fail, not be skipped silently"; fi

[ "$failures" -eq 0 ] && echo "ok" || exit 1
