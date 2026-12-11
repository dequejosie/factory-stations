#!/bin/sh
# Runs watch.sh against a fake `stations` (tests/bin/stations) that plays back exit codes and snapshots.
set -eu
here=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL: $1"; failures=$((failures + 1)); }

idle_with_no_tickets='{"factory":{"state":"idle","configChanged":false},"tickets":[]}'
one_waiting_ticket='{"factory":{"state":"idle","configChanged":false},"tickets":[{"id":"T-1","stage":"review","column":"Review","status":"waiting","reason":"waits for a person in Review"}]}'
busy_with_one_queued_ticket='{"factory":{"state":"busy","configChanged":false},"tickets":[{"id":"T-1","stage":"draft","column":"Draft","status":"queued","reason":"Draft runs next"}]}'

new_case() { # dispatch exit codes, one per round
  FAKE_DIR=$(mktemp -d "$work/case.XXXXXX")
  export FAKE_DIR
  printf '%s\n' $1 > "$FAKE_DIR/dispatch-codes"
  echo "$idle_with_no_tickets" > "$FAKE_DIR/state"
}

watch() { # watch.sh arguments
  watch_exit=0
  PATH="$here/tests/bin:$PATH" "$here/watch.sh" "$@" > "$FAKE_DIR/out" 2> "$FAKE_DIR/err" || watch_exit=$?
}

events() { # event name
  jq -c --arg event "$1" 'select(.event == $event)' "$FAKE_DIR/out"
}

count_events() { events "$1" | wc -l | tr -d ' '; }

dispatch_calls() { cat "$FAKE_DIR/dispatch-calls" 2>/dev/null || echo 0; }

expect_every_line_is_json() {
  jq -e . "$FAKE_DIR/out" > /dev/null 2>&1 || fail "$1: a line watch.sh printed is not JSON: $(cat "$FAKE_DIR/out")"
}

new_case "0 0 4"
watch cfg.json board.json --every 1s
expect_every_line_is_json "the same snapshot twice"
[ "$(count_events changed)" = 1 ] || fail "the same snapshot twice, with only generatedAt changed, printed $(count_events changed) changed lines, want 1: $(cat "$FAKE_DIR/out")"
[ "$(events changed | jq -c .dispatch)" = '["dispatch 1 moved a ticket"]' ] || fail "the changed line does not hold the dispatch lines: $(events changed)"
[ "$(events changed | jq -c .snapshot.tickets)" = '[]' ] || fail "the changed line does not hold the snapshot: $(events changed)"
grep -qx "dispatch cfg.json board.json" "$FAKE_DIR/dispatch-args" || fail "dispatch was not given the config and the board: $(cat "$FAKE_DIR/dispatch-args")"
grep -qx "status --json cfg.json board.json" "$FAKE_DIR/status-args" || fail "status was not given --json, the config and the board: $(cat "$FAKE_DIR/status-args")"

new_case "0 0 4"
echo "$one_waiting_ticket" > "$FAKE_DIR/state-after-dispatch-2"
watch cfg.json board.json --every 1s
[ "$(count_events changed)" = 2 ] || fail "a changed snapshot printed $(count_events changed) changed lines, want 2: $(cat "$FAKE_DIR/out")"
[ "$(events changed | tail -n 1 | jq -c '[.dispatch, .snapshot.tickets[0].status]')" = '[["dispatch 2 moved a ticket"],"waiting"]' ] ||
  fail "the second changed line does not hold dispatch 2 and the new snapshot: $(events changed | tail -n 1)"

new_case "3 4"
watch cfg.json board.json --every 1s
[ "$(count_events skipped)" = 1 ] || fail "a held lock printed $(count_events skipped) skipped lines, want 1: $(cat "$FAKE_DIR/out")"
[ "$(dispatch_calls)" = 2 ] || fail "after a held lock the loop ran $(dispatch_calls) dispatches, want 2"

new_case "4"
watch cfg.json board.json --every 1s
expect_every_line_is_json "a changed config"
[ "$watch_exit" = 4 ] || fail "a changed config made watch.sh exit $watch_exit, want 4"
[ "$(count_events config-changed)" = 1 ] || fail "a changed config printed $(count_events config-changed) config-changed lines, want 1: $(cat "$FAKE_DIR/out")"
events config-changed | jq -e '.message | contains("config changed")' > /dev/null || fail "the config-changed line does not hold the dispatch's message: $(events config-changed)"
[ "$(dispatch_calls)" = 1 ] || fail "after a changed config the loop ran $(dispatch_calls) dispatches, want 1"

