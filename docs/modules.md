# Modules

A **module** here is a folder under `internal/`, or `cmd/stations`. It has one focus. It does not do work that belongs to another module. This is design principle 3.

This is not a Go module. The repo has one `go.mod`.

The file tree is in "Layout" in [tasks.md](tasks.md). This file says what each module is for, what it must not do, and what it may import.

## How to use this file

- Before you add a job to a module, check that the job fits its focus. If it does not, put it in another module or make a new one.
- Before you add an import, check that the module may import it. If the list has to change, change it in the same pull request and say why.
- Check the import lists with `go list -f '{{.ImportPath}}: {{join .Imports " "}}' ./...`. The lists below are the imports of non-test code on 2026-12-16.
- Test code may also import the test helper modules `workdir/gittest` and `githubboard/githubtest`. A module's tests may import the modules its code imports. Where a test imports one more, the entry says so.

## The direction of imports

Imports go one way: from `cmd/stations` down to the engine, and from the engine down to `board` and `config`. Nothing imports `cmd/stations`. The engine imports no module that touches files, GitHub or git.

Four modules import no other module of ours: `atomicfile`, `expr`, `lockfile` and `workdir`.

## cmd/stations

- **Does:** reads the command line, loads the pieces and joins them. It also owns the exit codes.
- **Must not:** decide where a ticket goes next (the engine does), know what a stage command sees (`shellrunner`), or talk to GitHub or git itself.
- **May import:** `board`, `config`, `engine`, `eventlog`, `githubboard`, `graph`, `historyfile`, `lockfile`, `shellrunner`, `snapshot`, `workdir`.

## internal/config

- **Does:** reads the stage list and checks it. It is the one home for what the config means, such as what each kind of stage needs. It also makes the fingerprint.
- **Must not:** run anything, read a board, or know how a stage is run. It does not know GitHub.
- **May import:** `expr`.

## internal/expr

- **Does:** parses and evaluates the `when` condition language.
- **Must not:** know what a stage, a ticket or an outcome is. It only works on the values it is given.
- **May import:** no module of ours.

## internal/graph

- **Does:** draws the stage list as a Mermaid diagram.
- **Must not:** read files, check the config, or decide anything about stages. It asks `config` what each stage is.
- **May import:** `config`.

## internal/engine

- **Does:** picks the next stage for each ticket and moves it through the `Board` interface. It also counts attempts, applies the attempt limit, and works out each ticket's status.
- **Must not:** know what a stage does, read or write a file, talk to GitHub or git, or know what a skill or an AI tool is. A runner (the code that runs a stage command) and a cleaner are given to it, so it never builds them.
- **May import:** `board`, `config`.

## internal/board

- **Does:** says what a ticket is on a board, defines the `Board` interface, and gives a board in memory and a board in a JSON file.
- **Must not:** know about stages, rules or the engine. It does not know GitHub.
- **May import:** `atomicfile`.

## internal/githubboard

- **Does:** keeps a board on a GitHub project. It runs `gh api graphql`, turns the project's items into tickets, and adds the fields and options that `stations init` asks for.
- **Must not:** read the config or know what a stage means. `cmd` tells it what to add. It does not decide where a ticket goes.
- **May import:** `board`.

## internal/githubboard/githubtest

- **Does:** a fake GitHub for tests.
- **Must not:** be imported by code that is not a test.
- **May import:** no module of ours.

## internal/shellrunner

- **Does:** runs script and agent stages as shell commands. It owns everything a stage command sees: the `STATIONS_*` variables, the agent prompt, and the result and settings files. It also stops a command that runs too long.
- **Must not:** choose the next stage, move a ticket, make a ticket's folder, or know which AI tool runs. `cmd` gives it the folder and the agent command.
- **May import:** `config`, `engine`. Its tests also import `board`.

## internal/workdir

- **Does:** makes and removes each ticket's folder, with one git worktree (a second checkout of a repo, on its own branch) for each repo. It runs `git`.
- **Must not:** know about stages, the board or the engine. It is given ticket ids and a layout, and does not read the config.
- **May import:** no module of ours.

## internal/workdir/gittest

- **Does:** makes throwaway git repos for tests.
- **Must not:** be imported by code that is not a test.
- **May import:** no module of ours.

## internal/lockfile

- **Does:** lets one process at a time hold a named lock on this computer, and says whether a live process holds it.
- **Must not:** know what the lock protects. It does not know the board, the engine or the file names that `cmd` picks.
- **May import:** no module of ours.

## internal/historyfile

- **Does:** keeps the engine's counts and the config fingerprint between runs in a file. It is the one home for that file's format.
- **Must not:** count or decide anything, or hash the config. The engine counts, and `config` hashes.
- **May import:** `atomicfile`, `engine`.

## internal/eventlog

- **Does:** appends one JSON line for each decision to a file. It is the one home for that file's format.
- **Must not:** make decisions, read the log back for the engine, or write anything but decisions.
- **May import:** `engine`.

## internal/atomicfile

- **Does:** saves a file so that a crash leaves the old content or the new, never half of it.
- **Must not:** know what the file holds.
- **May import:** no module of ours.

## internal/snapshot

- **Does:** turns the engine's ticket statuses into the status snapshot, one JSON document. It is the one home for the snapshot's format.
- **Must not:** work out a status or know any rule. The engine does that. It reads no files.
- **May import:** `engine`.

## Outside the modules

- `adapters/` holds programs that read the status snapshot. An adapter runs engine commands and imports no engine code, so it is not a module.
- `examples/`, `testdata/` and `use-cases/` hold configs and test files. They hold no Go code that the engine imports.
