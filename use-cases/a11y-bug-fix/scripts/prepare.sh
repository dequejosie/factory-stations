#!/bin/sh
# A fresh checkout has no node_modules, so nothing can run until dependencies are installed.
# The lockfile says which package manager the repo uses. A repo without one fails loudly,
# because guessing could install different versions than the repo expects.
set -eu

install_dependencies() {
  cd "$1"
  if [ -f pnpm-lock.yaml ]; then
    pnpm install --frozen-lockfile
  elif [ -f package-lock.json ]; then
    npm ci
  elif [ -f yarn.lock ]; then
    yarn install --frozen-lockfile
  else
    echo "no pnpm-lock.yaml, package-lock.json or yarn.lock in $1" >&2
    exit 1
  fi
}

repo_paths=$(env | sed -n 's/^STATIONS_REPO_PATH_[^=]*=//p')
[ -n "$repo_paths" ] || { echo "no STATIONS_REPO_PATH_* variable is set" >&2; exit 1; }

echo "$repo_paths" | while IFS= read -r repo_path; do
  (install_dependencies "$repo_path")
done

echo '{"outcome":"succeeded"}' > "$STATIONS_RESULT_FILE"