new_case "1 4"
watch cfg.json board.json --every 1s
expect_every_line_is_json "a dispatch error"
[ "$(count_events error)" = 1 ] || fail "a dispatch error printed $(count_events error) error lines, want 1: $(cat "$FAKE_DIR/out")"
events error | jq -e '.message | contains("dispatch exited 1: dispatch 1: cannot read the board")' > /dev/null || fail "the error line does not hold the dispatch's error: $(events error)"
[ "$(dispatch_calls)" = 2 ] || fail "after a dispatch error the loop ran $(dispatch_calls) dispatches, want 2"

new_case "0 4"
touch "$FAKE_DIR/status-fails"
watch cfg.json board.json --every 1s
events error | jq -e '.message | contains("status 1: cannot read the board")' > /dev/null || fail "a failed status printed no error line: $(cat "$FAKE_DIR/out")"
[ "$(dispatch_calls)" = 2 ] || fail "after a failed status the loop ran $(dispatch_calls) dispatches, want 2"

new_case "0 4"
touch "$FAKE_DIR/dispatch-runs-long"
echo "$busy_with_one_queued_ticket" > "$FAKE_DIR/state-at-dispatch-start-1"
echo "$one_waiting_ticket" > "$FAKE_DIR/state-after-dispatch-1"
watch cfg.json board.json --every 1s
[ -e "$FAKE_DIR/status-checked-during-dispatch" ] || fail "status was not checked while a long dispatch ran"
[ "$(count_events changed)" = 2 ] || fail "a long dispatch that changed the snapshot twice printed $(count_events changed) changed lines, want 2: $(cat "$FAKE_DIR/out")"
[ "$(events changed | head -n 1 | jq -c '[.dispatch, .snapshot.factory.state, .snapshot.tickets[0].id]')" = '[[],"busy","T-1"]' ] ||
  fail "the line printed during a long dispatch does not hold an empty dispatch and the new ticket: $(events changed | head -n 1)"
[ "$(events changed | sed -n 2p | jq -c '[.dispatch, .snapshot.factory.state]')" = '[["dispatch 1 moved a ticket"],"idle"]' ] ||
  fail "the line printed after a long dispatch does not hold its dispatch lines and the idle snapshot: $(events changed | sed -n 2p)"

new_case ""
touch "$FAKE_DIR/dispatch-runs-until-stopped"
PATH="$here/tests/bin:$PATH" "$here/watch.sh" cfg.json board.json --every 1s > "$FAKE_DIR/out" 2> "$FAKE_DIR/err" &
watch_pid=$!
tries=0
while [ ! -e "$FAKE_DIR/dispatch-pid" ] && [ "$tries" -lt 50 ]; do sleep 0.1; tries=$((tries + 1)); done
kill -TERM "$watch_pid"
tries=0
while kill -0 "$watch_pid" 2> /dev/null && [ "$tries" -lt 50 ]; do sleep 0.1; tries=$((tries + 1)); done
if kill -0 "$watch_pid" 2> /dev/null; then
  fail "watch.sh did not exit within five seconds of TERM"
  kill -KILL "$watch_pid"
fi
watch_exit=0
wait "$watch_pid" || watch_exit=$?
[ "$watch_exit" = 143 ] || fail "TERM made watch.sh exit $watch_exit, want 143"
[ -e "$FAKE_DIR/dispatch-got-term" ] || fail "TERM to watch.sh did not reach the running dispatch"
! kill -0 "$(cat "$FAKE_DIR/dispatch-pid")" 2> /dev/null || fail "the dispatch was still running after watch.sh exited"

new_case "0 4"
watch --accept-config cfg.json board.json --every 1s
[ "$(sed -n 1p "$FAKE_DIR/dispatch-args")" = "dispatch --accept-config cfg.json board.json" ] || fail "the first dispatch did not get --accept-config: $(cat "$FAKE_DIR/dispatch-args")"
[ "$(sed -n 2p "$FAKE_DIR/dispatch-args")" = "dispatch cfg.json board.json" ] || fail "a later dispatch got --accept-config too, so a second config change would pass unseen: $(cat "$FAKE_DIR/dispatch-args")"

for bad in "cfg.json" "cfg.json board.json --every" "cfg.json board.json --every 5x" "cfg.json board.json --every 0s" "cfg.json board.json extra"; do
  new_case "4"
  # Unquoted on purpose: each case is a list of arguments.
  watch $bad
  [ "$watch_exit" = 2 ] || fail "watch.sh $bad exited $watch_exit, want 2"
  grep -q "usage: watch.sh" "$FAKE_DIR/err" || fail "watch.sh $bad printed no usage line"
  [ "$(dispatch_calls)" = 0 ] || fail "watch.sh $bad ran a dispatch"
done

[ "$failures" -eq 0 ] && echo "ok" || exit 1
