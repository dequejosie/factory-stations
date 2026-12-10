#!/bin/sh
# Runs scripts/agent.sh with a fake `claude` that records its arguments.
set -eu
here=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL: $1"; failures=$((failures + 1)); }

mkdir "$work/bin"
cat > "$work/bin/claude" <<'FAKE'
#!/bin/sh
printf '%s\n' "$@" > "$FAKE_CLAUDE_ARGS"
FAKE
chmod +x "$work/bin/claude"

run_agent() {
  FAKE_CLAUDE_ARGS="$work/args" PATH="$work/bin:$PATH" \
    STATIONS_PROMPT="the prompt" STATIONS_CONFIG_DIR="$here" STATIONS_SETTINGS_FILE="$1" \
    "$here/scripts/agent.sh"
}

echo '{"attemptId":"T/s/1","settings":{"allowedTools":["Read","Bash(git:*)","WebFetch(domain:www.w3.org)"]}}' > "$work/with-tools.json"
run_agent "$work/with-tools.json"
for want in "-p" "the prompt" "--plugin-dir" "$here/plugin" "--permission-mode" "acceptEdits" "--allowedTools" "Read" "Bash(git:*)" "WebFetch(domain:www.w3.org)"; do
  grep -qxF -- "$want" "$work/args" || fail "claude was not given: $want"
done

echo '{"attemptId":"T/s/1","settings":{}}' > "$work/no-tools.json"
run_agent "$work/no-tools.json"
if grep -qx -- "--allowedTools" "$work/args"; then fail "a stage with no allowedTools must get none, not an empty list"; fi

[ "$failures" -eq 0 ] && echo "ok" || exit 1
