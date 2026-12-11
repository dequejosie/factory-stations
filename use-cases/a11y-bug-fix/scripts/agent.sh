#!/bin/sh
# The factory's one agent command. Each stage's permissions come from its `settings` in stations.json.
set -eu

# The engine's prompt does not say where the config folder is, and a path in the prompt is more reliable than the agent looking it up.
prompt="$STATIONS_PROMPT
The factory's scripts folder: $STATIONS_CONFIG_DIR/scripts"

# dontAsk refuses shell commands that are on the allow-list; acceptEdits honors it.
set -- -p "$prompt" --plugin-dir "$STATIONS_CONFIG_DIR/plugin" --permission-mode acceptEdits

# Permission rules match command text exactly, so the variable must be expanded first.
# split/join replaces plain text; gsub would read `$` as a regex symbol.
allowed_tools=$(jq -r --arg config_dir "$STATIONS_CONFIG_DIR" \
  '.settings.allowedTools // [] | .[] | split("$STATIONS_CONFIG_DIR") | join($config_dir)' "$STATIONS_SETTINGS_FILE")
if [ -n "$allowed_tools" ]; then
  set -- "$@" --allowedTools
  while IFS= read -r tool; do
    set -- "$@" "$tool"
  done <<TOOLS
$allowed_tools
TOOLS
fi

exec claude "$@"
