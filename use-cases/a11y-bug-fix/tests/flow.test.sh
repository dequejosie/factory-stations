#!/bin/sh
# Runs a copy of stations.json through `stations dispatch` on a file board, with a fake agent and throwaway repos.
# Set STATIONS to the binary when it is not on the PATH.
set -eu
here=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

export GIT_AUTHOR_NAME=T GIT_AUTHOR_EMAIL=t@example.com GIT_COMMITTER_NAME=T GIT_COMMITTER_EMAIL=t@example.com
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null

fail() { echo "FAIL: $1"; failures=$((failures + 1)); }

mkdir "$work/bin" "$work/factory" "$work/repos" "$work/tickets"
cat > "$work/bin/fake-agent" <<'FAKE'
#!/bin/sh
echo "$STATIONS_STAGE_ID" >> "$FAKE_AGENT_RUNS"
printf '{"outcome":"%s"}\n' "$FAKE_OUTCOME" > "$STATIONS_RESULT_FILE"
FAKE
chmod +x "$work/bin/fake-agent"

# The engine makes each ticket's checkout from this clone, after a fetch, on a branch from origin/HEAD.
git init -q --bare -b main "$work/origin.git"
git clone -q "$work/origin.git" "$work/repos/axe-extension" 2>/dev/null
(
  cd "$work/repos/axe-extension"
  echo base > README.md
  git add . && git commit -qm base && git push -q origin main
  git remote set-head origin -a > /dev/null
)

cp -R "$here/scripts" "$work/factory/scripts"
jq --arg agent "\"$work/bin/fake-agent\"" --arg repos "$work/repos" --arg tickets "$work/tickets" \
  '.agentCommand = $agent | .reposDir = $repos | .workRoot = $tickets' \
  "$here/stations.json" > "$work/factory/stations.json"

case_number=0
dispatch_once() { # column outcome
  case_number=$((case_number + 1))
  ticket="owner/repo#$case_number"
  board="$work/board-$case_number.json"
  printf '{"tickets":[{"id":"%s","column":"%s"}]}\n' "$ticket" "$1" > "$board"
  rm -f "$work/agent-runs"
  FAKE_OUTCOME=$2 FAKE_AGENT_RUNS="$work/agent-runs" \
    "${STATIONS:-stations}" dispatch "$work/factory/stations.json" "$board" > "$work/dispatch-output" 2>&1 \
    || fail "dispatch failed: $(cat "$work/dispatch-output")"
}

column() { jq -r --arg id "$ticket" '.tickets[] | select(.id == $id) | .column' "$board"; }
expect_column() { [ "$(column)" = "$1" ] || fail "$2: column was $(column), want $1 ($(cat "$work/dispatch-output"))"; }
# With no factory in the config, the engine names the event log after the board file alone.
matched() { jq -r --arg id "$ticket" 'select(.ticket == $id) | .matched' "${board%.json}.events.jsonl"; }
# Needs you is also where onError sends a bad result, so the column alone cannot tell the two apart.
expect_matched() { [ "$(matched)" = "$1" ] || fail "$2: matched was \"$(matched)\", want \"$1\" ($(cat "$work/dispatch-output"))"; }
agent_ran() { [ -s "$work/agent-runs" ] || fail "$1: the agent did not run ($(cat "$work/dispatch-output"))"; }

dispatch_once Reproduce not-reproduced
agent_ran "a ticket in Reproduce"
expect_column "Needs you" "Reproduce with not-reproduced"
expect_matched "outcome == 'not-reproduced'" "Reproduce with not-reproduced"

dispatch_once Reproduce needs-screen-reader
expect_column "Confirm" "Reproduce with needs-screen-reader"
expect_matched "outcome == 'needs-screen-reader'" "Reproduce with needs-screen-reader"

[ "$failures" -eq 0 ] && echo "ok" || exit 1
