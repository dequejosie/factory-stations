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
while [ "$#" -gt 0 ]; do
  if [ "$1" = "-p" ]; then printf '%s\n' "$2" > "$FAKE_CLAUDE_PROMPT"; fi
  shift
done
FAKE
chmod +x "$work/bin/claude"

run_agent() {
  FAKE_CLAUDE_ARGS="$work/args" FAKE_CLAUDE_PROMPT="$work/prompt" PATH="$work/bin:$PATH" \
    STATIONS_PROMPT="the prompt" STATIONS_CONFIG_DIR="$here" STATIONS_SETTINGS_FILE="$1" \
    "$here/scripts/agent.sh"
}

echo '{"attemptId":"T/s/1","settings":{"allowedTools":["Read","Bash(git:*)","WebFetch(domain:www.w3.org)"]}}' > "$work/with-tools.json"
run_agent "$work/with-tools.json"
for want in "-p" "--plugin-dir" "$here/plugin" "--permission-mode" "acceptEdits" "--allowedTools" "Read" "Bash(git:*)" "WebFetch(domain:www.w3.org)"; do
  grep -qxF -- "$want" "$work/args" || fail "claude was not given: $want"
done

[ "$(head -n 1 "$work/prompt")" = "the prompt" ] || fail "the engine's prompt must reach claude unchanged, on its own line"
tail -n 1 "$work/prompt" | grep -qF -- "$here/scripts" || fail "the prompt must end with a line naming the scripts folder"

echo '{"attemptId":"T/s/1","settings":{"allowedTools":["Bash($STATIONS_CONFIG_DIR/scripts/prepare.sh:*)"]}}' > "$work/config-dir-tool.json"
run_agent "$work/config-dir-tool.json"
grep -qxF -- "Bash($here/scripts/prepare.sh:*)" "$work/args" || fail "an allowed tool must reach claude with \$STATIONS_CONFIG_DIR expanded"

echo '{"attemptId":"T/s/1","settings":{}}' > "$work/no-tools.json"
run_agent "$work/no-tools.json"
if grep -qx -- "--allowedTools" "$work/args"; then fail "a stage with no allowedTools must get none, not an empty list"; fi

[ "$failures" -eq 0 ] && echo "ok" || exit 1
