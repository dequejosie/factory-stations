#!/bin/sh
# The factory's one agent command. Each stage's permissions come from its `settings` in stations.json.
set -eu

# dontAsk refuses shell commands that are on the allow-list; acceptEdits honors it.
set -- -p "$STATIONS_PROMPT" --plugin-dir "$STATIONS_CONFIG_DIR/plugin" --permission-mode acceptEdits

allowed_tools=$(jq -r '.settings.allowedTools // [] | .[]' "$STATIONS_SETTINGS_FILE")
if [ -n "$allowed_tools" ]; then
  set -- "$@" --allowedTools
  while IFS= read -r tool; do
    set -- "$@" "$tool"
  done <<TOOLS
$allowed_tools
TOOLS
fi

exec claude "$@"
