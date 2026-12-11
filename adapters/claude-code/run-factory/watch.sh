#!/bin/sh
# Repeats `stations dispatch` and prints one JSON line per event on stdout.
# It prints a line only for a changed snapshot, a skipped round, an error or a config change,
# so a session that reads each line wakes only when there is news.
set -eu

usage='usage: watch.sh [--accept-config] <config> <board> [--every <duration>]
  <duration> is a whole number with s, m or h, such as 30s or 5m. The default is 5m.'

dispatch_lock_held=3
dispatch_config_changed=4
usage_error=2
seconds_between_status_checks=60
# Short, because a round waits this long after its dispatch ends.
seconds_between_exit_checks=0.1

to_seconds() { # duration
  case "$1" in
  '' | *[!0-9smh]* | [smh]*) return 1 ;;
  *s) number=${1%s} multiplier=1 ;;
  *m) number=${1%m} multiplier=60 ;;
  *h) number=${1%h} multiplier=3600 ;;
  *) return 1 ;;
  esac
  case "$number" in '' | *[!0-9]*) return 1 ;; esac
  [ "$number" -gt 0 ] || return 1
  echo $((number * multiplier))
}

usage_exit() {
  echo "$usage" >&2
  exit "$usage_error"
}

accept_config=''
every=5m
config=''
board=''
operand_count=0
while [ $# -gt 0 ]; do
  case "$1" in
  --accept-config) accept_config=--accept-config ;;
  --every)
    [ $# -ge 2 ] || usage_exit
    every=$2
    shift
    ;;
  -*) usage_exit ;;
  *)
    operand_count=$((operand_count + 1))
    case "$operand_count" in
    1) config=$1 ;;
    2) board=$1 ;;
    *) usage_exit ;;
    esac
    ;;
  esac
  shift
done
[ "$operand_count" = 2 ] || usage_exit
round_seconds=$(to_seconds "$every") || usage_exit

# A person who asks for short rounds wants news sooner, also while a dispatch runs.
check_seconds=$seconds_between_status_checks
[ "$round_seconds" -lt "$check_seconds" ] && check_seconds=$round_seconds

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

say() { # event message
  jq -cn --arg event "$1" --arg message "$2" '{event: $event, message: $message}'
}

# The comparison leaves out generatedAt, because it changes on every call.
report_if_snapshot_changed() { # file with dispatch lines
  if ! stations status --json "$config" "$board" > "$work/snapshot" 2> "$work/status-error"; then
    say error "$(cat "$work/status-error")"
    return 0
  fi
  if ! jq -cS 'del(.generatedAt)' "$work/snapshot" > "$work/snapshot-compared" 2> "$work/status-error"; then
    say error "status --json printed something that is not JSON: $(cat "$work/status-error")"
    return 0
  fi
  if [ -e "$work/last-snapshot-compared" ] && cmp -s "$work/snapshot-compared" "$work/last-snapshot-compared"; then
    return 0
  fi
  mv "$work/snapshot-compared" "$work/last-snapshot-compared"
  jq -cn --rawfile lines "$1" --slurpfile snapshot "$work/snapshot" \
    '{event: "changed", dispatch: ($lines | split("\n") | map(select(. != ""))), snapshot: $snapshot[0]}'
}

# The dispatch runs in the background so its long stages do not hide the factory: status is checked while it runs.
run_dispatch() {
  : > "$work/no-dispatch-lines"
  stations dispatch $accept_config "$config" "$board" > "$work/dispatch-out" 2> "$work/dispatch-error" &
  dispatch_pid=$!
  next_check=$(($(date +%s) + check_seconds))
  while kill -0 "$dispatch_pid" 2> /dev/null; do
    sleep "$seconds_between_exit_checks"
    if [ "$(date +%s)" -ge "$next_check" ] && kill -0 "$dispatch_pid" 2> /dev/null; then
      report_if_snapshot_changed "$work/no-dispatch-lines"
      next_check=$(($(date +%s) + check_seconds))
    fi
  done
  if wait "$dispatch_pid"; then
    dispatch_exit=0
  else
    dispatch_exit=$?
  fi
  dispatch_pid=''
}

# A dispatch left behind would go on with no one reporting on it.
# The EXIT trap then removes the temporary folder, after the dispatch has stopped writing to it.
stop() { # exit code
  if [ -n "$dispatch_pid" ]; then
    kill -TERM "$dispatch_pid" 2> /dev/null || true
    wait "$dispatch_pid" 2> /dev/null || true
  fi
  exit "$1"
}
dispatch_pid=''
trap 'stop 130' INT
trap 'stop 143' TERM

while :; do
  run_dispatch
  # Accepting a changed config is a person's choice for this one change, so a later change must stop the loop again.
  accept_config=''
  case "$dispatch_exit" in
  0) ;;
  "$dispatch_lock_held") say skipped "another dispatch holds the lock, so this round was skipped" ;;
  "$dispatch_config_changed")
    say config-changed "$(cat "$work/dispatch-error")"
    exit "$dispatch_config_changed"
    ;;
  *) say error "dispatch exited $dispatch_exit: $(cat "$work/dispatch-error")" ;;
  esac
  report_if_snapshot_changed "$work/dispatch-out"
  sleep "$round_seconds"
done
