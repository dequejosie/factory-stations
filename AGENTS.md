# Agent instructions

Before you edit or review anything in this repo, read
[docs/design-principles.md](docs/design-principles.md). Every change must
follow those principles. When a design choice rests on one, name it in the
commit message or PR description. Don't edit that file unless the owner asks:
it is a copy of the owner's own principles.

Then read [docs/tasks.md](docs/tasks.md). Its table says which slices are done.
It also defines the words we use, the package layout, the config format and the
variables a stage command gets.

Then read [docs/modules.md](docs/modules.md). It says what each module does and
which modules it may import.

## Branches and pull requests

Never commit or push to `main`. Josie reviews and merges every change.

- Give each task its own branch and its own git worktree (a second checkout
  of the repo on its own branch). Do the task only in that worktree.
- Name the branch `<prefix>/<short-name>`. The prefix is a commit prefix, such
  as `feat/add-status-command` or `docs/branch-and-pr-process`.
- Make the worktree from the main clone with
  `git fetch origin && git worktree add -b <branch> ../factory-stations-worktrees/<folder> origin/main`.
  The folder is the branch name with `/` turned into `-`, such as
  `docs-branch-and-pr-process`. Worktrees live in
  `~/Deque/factory-stations-worktrees/`, next to the clone.
- Push the branch with `git push -u origin <branch>`. Then open a pull request
  into `main`.
- After the pull request is merged, run `git worktree remove <path>`. Then run
  `git branch -D <branch>`. Use `-D` because a squash merge makes git think the
  branch is not merged.

## Commands

- Build: `go build ./...`. The binary: `go build -o stations ./cmd/stations`.
- Test: `go test ./...`. Tests need `git` and `sh` on the PATH.
- Check: `go vet ./...` and `gofmt -l .` must both print nothing.
- There is no linter config, Makefile or CI yet. CI is slice 10.

## Rules

- Use the Go standard library only. Don't add a module to `go.mod`.
- Every change starts with a failing test. Watch it fail, then make it pass.
- Comments say why, never what.
- Docs use plain words and one idea per sentence. Use each word in "Words used
  in this project" with its one meaning.
- New plans and new code follow docs/modules.md. Before you add a job to a
  module, check that it fits that module's focus. If it does not, use another
  module or make a new one. Update modules.md in the same change.
- Keep use-case words out of this repo. See "The boundary" in docs/tasks.md.
- Commit subjects and PR titles start with `feat:`, `fix:`, `docs:`,
  `refactor:`, `test:` or `chore:`.
- When a slice is done, update its row in docs/tasks.md. Strike through fixed
  items in docs/review-notes.md.

## Test data

- `testdata/invalid/` holds one config per validation error. Each file is a row
  in `TestLoadRejectsInvalidConfigs` (internal/config/config_test.go). Add the
  file and the row together.
- Tests that use a GitHub board set `STATIONS_HOME` to a temporary folder, so
  they never write to `~/.stations`.
