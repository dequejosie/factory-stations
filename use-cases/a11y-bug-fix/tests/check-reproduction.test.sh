#!/bin/sh
# Runs scripts/check-reproduction.sh on throwaway git repos, with a fake `pnpm` standing in for the test run.
set -eu
here=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

export GIT_AUTHOR_NAME=T GIT_AUTHOR_EMAIL=t@example.com GIT_COMMITTER_NAME=T GIT_COMMITTER_EMAIL=t@example.com
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null

fail() { echo "FAIL: $1"; failures=$((failures + 1)); }

mkdir "$work/bin"
cat > "$work/bin/pnpm" <<'FAKE'
#!/bin/sh
printf '%s\n' "$@" > "$FAKE_PNPM_ARGS"
printf '%s\n' "$FAKE_PNPM_OUTPUT"
exit "${FAKE_PNPM_EXIT:-1}"
FAKE
chmod +x "$work/bin/pnpm"

# A ticket folder with a clone on a branch one commit... or more... after origin/HEAD.
new_ticket() {
  ticket="$work/ticket-$1"
  mkdir -p "$ticket"
  git init -q --bare -b main "$ticket/origin.git"
  git clone -q "$ticket/origin.git" "$ticket/axe-extension" 2>/dev/null
  (
    cd "$ticket/axe-extension"
    mkdir src && echo base > src/a.tsx
    git add . && git commit -qm base && git push -q origin main
    git remote set-head origin -a > /dev/null
    git checkout -q -b "ticket-$1"
  )
}

commit_files() { # subject-and-body, files...
  message=$1; shift
  git add "$@" && git commit -q -m "$message"
}

echo '{"attemptId":"T/check/1","settings":{"testCommand":"pnpm run test:file"}}' > "$work/settings.json"

check() { # output exit
  rm -f "$ticket/result.json" "$work/args"
  # A second repo with no commits of its own, as a ticket with several repos has.
  [ -d "$ticket/other-repo" ] || { git clone -q "$ticket/origin.git" "$ticket/other-repo" 2>/dev/null && git -C "$ticket/other-repo" remote set-head origin -a > /dev/null; }
  FAKE_PNPM_ARGS="$work/args" FAKE_PNPM_OUTPUT="$1" FAKE_PNPM_EXIT="$2" PATH="$work/bin:$PATH" \
    STATIONS_REPO_PATH_AXE_EXTENSION="$ticket/axe-extension" STATIONS_REPO_PATH_OTHER_REPO="$ticket/other-repo" \
    STATIONS_RESULT_FILE="$ticket/result.json" STATIONS_SETTINGS_FILE="${SETTINGS:-$work/settings.json}" \
    "$here/scripts/check-reproduction.sh" > "$work/script-output" 2>&1 || true
}

outcome() { jq -r .outcome "$ticket/result.json" 2>/dev/null || echo "no-result"; }
expect_outcome() { [ "$(outcome)" = "$1" ] || fail "$2: outcome was $(outcome), want $1 ($(cat "$work/script-output"))"; }
pnpm_was_not_run() { [ ! -e "$work/args" ] || fail "$1: pnpm ran but should not have"; }

new_ticket good
(cd "$ticket/axe-extension" && echo t > src/a.test.tsx && commit_files "test(repro): heading holds the legend

Run: pnpm run test:file src/a.test.tsx" src/a.test.tsx)
check "  1 failing
  AssertionError: expected heading" 1
expect_outcome confirmed-failing "a real failing test"
grep -qx "test:file" "$work/args" && grep -qx "src/a.test.tsx" "$work/args" || fail "pnpm was not run with: run test:file src/a.test.tsx"
grep -q "AssertionError" "$ticket/evidence/reproduction-output.txt" || fail "the test output was not saved in the ticket's evidence folder"

new_ticket passes
(cd "$ticket/axe-extension" && echo t > src/a.test.tsx && commit_files "test(repro): x

Run: pnpm run test:file src/a.test.tsx" src/a.test.tsx)
check "  1 passing" 0
expect_outcome passes-unexpectedly "a test that passes"

new_ticket setup-error
(cd "$ticket/axe-extension" && echo t > src/a.test.tsx && commit_files "test(repro): x

Run: pnpm run test:file src/a.test.tsx" src/a.test.tsx)
check "Error: Cannot find module './missing'" 1
expect_outcome not-a-real-failure "a test that fails to start"

new_ticket source-changed
(cd "$ticket/axe-extension" && echo t > src/a.test.tsx && echo fix > src/a.tsx && commit_files "test(repro): x

Run: pnpm run test:file src/a.test.tsx" src/a.test.tsx src/a.tsx)
check "  1 failing" 1
expect_outcome invalid "a commit that changes source"
pnpm_was_not_run "a commit that changes source"

new_ticket other-command
(cd "$ticket/axe-extension" && echo t > src/a.test.tsx && commit_files "test(repro): x

Run: rm -rf /tmp/nothing; pnpm run test:file src/a.test.tsx" src/a.test.tsx)
check "  1 failing" 1
expect_outcome invalid "a run line of an unknown shape"
pnpm_was_not_run "a run line of an unknown shape"

new_ticket other-file
(cd "$ticket/axe-extension" && echo t > src/a.test.tsx && echo u > src/b.test.tsx && commit_files "test(repro): x

Run: pnpm run test:file src/b.test.tsx" src/a.test.tsx)
check "  1 failing" 1
expect_outcome invalid "a run line that names a file the commit did not add"
pnpm_was_not_run "a run line that names a file the commit did not add"

new_ticket two-commits
(cd "$ticket/axe-extension" && echo t > src/a.test.tsx && commit_files "test(repro): x

Run: pnpm run test:file src/a.test.tsx" src/a.test.tsx && echo u > src/b.test.tsx && commit_files "more" src/b.test.tsx)
check "  1 failing" 1
expect_outcome invalid "two commits"

new_ticket no-commit
check "  1 failing" 1
expect_outcome invalid "no reproduction commit"

new_ticket e2e
(cd "$ticket/axe-extension" && mkdir e2e && echo t > e2e/focus.spec.ts && commit_files "test(repro): x

Level: e2e
Run: pnpm exec playwright test e2e/focus.spec.ts" e2e/focus.spec.ts)
check "  1 failing" 1
expect_outcome unverified "an end-to-end reproduction"
pnpm_was_not_run "an end-to-end reproduction"

new_ticket other-test-command
(cd "$ticket/axe-extension" && echo t > src/a.test.tsx && commit_files "test(repro): x

Run: pnpm run test:file src/a.test.tsx" src/a.test.tsx)
echo '{"settings":{"testCommand":"npm test"}}' > "$work/npm-settings.json"
SETTINGS="$work/npm-settings.json" check "  1 failing" 1
expect_outcome invalid "a test command the config does not allow"
pnpm_was_not_run "a test command the config does not allow"

new_ticket no-test-command
(cd "$ticket/axe-extension" && echo t > src/a.test.tsx && commit_files "test(repro): x

Run: pnpm run test:file src/a.test.tsx" src/a.test.tsx)
echo '{"settings":{}}' > "$work/empty-settings.json"
SETTINGS="$work/empty-settings.json" check "  1 failing" 1
expect_outcome no-result "a stage with no testCommand setting (a config mistake, so the script fails and the engine sends it to onError)"
pnpm_was_not_run "a stage with no testCommand setting"

[ "$failures" -eq 0 ] && echo "ok" || exit 1
