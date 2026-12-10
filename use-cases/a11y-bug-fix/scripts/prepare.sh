#!/bin/sh
# A fresh checkout has no node_modules, so nothing can run until dependencies are installed.
set -eu

cd "$STATIONS_REPO_PATH_AXE_EXTENSION"
pnpm install --frozen-lockfile
echo '{"outcome":"succeeded"}' > "$STATIONS_RESULT_FILE"
