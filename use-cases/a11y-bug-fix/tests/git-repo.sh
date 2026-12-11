# Sourced by the tests that need a throwaway repo. Not a test itself, so its name does not end in .test.sh.

export GIT_AUTHOR_NAME=T GIT_AUTHOR_EMAIL=t@example.com GIT_COMMITTER_NAME=T GIT_COMMITTER_EMAIL=t@example.com
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null

# The engine starts each ticket branch from origin/HEAD and check-reproduction.sh compares against it, so the clone needs it set.
new_repo() { # bare-origin-path clone-path
  git init -q --bare -b main "$1"
  git clone -q "$1" "$2" 2>/dev/null
  (
    cd "$2"
    mkdir src && echo base > src/a.tsx
    git add . && git commit -qm base && git push -q origin main
    git remote set-head origin -a > /dev/null
  )
}
