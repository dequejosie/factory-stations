#!/bin/sh
# Runs the agent's reproduction itself, so the person confirming it reads evidence and not a claim.
# The agent wrote the run line, and must not be able to run anything else. So only the command the config
# names in the stage's `testCommand` setting may run, with the path of a test file in the commit.
set -eu

repo_paths=$(env | sed -n 's/^STATIONS_REPO_PATH_[^=]*=//p')
[ -n "$repo_paths" ] || { echo "no STATIONS_REPO_PATH_* variable is set" >&2; exit 1; }
test_command=$(jq -r '.settings.testCommand // empty' "$STATIONS_SETTINGS_FILE")
[ -n "$test_command" ] || { echo "the stage has no testCommand setting" >&2; exit 1; }

evidence_dir=$(dirname "$(printf '%s\n' "$repo_paths" | head -n 1)")/evidence
mkdir -p "$evidence_dir"
output_file=$evidence_dir/reproduction-output.txt
verdict_file=$evidence_dir/reproduction-check.txt
test_file_pattern='(\.(test|spec)\.(ts|tsx|js|jsx)$|^e2e/)'
real_failure_noise='Cannot find module|Cannot resolve|SyntaxError|TSError'

finish() { # outcome reason
  printf '%s\n' "$2" > "$verdict_file"
  jq -n --arg outcome "$1" --arg reason "$2" '{outcome: $outcome, reason: $reason}' > "$STATIONS_RESULT_FILE"
  exit 0
}

repos_with_commits=
for candidate in $repo_paths; do
  candidate_base=$(git -C "$candidate" merge-base HEAD origin/HEAD)
  [ -z "$(git -C "$candidate" rev-list "$candidate_base"..HEAD)" ] || repos_with_commits="$repos_with_commits $candidate"
done
# shellcheck disable=SC2086
set -- $repos_with_commits
[ "$#" -eq 1 ] || finish invalid "Expected the reproduction commit in exactly one repo, found it in $# repos."

cd "$1"
base=$(git merge-base HEAD origin/HEAD)
commits=$(git rev-list "$base"..HEAD)
[ "$(printf '%s\n' "$commits" | wc -l)" -eq 1 ] ||
  finish invalid "Expected exactly one reproduction commit after the base, found: $(printf '%s\n' "$commits" | wc -l | tr -d ' ')."

message=$(git log -1 --format=%B)
case "$message" in
  "test(repro):"*) ;;
  *) finish invalid "The commit subject must start with 'test(repro):'." ;;
esac

changed=$(git diff --name-only "$base" HEAD)
other_files=$(printf '%s\n' "$changed" | grep -Ev "$test_file_pattern" || true)
[ -z "$other_files" ] || finish invalid "The commit must change test files only. It also changed: $other_files"

level=$(printf '%s\n' "$message" | sed -n 's/^Level: *//p' | head -n 1)
if [ "${level:-unit}" != "unit" ]; then
  finish unverified "Level '$level' cannot be run by this script yet. A person has to judge the reproduction."
fi

run_line=$(printf '%s\n' "$message" | sed -n 's/^Run: *//p' | head -n 1)
test_path=${run_line#"$test_command" }
[ "$run_line" = "$test_command $test_path" ] && printf '%s\n' "$test_path" | grep -Eq '^[A-Za-z0-9._/-]+$' ||
  finish invalid "The 'Run:' line must be exactly '$test_command <path>'. It was: $run_line"
printf '%s\n' "$changed" | grep -qxF "$test_path" ||
  finish invalid "The 'Run:' line names $test_path, which the reproduction commit did not add or change."

# shellcheck disable=SC2086
if $test_command "$test_path" > "$output_file" 2>&1; then
  finish passes-unexpectedly "The reproduction test passes, so it does not show the bug. Output: $output_file"
fi
if grep -Eq "$real_failure_noise" "$output_file" || ! grep -q 'failing' "$output_file"; then
  finish not-a-real-failure "The test did not fail on an assertion. It broke before it could run, or the run failed for another reason. Output: $output_file"
fi
finish confirmed-failing "The reproduction test fails when run again by the factory. Output: $output_file"
