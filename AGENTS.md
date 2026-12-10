# Agent instructions

Before you edit or review anything in this repo, read
[docs/design-principles.md](docs/design-principles.md). Every change must
follow those principles. When a design choice rests on one, name it in the
commit message or PR description. Don't edit that file unless the owner asks:
it is a copy of the owner's own principles.

Then read [docs/tasks.md](docs/tasks.md). Its table says which slices are done.
It also defines the words we use, the package layout, the config format and the
variables a stage command gets.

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
- Keep use-case words out of this repo. See "The boundary" in docs/tasks.md.
- Commit subjects start with `feat:`, `fix:`, `docs:`, `refactor:`, `test:` or
  `chore:`.
- When a slice is done, update its row in docs/tasks.md. Strike through fixed
  items in docs/review-notes.md.

## Test data

- `testdata/invalid/` holds one config per validation error. Each file is a row
  in `TestLoadRejectsInvalidConfigs` (internal/config/config_test.go). Add the
  file and the row together.
- Tests that use a GitHub board set `STATIONS_HOME` to a temporary folder, so
  they never write to `~/.stations`.
