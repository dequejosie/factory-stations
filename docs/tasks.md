# Tasks for slices 1-12

Repo: `factory-stations`. Command: `stations`. Data folder: `~/.stations/`.
Language: Go, standard library only. Every slice starts with a failing test.

## Where things stand

**Done** means the code is built with its tests and `go test ./...` passes (last run 2026-12-11). **Not started** means the slice is only a plan: there is no code for it yet.

| Slice | What | Status |
|---|---|---|
| 1 | schema and `stations validate` | done |
| 2 | `stations graph` | done |
| 3 | engine core with fake stages | done |
| 3b | one home for what a kind means | done |
| 4 | human stage resume | done |
| 5 | real `dispatch` | done |
| 6a | one run at a time | done |
| 6 | GitHub board | done, and checked by hand |
| 6b | history file records the config and each decision | done |
| 6c | an attempt limit the engine applies | done |
| 6d | one shared board for several factories: a Stage field and a Factory field | done, not checked by hand yet |
| 7 | a time limit for stage commands | done |
| 8 | the agent stage | done, and checked by hand |
| 8b | a working folder per ticket | done, and checked by hand with Claude Code |
| 12a | `stations status` | done |
| 12c | `stations status --json` | done |
| 12f | the orchestrator skill: repeat `dispatch` and report | not started |
| 12e | `stations decide` | not started |
| 12b | stage trail and attempt history | not started |
| 12g | helper sessions for tickets that need a person | not started |
| 12d | the Herdr pane | not started, draft |
| 9a | lanes | not started |
| 9b | budget and hours | not started |
| 10 | install, release and CI | not started |
| 11 | port the first use case | not started |

Slices that are not started are listed in build order.

## Path to the first orchestrator run

Goal: run the factory in `use-cases/a11y-bug-fix/` from the orchestrator, in a terminal tab. This needs 12a, 12c and 12f only. The rest of slice 12, and slices 9a, 9b, 10 and 11, come after.

Main path. Steps 1-3 each edit `cmd/stations/main.go`, so they run one after the other. Steps 4 and 5 are runs that need the steps before them.

| Order | Task | Depends on |
|---|---|---|
| 1 | 12f item 1 and the Go tests of item 6: `dispatch` exit codes 3 and 4 | nothing |
| 2 | 12a: `stations status` | 1, because both edit `main.go` |
| 3 | 12c: `stations status --json` | 2, and `workdir.PathOf` below |
| 4 | 12f hand check: `/run-factory` on a copy of the example | 3, and the `run-factory` adapter below |
| 5 | The first real run of the a11y factory with `/run-factory` | 4, and a11y plan step 4 |

Side tasks. Each one touches its own files, so it can run beside the main path:

| Task | Files | Depends on |
|---|---|---|
| 12f items 2-5 and the shell tests of item 6: the `run-factory` skill and `watch.sh` | `adapters/claude-code/run-factory/` | only the exit codes and snapshot as 12f describes them; its tests use a fake `stations` |
| 12c item 3, the `workdir` half: `PathOf`, used by `Prepare` and `CleanUp` | `internal/workdir/` | nothing |
| a11y plan steps 1 and 2 | `use-cases/a11y-bug-fix/tests/flow.test.sh`, `stations.json` | nothing |
| a11y plan step 3 | `use-cases/a11y-bug-fix/scripts/agent.sh`, `tests/agent.test.sh` | nothing |
| The banned-words check of slice 10 item 3 (optional) | `scripts/` | nothing |

The a11y plan is [plan-fewer-stages.md](../use-cases/a11y-bug-fix/docs/plan-fewer-stages.md). Its step 4 comes after steps 1-3, and step 5 after step 4, because they edit the same files. Steps 5 and 6 and the docs part of 7 are not needed for the first run. The first run does step 7's hand check without the points that steps 5 and 6 add. It confirms that the install runs inside Reproduce, that the ticket reaches Confirm in 2 passes, that the event log shows the moves, and how long Reproduce takes against its 45m `timeout`.

Only the coordinating session edits this file, so parallel branches do not conflict here.

Assumed for this order. If one is wrong, the order changes:
- The first real run uses a board file. A shared GitHub board adds the hand check of 6d, and moving the a11y config onto the shared columns after a11y plan step 4. Step 4 is the plan's last stage change, so the shared columns then fit the final stage list.
- A person sets an outcome by editing the board file or the GitHub Outcome field. `stations decide` (12e) and helper sessions (12g) come after the first run.
- There is no daily spend limit for the first run. The stage `timeout` and the attempt limit of 3 bound the cost. A daily limit would put 9b on the path.
- The first real ticket waits for a11y plan steps 1-4. Changing stages after real tickets exist means fixing the board and running `--accept-config`.

## Words used in this project

Each word has one meaning. If a doc or test needs a second meaning, pick a new word.

- **Engine:** the program in this repo. It moves tickets between stages.
- **Use case:** one factory's stage list, skills and scripts, kept apart from the engine. The first real one lives in `use-cases/` in this repo for now, and moves to its own repo when a teammate first installs the engine.
- **Factory:** the engine plus one use case's stage list.
- **Stage:** one step of a factory, with a name, a kind and rules. Say "stage", never "station". "Stations" is only the project's name.
- **Kind:** what a stage does. `agent` runs an AI with skills. `script` runs a command. `human` waits for a person. `done` means the ticket is finished.
- **Ticket:** one piece of work that moves through the stages.
- **Board and column:** the board is where tickets are tracked. A column is a ticket's status on the board. Stages may share a column. The engine reads a ticket's stage from the board's Stage field. A ticket with no stage is placed by its column (slice 6d).
- **Factory name:** the optional `factory` in a config. It marks which tickets belong to this factory when several factories share one board (slice 6d).
- **Intake column:** the column where a person puts a new ticket for a factory. A ticket there with no stage enters the first stage.
- **Source:** a command that lists new tickets. New tickets enter at the first stage in the list.
- **Outcome:** the word a stage reports when it ends, such as `succeeded`, `failed` or `approved`. Only the stage's own transitions read it.
- **Transition:** a rule with a condition (`when`) and a target stage (`to`). The first condition that is true wins.
- **Error:** a stage command that fails, writes no result, runs too long, or has no matching transition. It sends the ticket to the stage named in `onError`.
- **Dispatch:** one pass of the engine. It looks at every ticket and runs the stage each one is in.
- **Lane:** a queue that runs one stage at a time. Stages in different lanes can run together.
- **Extension point:** a generic hook (such as `settings`) where a use case adds its own knowledge without the engine learning it.
- **Fingerprint:** a hash of the whole stage list. The history file keeps it, so a changed config is noticed.
- **Attempt id:** `<ticket>/<stage>/<attempt>`. A stage puts it in what it creates outside, so a second run finds it instead of creating it twice.
- **Event log:** a file with one line per decision, saying which rule matched.
- **Ticket folder:** a folder for one ticket, with a checkout of each repo on the ticket's own branch. Stage commands run in it when the config has `repos`.
- **Module:** a folder under `internal/`, or `cmd/stations`, with one focus. [modules.md](modules.md) says what each one does. It is not a Go module.
- **Slice:** one small piece of building this project. It has nothing to do with stages.
- **Ticket status:** the engine's one-word answer to "what happens to this ticket next": `queued`, `running`, `waiting`, `stuck` or `done`. It is not the board's Status field, which holds the column.
- **Factory state:** `busy` while a dispatch holds the lock, else `idle`.
- **Status snapshot:** one JSON document, printed by `stations status --json`, with the factory state and every ticket's status.
- **Action:** an outcome a person may set now for a waiting ticket. The snapshot lists them.
- **Trail:** every stage of one ticket in config order, with what happened in each.
- **Adapter:** a program outside the engine that reads the status snapshot and shows it or acts on it. It runs engine commands and imports no engine code.
- **Orchestrator:** one Claude Code session that runs the `run-factory` skill. It repeats `dispatch`, reports what changed and opens helper sessions. It is an adapter.
- **Helper session:** a new Claude Code session for one ticket that needs a person. It explains the ticket and, once the person agrees, runs `stations decide`.
- **Launcher:** the command that opens a helper session in a terminal. A person picks it; the repo names none.

## The boundary: the engine vs a use case

Two repos. A use case depends on the engine, never the other way round.

**`factory-stations` (the engine) knows only:** stages, columns, transitions, outcomes,
the human stage, lanes, budget, hours, the event log, a `Board` interface, a way to run a
stage command, and a way to list new tickets from a source command.
It never knows what a stage does, what a ticket is about, or which skills or people are involved.

**A use-case repo (the first one is an existing factory) owns:** its `stations.json` stage list, its skills,
its stage scripts, its ticket ids, thresholds, the rules of its own work, and its dashboard extras.

Where the engine would otherwise need use-case knowledge, it gets an extension point instead:

| Use-case need today | Extension point in the engine |
|---|---|
| "Tickets under one parent, assigned to me" | `sources`: a command that prints ticket ids as JSON (planned, not built) |
| Thresholds, dependencies between stages, repos | `settings` on a stage: the engine ignores them and passes them to the stage |
| A check that must run on every dispatch | stage `trigger`: `column` (runs when a ticket is in the stage's column, the default) or `every-dispatch` (accepted, not used yet) |
| Extra board fields | `boardFields` in the config; a stage result may set them (planned, not built) |
| "Only a person moves a ticket into this column" | `entry: "manual"` on a stage |
| Cards and buttons only one factory needs | use-case dashboard panels, added later |

Checks that keep the boundary honest:
- (Planned, not built.) CI fails if the engine repo contains any word on a banned list of use-case names. The list lives in `scripts/banned-words.txt`, which the check skips.
- `use-cases/` holds real factories, one folder each. Each folder is self-contained: its own `stations.json`, skills, scripts and tests. No Go code in the engine imports or names anything in it, and it depends on the engine only through the command and the config. The banned-words check skips `use-cases/`.
- `examples/` holds only made-up factories. One of them is not about software at all (for example, a 3-stage content factory).
- The first use-case repo is the engine's test case (slice 10, after the engine works with the made-up examples). The forms-factory port lives in its own repo on its own branch, never in this one. The a11y bug-fix factory is the exception: it starts in `use-cases/a11y-bug-fix/` because engine gaps found while running it are fixed alongside it. Moving a folder out must need no engine change.
- The old dispatcher keeps running real tickets during the port. The new engine first runs in dry-run against the real board and must make the same decisions. It replaces the old dispatcher only after the owner says so.
- Anything the port cannot express in config becomes a change to the engine's extension points, not a special case.

## Layout

What each module does, must not do and may import is in [modules.md](modules.md).

```
factory-stations/
  go.mod
  cmd/stations/main.go        the command; only wires things together
  internal/config/            reads and checks the stage list (slice 1)
  internal/graph/             prints the diagram (slice 2)
  internal/engine/            picks the next stage for a ticket (slice 3)
  internal/shellrunner/       runs script and agent stages as shell commands and reads their result file
  internal/board/             the Board interface, a board in memory, and a board in a JSON file
  internal/githubboard/       a board kept on a GitHub project (slice 6)
  internal/lockfile/          one dispatch at a time on this computer (slice 6a)
  internal/eventlog/          one JSON line per decision (slice 6b)
  internal/historyfile/       keeps the engine's counts between runs in a file
  internal/atomicfile/        saves a file so a crash never leaves half of it
  internal/workdir/           makes and removes each ticket's folder (slice 8b)
  internal/workdir/gittest/   throwaway git repos for tests
  internal/githubboard/githubtest/  a fake GitHub for tests
  internal/expr/              the `when` condition language
  testdata/good.json          a valid config; good.mmd is its diagram
  testdata/invalid/           one bad config per validation error
  examples/three-stage.json   a made-up factory that proves the engine is generic; three-stage.board.json is its board
  internal/snapshot/          turns the engine's status into the JSON snapshot; knows no rules (12c)
  internal/snapshot/testdata/ the golden file that pins the snapshot's field names

Planned (slice 12):
  adapters/claude-code/run-factory/  the orchestrator skill, watch.sh and open-helper.sh (12f, 12g)
  adapters/herdr/             the Herdr pane (12d)
```

## The config (v1)

```json
{
  "agentCommand": "claude -p \"$STATIONS_PROMPT\"",
  "stages": [
    { "id": "draft",  "name": "Draft",  "kind": "agent", "column": "Draft", "timeout": "30m",
      "skills": ["write-draft"], "transitions": [ { "when": "outcome == 'succeeded'", "to": "review" } ],
      "onError": "needs-attention" },
    { "id": "review", "name": "Review", "kind": "human", "column": "Review",
      "transitions": [ { "when": "outcome == 'approved'", "to": "done" } ] },
    { "id": "needs-attention", "name": "Needs attention", "kind": "human", "column": "Needs attention" },
    { "id": "done", "name": "Done", "kind": "done", "column": "Done" }
  ]
}
```

Stage properties: `id`, `name`, `kind` (agent | script | human | done), `column`, `skills`,
`run` (script command), `maxAttempts`, `timeout`, `lane`, `entry` ("manual" or empty), `transitions`
(ordered list of `when` + `to`), `onError`, `onTimeout`, `trigger`, `settings`. The first stage in the list is where new tickets enter.
Every stage needs a `name`, and no two stages may share one, because the board's Stage field shows it. Stages may share a `column`.

Top-level properties, all optional:
- `agentCommand`: the shell command an `agent` stage runs (slice 8).
- `repos`: repo names, such as `["web-app", "api"]`. With `repos`, each ticket gets a ticket folder (slice 8b).
- `reposDir`: the folder that holds one clone of each repo, named after the repo. Needed with `repos`.
- `workRoot`: the folder that holds the ticket folders. Needed with `repos`. Keep it outside every clone.
- `factory`: this factory's name, for a board that several factories share (slice 6d). It may use only letters, digits, `-` and `_`, because it goes into file names. With it, the engine skips every ticket whose `factory` is different or empty.
- `intakeColumn`: the column where a person puts a ticket for this factory to pick up (slice 6d). Without it, the first stage's column is used.

`reposDir` and `workRoot` may start with `~/` for the home folder.

What every stage command (script or agent) gets:
- `STATIONS_TICKET_ID`, `STATIONS_STAGE_ID` and `STATIONS_ATTEMPT_ID`.
- `STATIONS_RESULT_FILE`: the path to write `stage-result.json` to. It is never inside a repo.
- `STATIONS_CONFIG_DIR`: the folder that holds the config file, so a factory's commands can find its own scripts and skills.
- `STATIONS_SETTINGS_FILE`: the path of `stage-settings.json`, which holds the attempt id and the stage's `settings`.
- `STATIONS_REPO_PATH_<NAME>`: with `repos`, the checkout of each repo. `<NAME>` is the repo name in capitals, with `-` turned into `_`.
- An `agent` stage also gets `STATIONS_PROMPT`.

The command runs in the ticket folder when the config has `repos`, and in a new empty folder when it does not.

## Slice 1 - schema and `stations validate`  (YOU write, Claude reviews)  [done]

Principle: 3 (one job, testable alone). Package `internal/config` knows nothing about GitHub or the engine.

Write these tests first, watch them fail, then make them pass:

1. Loads `testdata/good.json` and returns the stages in order.
2. Unknown `kind` -> error naming the stage: `stage "gate": unknown kind "scirpt"`.
3. Transition to a stage that does not exist -> `stage "gate", transition 2: unknown target "reveiw"`.
4. Two stages with the same `id` -> error.
5. A stage no other stage can reach, and that is not the first stage in the list -> error.
6. A stage with no path to a human stage -> error.
7. A stage with `entry: "manual"` that an agent or script stage transitions to -> error.
8. `kind: agent` without `skills`, or `kind: script` without `run` -> error.
9. A `when` that does not parse -> error naming the stage and transition.
10. ~~Two stages with the same `column` -> error.~~ Replaced in slice 6d: a stage with no `name`, or two stages with the same `name` -> error.

Finished when: `go test ./internal/config` passes and `stations validate <file>` prints
`ok` (exit 0) or each error on its own line (exit 1).

Claude's part: review each test and function, explain what idiomatic Go would change, and answer questions.

## Slice 2 - `stations graph`  (Claude writes, you review)  [done]

Principle: 2 (one home for the stage list; the diagram is generated, never hand-drawn).

1. Test: for `testdata/good.json`, `graph.Mermaid(stages)` equals `testdata/good.mmd`.
2. Test: a human stage is drawn with a different shape; a transition label shows its `when`.
3. `stations graph <file>` prints Mermaid text.

## Slice 3 - engine core with fake stages  (Claude writes, you review)  [done]

Principles: 1 (the engine talks to a `Board` interface, not to GitHub), 3 (engine knows nothing about skills or Claude).

1. `Board` interface: `Tickets() []Ticket`, `Move(ticketID, column)`. In-memory version for tests.
2. Stage result file: `stage-result.json` with `outcome`, `reason`, `links`, `cost`.
3. Tests, each written first:
   - A ticket in column Draft runs the Draft stage's command; the outcome `succeeded` moves it to Review.
   - The first matching transition wins when several match.
   - No transition matches -> goes to the stage's `onError`.
   - The stage command exits non-zero or writes no result -> goes to `onError`.
   - `failuresInARow` and `attempts` are counted per ticket per stage and can be used in `when`.
   - A stage never moves a ticket itself; only the engine calls `Move`.
4. `stations dispatch --dry-run <config> <board-file>` prints what it would run and where it would move each ticket, and changes nothing.

Finished when: `go test ./...` passes and the dry-run prints correct decisions for `examples/three-stage.json`.

## Slice 3b - one home for what a kind means  (Claude writes, you review)  [done]

Principle: 2. Four packages (validate, engine, plan, graph) each compare against the kinds `human`, `done`, `agent` and `script`. Adding a kind would mean editing all four.

1. Test: `Kind.Info()` gives each kind's role (runs by itself, waits for a person, or finishes) and the fields it needs. An unknown kind is reported as unknown.
2. Test: for every kind in `config.Kinds()`, `Dispatch` calls the runner only if the kind runs by itself.
3. `validate`, `engine`, `plan` and `graph` ask the table. Existing tests stay green.

Finished when: `go test ./...` passes and no non-test file outside `internal/config` names a kind constant.

## Slice 4 - human stage resume  (Claude writes, you review)  [done]

Principles: 1 (a person's answer reaches the engine through the `Board`), 2 (the engine takes a human stage's transitions, which `validate` and `graph` already show).

A person ends a human stage by setting the ticket's outcome on the board. The engine then follows that stage's transitions, like for any other stage.

1. `Ticket` gets an `outcome`, empty until a person sets it. `Move` clears it, so a decision is used once.
2. Tests, each written first:
   - A ticket in a human stage with no outcome is left alone.
   - With outcome `approved`, it follows the first matching transition and the outcome is cleared.
   - No transition matches -> `onError`. With no `onError`, the ticket stays, the outcome stays, and the decision says why.
   - When a person decides, `failuresInARow` goes back to 0 for that ticket. `attempts` still counts.
   - A ticket fails the gate 3 times, a person answers `retry`, and one more failure does not send it straight back to the person.
3. `stations dispatch --dry-run` shows what a person's outcome would do. It uses the same decision code as `Dispatch`.

Finished when: `go test ./...` passes and the dry run for `examples/three-stage.json` shows the decision for a ticket whose board entry has an outcome.

## Slice 5 - real `dispatch`  (Claude writes, you review)  [done]

Principles: 1 (a file board replaces the in-memory board without touching the engine), 3 (saving the counts is its own piece, separate from the engine's decisions).

`stations dispatch <config> <board-file>` runs one pass: it runs stages, moves tickets and saves everything. Run `--dry-run` first on a real board.

1. `Board.Move` returns an error, because a real board can fail. A move of an unknown ticket is an error too.
2. A file board reads the board file and saves it after every move, so a crash loses nothing. It writes a temporary file and renames it, so a crash cannot leave half a file.
3. The engine can export its counts (`attempts`, `failuresInARow`) and load them back. A file next to the board file holds them: `<board-file without .json>.history.json`. A missing file means empty counts.
4. Tests, each written first:
   - A failed `Move` shows in the decision and does not stop the other tickets.
   - Counts saved by one run are used by the next run.
   - The file board's moves are on disk when the program ends, and the person's outcome is cleared.
   - `stations dispatch` on a copy of `examples/three-stage.json` runs the stage, moves the ticket, and saves the board and the counts.
5. Each decision is printed on one line.

Finished when: `go test ./...` passes, and two runs of `stations dispatch` on a copy of the example give the same result as one engine running twice.

## Slice 6a - one run at a time  (Claude writes, you review)  [done]

Principles: 3 (the lock is its own small piece; the engine does not know about it), 2 (the board's history file and its lock file get their names from one place).

Two `dispatch` runs on one board could move the same ticket twice. A real board makes this likely, so this comes before the GitHub board.

1. A `lockfile` package: `Acquire(path)` makes the lock file, and releasing it removes the file. The file holds the process id of its owner.
2. A lock left by a process that is no longer running is taken over. A crash must not block every later run. This uses a unix call, so macOS and Linux only.
3. One function gives the base path for a board's saved state. The history file is `<base>.history.json` and the lock is `<base>.lock`.
4. Tests, each written first:
   - A second `Acquire` on the same path fails, and the error names the other process id.
   - After a release, the next `Acquire` works, and the lock file is gone.
   - A lock file whose process is dead is taken over.
   - `stations dispatch` while another run holds the lock exits with 1, says so, and changes nothing.
   - `stations dispatch --dry-run` ignores the lock, because it only reads.
   - The lock is released after a run, also when the run fails.

Finished when: `go test ./...` passes, and starting a second `stations dispatch` while the first is still running refuses to start.

## Slice 6 - GitHub board  (Claude writes, you review)  [done, checked by hand]

Principles: 1 (a GitHub board replaces the file board without touching the engine), 3 (talking to GitHub is a small client; the board turns its answers into tickets).

A ticket is an issue or pull request on a GitHub project. Its column is the project's Status field. A person ends a human stage by setting the project's Outcome field. Move clears that field, like the file board does.

1. `Board.Tickets` returns an error, because a real board can fail to list. `Dispatch` then does nothing and reports the error.
2. A `Client` interface with one method that sends a GraphQL query and returns the JSON. The real client runs `gh api graphql`, so there is no token handling in this repo. Tests use a fake client.
3. The GitHub board:
   - `Tickets` reads every item of the project, across pages. A ticket's id is `owner/repo#number`. Items that are not issues or pull requests are skipped.
   - `Move` sets Status to the named column and clears Outcome. A failure comes back as an error.
4. `stations init <config> github:<owner>/<project-number>` adds a Status option for each stage column and an Outcome field when they are missing. It never removes or renames anything. `--dry-run` lists what it would add.
5. `stations dispatch` and `dispatch --dry-run` accept `github:<owner>/<project-number>` in place of a board file. The history and lock files go in the data folder, named after the project.
6. Tests, each written first:
   - With a fake client: items become tickets with the right id, column and outcome.
   - With a fake client: a project with 250 items is read in full.
   - A failed `Move` returns an error, and `Dispatch` shows it and carries on with the other tickets.
   - A failed `Tickets` makes `Dispatch` do nothing and return the error.
   - `init` adds only what is missing, and a second `init` adds nothing.
   - `dispatch --dry-run` on a GitHub board sends no change to GitHub.
   - The real client runs `gh api graphql` with the query. The test puts a fake `gh` script first on the path.

Finished when: `go test ./...` passes. Then check by hand against a throwaway GitHub project: `init`, `dispatch --dry-run`, then `dispatch` moves a ticket, and an outcome set in the GitHub page is read on the next run.

Kept open on purpose, because a team will later run this in CI:
- Only one function reads the board argument (`github:<owner>/<project-number>`), so a project name can be accepted later without touching anything else.
- Saved counts and the lock are each read and written in one place. A CI run has no local disk to keep them on, so a later slice may store the counts on the project and use the workflow's own concurrency setting instead of the lock file.
- Nothing in the engine or the board names a local path or a user's home folder.

Checked by hand: adding Status options through the API keeps the Status of items that already have one, as long as the existing options are sent with their ids. So `init` does not refuse on a project with items.

## Slice 6b - the history file records the config and each decision  (Claude writes, you review)  [done]

Principles: 2 (the history file already has one reader and writer; the config hash goes through the same one), 3 (hashing the config is its own small piece, and so is the event log, because slice 12 adds events the history does not need), 4 (the history may later live on the board for CI, so keep it behind that one function).

A renamed column or a changed `when` in the middle of a ticket's life can send tickets somewhere nobody planned. The engine should refuse to resume when the config changed. And when a ticket moves somewhere surprising, today only the printed line says why, and it is gone after the run.

1. `config.Fingerprint(config)` returns a hash of the whole stage list as parsed, including each stage's `skills` names and `settings`.
2. The history file stores that hash. A `dispatch` whose config hashes differently from the stored one, on a history that is not empty, refuses: it exits 1, says the config changed, and changes nothing. `--accept-config` stores the new hash and goes on. `--dry-run` reports the change and exits 0.
3. Every decision is appended as one line of JSON to `<base>.events.jsonl`: time, ticket, stage, outcome, which `when` matched (or why `onError` or `onTimeout` was used), and the target column. The dry run writes none.
4. Tests, each written first:
   - Two configs that differ in one transition, one skill name or one setting have different hashes. The same config read twice has the same hash.
   - A first run stores the hash. A second run with the same config goes on.
   - A changed config makes `dispatch` exit 1 and change nothing. With `--accept-config` it goes on.
   - An empty history accepts any config.
   - Each decision adds one line to the event log, and the line names the `when` that matched.
   - `--dry-run` with a changed config reports it and writes nothing.

Finished when: `go test ./...` passes, and changing one `when` in a copy of the example makes the next `dispatch` refuse.

Decided while building (both can change later):
- Only skill names count in the hash, not the skill files, because the engine does not know where skills live. A `fingerprint` command in the config could add that later.
- The event log has no cap. Leave it until it hurts.
- The history file is now `{"configFingerprint": ..., "counts": ...}`. A file in the old format (counts only) is still read, and gets a fingerprint on the next run.

## Slice 6c - an attempt limit the engine applies  (Claude writes, you review)  [done]

Principles: 2 (the limit is written once: an engine default that a stage's `maxAttempts` can replace), 3 (the engine only counts and routes; it does not know why a stage loops).

Today a loop has a cap only when the config author writes something like `failuresInARow >= 3` in a `when`. A config that forgets lets a script, or an agent that costs money each time, run forever.

1. A stage may set `maxAttempts`, a whole number of at least 1. A stage without it gets the engine's default.
2. The engine counts the runs of a stage for a ticket since a person last decided for that ticket. The existing `attempts` never resets and `failuresInARow` counts only failures, so this is a new count. A person's decision (slice 4) resets it.
3. When that count has reached the limit, the engine does not run the stage again. The ticket goes to `onError`. With no `onError`, it stays put and the decision says the limit was reached.
4. `validate` rejects a `maxAttempts` that is below 1, and a `maxAttempts` on a `human` or `done` stage, because a person is the limit there.
5. Tests, each written first:
   - A stage that loops to itself on `succeeded` runs `maxAttempts` times, then the ticket goes to `onError`.
   - With no `maxAttempts`, the default applies.
   - A person's decision starts the count again.
   - With no `onError`, the ticket stays and the decision names the limit.
   - A stage that finishes before the limit is not affected.
   - `validate` rejects the bad values above.

Finished when: `go test ./...` passes, and a copy of the example with a stage that always loops stops after the limit without any `failuresInARow` rule in its config.

Decided: the default is 3 (`config.DefaultMaxAttempts`, the one place it is written). It is a constant, not an environment variable, because the limit changes what the engine does and should be the same on every machine. A `defaultMaxAttempts` field in the config can be added when someone needs one.

## Slice 6d - one shared board for several factories  (Claude writes, you review)  [done, not checked by hand yet]

Principles: 1 (the `Board` interface stays the only door to a board), 2 (column names live only in the config, and the rule for state file names is written once), 3 (finding a ticket's stage and filtering by factory are each one small piece), 4 (every change adds a field and old configs and boards keep working).

Today a ticket's column is its stage, so each factory needs its own columns. A team cannot have one board with the same columns for every factory. This slice splits the idea in three. The **column** is the team's shared status. The **stage** is where the ticket is inside a factory. The **factory name** says which factory owns the ticket.

1. A ticket gets two more board fields, `stage` and `factory`. Both are empty on a board that does not use them.
2. A config may set `factory` (a name of letters, digits, `-` and `_`, because it goes into file names) and `intakeColumn`. Both are part of `config.Fingerprint`, and an unset field leaves the hash as it was.
3. Stages may share a column. This replaces test 10 of slice 1: delete `testdata/invalid/duplicate-column.json` and its row. `validate` instead requires every stage to have a `name` and every `name` to be different, because the Stage field shows names. (Today `name` is not checked at all. Every shipped config already sets it.)
4. The engine finds a ticket's stage in this order:
   1. The ticket has a `stage`: use that stage. A name no stage has is a decision that says so, and nothing runs.
   2. No `stage`, and the ticket is in the intake column: it enters the first stage.
   3. No `stage`, and exactly one stage uses the ticket's column: use it. This keeps a board that has only columns working as it does today.
   4. Otherwise nothing runs, and the decision says the ticket has no stage and which column it is in.
5. When the config sets `factory`, the engine skips every ticket whose `factory` is different or empty, and prints no line for it. Without `factory` the engine takes every ticket, as today.
6. `Board.Move` takes the stage name and the column. It sets both and clears the outcome. The printed line and the event log name the stage and the column. The engine learns `factory` and `intakeColumn` through one setter, like `CleanUpWith`, so `engine.New` keeps its signature. `Plan` (the dry run) must use the same lookup and the same factory filter as `Dispatch`, so both call one function.
7. A file board reads and saves `stage` and `factory` on each ticket.
8. A GitHub board reads two more project fields, `Stage` and `Factory`, and `Move` sets `Status` and `Stage` together. A project with no `Stage` field still works: `Move` then sets `Status` only. A project that has the field but no option for the stage is an error that says to run `stations init`. `stations init` adds what is missing: a Status option for each column, the `Outcome` field, and, when the config uses them, the `Stage` field with an option for each stage name and the `Factory` field with an option for the factory name. The config uses the Stage field when it sets `factory` or when two stages share a column; that rule is written once, in `config`. A config that uses neither adds nothing new, so old projects and old tests are unchanged. `init` still never removes or renames anything.
9. The saved state of a factory (counts, lock, event log) is named after the board and the factory, so two factories on one board do not share a lock or overwrite each other's counts. The one function that gives the base path adds the factory name. With no `factory` the path is as it is today.
10. Tests, each written first:
    - Two stages that share a column pass `validate`. Two stages with the same name fail, naming both.
    - A bad `factory` name fails. A config with neither new field has the same fingerprint as before, and setting either changes it.
    - A ticket with a `stage` runs that stage even when other stages share its column.
    - A new ticket in the intake column enters the first stage. A ticket with no stage in a column shared by two stages does not run, and its decision names the column.
    - A ticket with an unknown stage name does not run, and its decision names the name.
    - With `factory` set, a ticket of another factory, and a ticket with no factory, are skipped without a line. Without `factory`, every ticket is handled and the existing tests still pass unchanged.
    - `Move` on the memory board and the file board sets the stage and the column and clears the outcome. A file board with `stage` and `factory` round-trips.
    - With a fake GitHub client: items become tickets with the right stage and factory. `Move` sets `Status` and `Stage` and clears `Outcome`. `init` adds only what is missing, a second `init` adds nothing, and `init --dry-run` sends no change.
    - Two configs with different factory names on one GitHub project get different history and lock paths, and one can run while the other holds its lock. A config with no `factory` keeps today's paths.
    - `stations dispatch` on a copy of `examples/three-stage.json` and its board, with a `factory` and shared columns added, runs only the tickets that carry that factory.

Finished when: `go test ./...` passes. Then check by hand on a throwaway GitHub project: `init`, then a ticket with the factory set, put in the intake column, moves to the shared working column and shows its stage in the Stage field. A second factory's ticket on the same project is left alone.

`go test ./...` passes. The hand check on a throwaway GitHub project has not been done yet. It must confirm two things the fake GitHub cannot: `init` can create a single-select field with its options in one request, and a project read works when the Stage or Factory field is missing.

Then, as a follow-up outside the engine, edit `use-cases/a11y-bug-fix/stations.json` to use the team's columns, its `factory` and its `intakeColumn`. That edit belongs to the use case, so it is not part of this slice.

Decided so far (each can change later):
- A person does two things to hand a ticket over: set its Factory and put it in the intake column. A later slice could take the factory from a label.
- Stages where a person acts get no column of their own. They stay in the shared working column, and a saved board view filtered on those stages shows what waits for a person.
- A ticket whose last stage is a `done` stage may stay in a working column, so the finished column only ever means the work is really finished. The `done` kind still triggers the cleanup of slice 8b.
- [ticket-status-design.md](ticket-status-design.md) works out status from the column. After this slice it must read the stage. Slice 12a does this.

Found while checking the plan against the code:
- `Plan` (the dry run) also looked a stage up by column, and the plan did not say so. Item 6 now does.
- `name` was never required, yet the Stage field shows it. Item 3 now requires it.
- GitHub `init` can only add options to a field that exists. Item 8 now says when it creates the fields.
- `workdir.New` is given every ticket id on the board for its collision check. With several factories on one board it should get only this factory's tickets, so the engine's factory filter is exposed for `ticketFolders` to use.

Decided while building (each can change later):
- The engine gets the factory name and the intake column as one `engine.Scope`, through `WorkIn`. `Scope.Owns` is the factory filter. One function finds the stage of each owned ticket, and `Dispatch` and `Plan` both call it.
- A decision carries the target column. The printed line ends with it, for example `T-1: fix -> check (outcome "succeeded") in column "Working"`. The event log has a new `to` field with the target stage's id, next to `stage` (where the ticket came from) and `column`.
- A ticket with no stage in a column that no stage uses still says `no stage uses column "X"`. In a column that several stages use, it says the ticket has no stage and names the column. The dry run shows the same reason.
- The saved state of a factory is `<base>.<factory>`, for example `github-acme-4.bug-fix.history.json`. A dot cannot appear in a GitHub owner or a factory name. A board file can still be named anything, so a board file called `board.bug-fix.json` with no factory shares state with `board.json` and factory `bug-fix`.
- `init` adds a Status option for `intakeColumn` too, because a person puts tickets there. It lists a shared column once.
- The Stage and Factory fields are read as single-select fields only, because `init` makes them that way. `Outcome` still accepts text too.
- With `factory` set, a GitHub project with no Factory field gives every ticket an empty factory. The engine then skips them all and prints `nothing to do`. Run `stations init` first.

Not decided: a ticket that a person drags to another column by hand keeps its old Stage value, and the engine trusts the Stage over the column. A person who drags a finished ticket to the final column must also clear the Stage, or the stage runs again. A later slice could compare the two and stop.

Not decided: the Stage field holds stage names, so renaming a stage in the config leaves old tickets with a name no stage has. The decision then says so. Whether `init` should offer to fix it is left for later.

## Slice 7 - a time limit for stage commands  (Claude writes, you review)  [done]

Principles: 1 (the engine only routes a timeout; the runner enforces it), 2 (a stage's time limit is written in one place, its `timeout` field).

`onTimeout` is checked by `validate` but nothing ever times out. A script that hangs blocks the whole `dispatch` pass, so this comes before the agent stage.

1. A stage gets an optional `timeout`, written as a duration such as `"10m"`. No `timeout` means no limit, as today.
2. `validate` reports a `timeout` that does not parse or is not above zero, naming the stage. It also reports an `onTimeout` on a stage with no `timeout`, because that rule could never run.
3. `RunRequest` carries the limit. The shell runner stops the command when the limit passes. It stops the whole process group, because a shell leaves the commands it started running when only the shell is killed.
4. A runner reports a timeout with its own error. The engine sends the ticket to `onTimeout`, or to `onError` when the stage has no `onTimeout`. A timeout counts as a failure in `failuresInARow`, and the decision says it timed out.
5. The dry run shows the limit next to `would run`.
6. Tests, each written first:
   - `validate` rejects a bad duration, a zero duration, and an `onTimeout` with no `timeout`.
   - A command that sleeps past its limit returns the timeout error soon after the limit, and a command that finishes in time works as before.
   - A command that starts a background process is stopped too, and the call does not hang.
   - The engine sends a timed-out ticket to `onTimeout`, falls back to `onError`, and counts the timeout as a failure.
   - `stations dispatch` on a copy of the example, with a stage that sleeps for 30 seconds and a limit of 1 second, moves the ticket to the `onTimeout` stage in about a second.

Finished when: `go test ./...` passes and the last test above holds with the real binary.

## Slice 8 - the agent stage  (Claude writes, you review)  [done, checked by hand with Claude Code]

Principles: 1 (an agent runner is one more `Runner`; the engine does not change), 3 (choosing a runner by stage kind is its own small piece, in `main.go`), 4 (no AI provider is built in; the config names the command).

An `agent` stage runs an AI command with the stage's skills. The config says which command, so any AI tool that can run headless from a shell works, not only Claude Code. It works like a script stage: it runs in an empty temporary folder and writes `stage-result.json` there. (Slice 8b changed this: the result now goes to `$STATIONS_RESULT_FILE`.)

1. A top-level `agentCommand` in `stations.json`: a shell command that reads its prompt from `STATIONS_PROMPT`, for example `claude -p "$STATIONS_PROMPT"`. `validate` requires it when any stage has kind `agent`.
2. A runner for `agent` stages. It builds a prompt from the ticket id and the stage's skills, puts it in `STATIONS_PROMPT`, runs `agentCommand` in the temporary folder through the same shell runner that script stages use, and reads `stage-result.json`. The `skills` names are only text in the prompt. What a skill is, and where it is found, belongs to the AI tool. The stage's `settings` are written to `stage-settings.json` in that folder, and the file's path is in `STATIONS_SETTINGS_FILE`. The engine never reads `settings`.
3. A router that picks the runner by kind: `script` uses the shell runner, `agent` uses the agent runner. A kind with no runner is an error, which sends the ticket to `onError`.
4. The time limit from slice 7 applies. `validate` requires a `timeout` on every `agent` stage, because an agent that loops would cost money without end.
5. Every stage command, script or agent, gets an attempt id, `<ticket>/<stage>/<attempt>`. It is in `STATIONS_ATTEMPT_ID` and in `stage-settings.json`. A crash after a stage ran but before the ticket moved runs the stage again. A stage that posts or creates something outside should put the id in it, and look for the id first.
6. `validate` rejects an `agent` stage whose `succeeded` transition goes straight to a `done` stage. It must first go through a `script` or `human` stage. An agent's own report is a claim, so something else must check the work.
7. Tests, each written first, with `agentCommand` set to a fake script (no real AI tool):
   - The runner runs `agentCommand` with `STATIONS_PROMPT` naming the ticket and every skill, in a new empty folder.
   - The result file is read, including `cost`.
   - A run that writes no result, or exits with an error, comes back as an error that includes the end of the output.
   - `stage-settings.json` holds the stage's settings.
   - A command that is not found gives an error that names the command.
   - `validate` rejects a config that has an `agent` stage but no `agentCommand`.
   - The router sends each kind to its own runner, and an unknown kind to an error.
   - `validate` rejects an `agent` stage with no `timeout`.
   - The attempt id changes with the attempt number and is the same in the variable and in the settings file.
   - `validate` rejects an `agent` stage that goes straight to `done` on `succeeded`, and accepts one that goes through a script stage.

Finished when: `go test ./...` passes. Then check by hand on a throwaway board: an `agent` stage with one small skill moves a ticket, and the cost shows in the result.

Decided:
- What may the headless agent do? Its tool permissions are a safety choice. Start with the narrowest set and let a stage's `settings` widen it.
- Cost: this slice reads it only from the result file the agent writes. Reading a tool's own output would tie the runner to that tool's format. The cost is then only as honest as the skill that writes it; slice 9b decides what to do when it is missing.
- Hand testing uses Claude Code only for now. It passed: a ticket moved through an `agent` stage. The result's `cost` reaches the engine but nothing stores it yet, so slice 9b must record it. A second headless tool is not tried yet, so do not claim provider-neutral until one is.
- A CI machine needs the chosen AI tool installed and signed in. Slice 10 must cover that.

## Slice 8b - a working folder per ticket  (Claude writes, you review)  [done, checked by hand with Claude Code]

Principles: 1 (the runners get a folder from a small piece and do not know how it was made), 2 (the rule that turns a ticket id into a safe name is written once), 3 (making and removing a ticket's folder is its own piece, not part of the engine or the runners), 4 (one `repos` list for the whole flow; merge order, per-stage repos and a `defaultBranch` field are left for later).

Today every stage command runs in a new empty folder that is deleted after the run. A flow that changes code needs the code. A working folder is one folder per ticket, with one git worktree (a second checkout of a repo, on its own branch) for each repo in the config.

1. A top-level `repos` in `stations.json`: a list of repo names, such as `["axe-extension", "walnut"]`, a top-level `reposDir`, the folder that holds the clones, and a top-level `workRoot`, the folder that holds the ticket folders (`~/Deque/work`, outside every clone). `validate` requires `reposDir` and `workRoot` when `repos` is set, rejects a repeated name, and rejects two repos whose variable names (point 5) are the same. The three fields are part of `config.Fingerprint`, and an unset field leaves the hash as it was, so old history files still match.
2. One function turns a ticket id into a safe name, for example `owner/repo#12` into `owner-repo-12`. The ticket folder and the branch both use it. An id that cannot be made safe (such as `..` or an empty id) is an error, and so are two ids on the board that give the same name. Nothing is created outside `workRoot`.
3. A piece makes the ticket's folder `<workRoot>/<safe name>/` with one worktree per repo at `<workRoot>/<safe name>/<repo>`, each on a branch named by the safe name.
   - A repo is made the first time a stage runs for the ticket. If its worktree is already there, it is reused. If the branch exists without the worktree, that is an error naming the repo. This also covers a half-made folder: the next run reuses the repos that were made and makes the rest.
   - Before making a worktree it runs `git fetch` and bases the branch on `origin/HEAD`. If `origin/HEAD` is not set, the error names the fix (`git remote set-head origin -a`). If the fetch fails, the stage fails with an error naming the repo, and the ticket goes to `onError`. A reused worktree is not fetched again.
   - A missing clone gives an error naming the repo.
   - Git commands on one clone never run at the same time, even for two different tickets, because git locks its files and the second command fails. The simplest rule is one lock around all setup. Slice 9a runs stages in parallel, so it needs this.
4. Every stage command (script or agent) runs in the ticket's folder when `repos` is set, and in a new empty folder when it is not. `RunRequest` gets a field that carries the folder path, so the runner never learns how the folder was made. `stage-result.json` and `stage-settings.json` always go in a new temporary folder, never in a repo. Their paths are in `STATIONS_RESULT_FILE` and `STATIONS_SETTINGS_FILE`, and the runner reads the result from the first. The agent prompt says to write the result to `STATIONS_RESULT_FILE`, not "in the current folder". `examples/three-stage.json` writes to `$STATIONS_RESULT_FILE`.
5. The worktree path of each repo is in `STATIONS_REPO_PATH_<NAME>`, where `<NAME>` is the repo name in capitals with `-` turned into `_` (`axe-extension` gives `STATIONS_REPO_PATH_AXE_EXTENSION`). The agent prompt lists them.
6. `Dispatch` cleans up every ticket it finds in a `done` column, whether the engine moved it there or a person did. The cleanup removes the worktrees, the branches and the ticket folder.
   - A worktree with uncommitted changes is never forced. A branch with commits that are not pushed is kept. Either one is reported in the decision's reason, and the ticket stays in `done`.
   - The cleanup is tried again on each later `dispatch`, until it succeeds.
7. `dispatch --dry-run` makes, fetches and removes nothing. The folder piece is reached only through the runner and the `Dispatch` cleanup, never through `Plan`.
8. Tests, each written first, using real git in a temporary folder with throwaway repos:
   - A worktree is made for each repo, on a branch named by the safe name.
   - The safe-name function: `owner/repo#12` works, `..` and an empty id are rejected, and two ids with the same result are rejected.
   - A second stage for the same ticket reuses the folder and sees the first stage's files.
   - A half-made folder (repo A made, repo B's clone missing) is finished on the next run once the clone exists.
   - A missing clone, a branch that exists without a worktree, an unset `origin/HEAD` and a failed fetch each give an error naming the repo.
   - A command runs in the ticket's folder when `repos` is set, and in an empty folder when it is not.
   - `STATIONS_RESULT_FILE` is set, the result is read from it, and neither it nor the settings file is inside any repo.
   - `STATIONS_REPO_PATH_<NAME>` is set for each repo, including a name with `-`.
   - A ticket in `done` is cleaned up, also when no stage moved it there. The folder and branches are gone afterwards.
   - A worktree with uncommitted changes, or a branch with unpushed commits, is kept and reported, the ticket stays in `done`, and the next `dispatch` removes it once the problem is fixed.
   - `--dry-run` leaves the work folder and the clones as they were.
   - `validate` rejects `repos` with no `reposDir` or no `workRoot`, a repeated repo name, and two names with the same variable name.
   - Changing `repos`, `reposDir` or `workRoot` changes the fingerprint, and a config without them keeps its old fingerprint.

Finished when: `go test ./...` passes. Then check by hand on a throwaway board with two small repos: an `agent` stage edits a file in each, a `script` stage sees both edits, a `human` stage holds the ticket for a while and the folder is still there afterwards, and the folder and branches are gone after `done`.

Decided:
- The board does not carry a ticket's title or body, because that is a different job from saying where tickets are. The agent fetches the issue itself, so its stage must allow read access to it, for example `gh issue view`.
- Branches and the folder are kept while a ticket waits at a `human` stage, however long, and removed only at `done`.
- Cleanup does not block `done`: the work is finished and only the cleanup is stuck.

Decided while building (each can change later):
- The safe name: every run of characters other than letters, digits and `_` becomes one `-`, and `-` is trimmed from both ends. So `..` gives an empty name, which is an error.
- `validate` also rejects a repo name that is not a single folder name (such as `../app`), so nothing is made outside `workRoot`.
- A ticket the engine moves to `done` is cleaned up in the same `dispatch`, not one run later.
- With `repos` set, `dispatch` lists the board once more before it starts, to find two tickets that give the same name. On a GitHub board that is one more listing per run.
- "Uncommitted changes" means anything `git status --porcelain` shows, new files included. "Pushed" means the commit is on some remote branch that the clone knows about. Cleanup does not fetch first.
- The new branch does not track `origin/HEAD`, so a plain `git push` cannot push to the main branch.
- Cleanup does nothing when the ticket folder is gone, because the folder is removed last. A branch left behind after someone deletes the folder by hand stays. If the ticket comes back, its next stage fails with an error naming that branch.
- The empty folder a command runs in (without `repos`) is now really empty: `stage-settings.json` moved to its own folder.
- Checked by hand with the real binary and two script stages: the folder and branches were there while the ticket waited at a `human` stage, and gone after `done`. A branch with unpushed commits was kept and reported, and removed on the next run after a push. `--dry-run` made nothing. 
- Checked by hand with a real `agent` stage (Claude Code, two repos): it edited and committed in each repo, a `script` stage saw both edits, and the folder and branches were gone after `done` once the branches were pushed. Two things came out of it:
  - The agent prompt now holds the result file's path itself. It first held only `$STATIONS_RESULT_FILE`, and an agent that may not run shell commands could not read it, so no result was written.
  - A headless Claude Code needs `--permission-mode acceptEdits` with `--allowedTools 'Bash(git:*)'` to commit. `--permission-mode dontAsk` refused the shell commands. Cleanup removes the worktree but keeps an unpushed branch, so a real flow needs a stage that pushes before `done`.

## Slice 9a - lanes  (Claude writes, you review)  [not started, draft]

Principles: 3 (a lane is a queue; the engine still decides everything and is the only code that moves tickets).

`Lane` is accepted in the config but nothing reads it. A lane is a queue that runs one stage at a time. Stages in different lanes can run together.

1. `Dispatch` runs stage commands in parallel across lanes and one at a time inside a lane. A stage with no lane is in a lane of its own.
2. Moves and counts stay in one place, so the board and the history never see two writers at once. The runners work in parallel, and their results are applied one by one.
   Setting up a ticket's working folder (slice 8b) runs git on a clone, so it takes the lock that slice describes. Two tickets in different lanes must not run git on the same clone together.
3. Tests, each written first:
   - Two stages in different lanes run at the same time. Two in one lane run one after the other.
   - The decisions come back in the same order as the tickets, whatever order the stages finish in.
   - Counts and board moves match a run with no lanes.
   - A panic or error in one lane does not stop the other lanes.

Finished when: `go test ./...` passes, also with the race detector (`go test -race ./...`).

## Slice 9b - budget and hours  (Claude writes, you review)  [not started, draft: decide the questions first]

Principles: 2 (limits are written once, in the config), 3 (the spend record is its own piece, like the history file).

1. The config gets an optional top-level `limits` block: a spend limit per day and the hours the engine may work. No block means no limits.
2. Outside the hours, `dispatch` does nothing, says so, and exits with 0. The dry run still works.
3. The engine adds up each result's `cost`. Once the day's spend reaches the limit, it runs no more stages that day. Tickets stay where they are.
4. Tests, each written first:
   - Outside the hours, nothing runs and nothing moves.
   - After a result takes the spend over the limit, the next stage does not run, and the ticket stays put.
   - Spend is kept between runs and starts again each day.
   - With no `limits` block, nothing changes.

Finished when: `go test ./...` passes and a run on a copy of the example with a tiny limit stops after the first stage.

Decide before building:
- Whose day is it: the local time zone or UTC? Which days of the week?
- Where is spend kept? A file next to the history file works on one computer. A CI run has no disk, so the same question as saved counts applies.
- A stage's `cost` is whatever the agent writes in its result file, and a missing cost adds nothing. Decide: treat a missing cost on an `agent` stage as an error, or measure the cost outside the agent.

## Slice 10 - install, release and CI  (Claude writes, you review)  [not started, draft: decide the questions first]

Principles: 1 (the files `install` writes are generated from arguments, never hand-written paths), 2 (one list of banned words).

Teammates need a way to try it. This slice also adds the checks the boundary section asks for.

1. `stations install <config> <board> --every <duration>` writes the files that run `dispatch` on a schedule. `--dry-run` prints them and writes nothing. It never starts or loads anything itself.
2. `stations --version` prints the version set when the binary is built.
3. CI for this repo runs `go vet`, `go test -race ./...` and the banned-words check. The banned names are in `scripts/banned-words.txt`, which the check skips. A tag builds release binaries.
4. A generated GitHub workflow (`stations install --github-workflow`) that runs `dispatch` on a schedule. It uses the workflow's concurrency setting, so two runs never overlap, which the lock file cannot do across computers.
5. Tests, each written first:
   - The generated scheduler file equals a saved example for given arguments, and holds no path of the machine that made it.
   - `install --dry-run` writes nothing.
   - The banned-words check fails on a file with a banned word, passes on clean files, and skips its own list.
   - The generated workflow sets a concurrency group.

Finished when: `go test ./...` passes, CI is green on a branch, and a teammate can install from a release and run `stations validate` on the example.

Decide before building:
- Which scheduler first: macOS `launchd` (laptops come first), or the GitHub workflow?
- How does a CI machine get `gh` and the chosen AI tool signed in? As far as I know, the default workflow token cannot reach GitHub Projects, so this needs a personal or app token. Check it before relying on it.

## Slice 11 - port the first use case  (you decide, Claude helps)  [not started, draft]

Principles: the boundary section. The port lives in the use-case repo, on its own branch, never in this repo.

1. Write the forms factory's `stations.json` from `~/Deque/ai-plans/software-factory/factory-build-plan.md`. Its scripts and skills stay in the use-case repo.
2. `stations validate` and `stations graph` pass on it, and the diagram matches the plan.
3. Run `stations dispatch --dry-run` on the real board, and run the old dispatcher's dry run on the same board. Compare the decisions ticket by ticket.
4. Each difference becomes one of two things: a fix in the use case's config, or a change to this engine's extension points, with a test and no use-case word in it.
5. The use case's stage scripts must be safe to run twice: before a script posts or creates anything on GitHub, it looks for its attempt id.
6. The old dispatcher keeps running real tickets the whole time.

Finished when: the two dry runs agree on the same board for the number of days you choose. The new engine replaces the old dispatcher only after you say so.

## Slice 12 - ticket status, a JSON snapshot, `stations decide` and two adapters  (Claude writes, you review)  [12a and 12c done; the rest not started]

Principles: 1 (a screen or a session can be replaced without touching the engine), 2 (ticket status is worked out in one place), 3 (the engine does not know about screens, sessions or AI tools), 4 (each part can be dropped without a rewrite).

The design is in [ticket-status-design.md](ticket-status-design.md). Read "Where the engine stops" there first. The engine gets two commands, `status` and `decide`. Everything that repeats, reports or opens a session is an adapter in `adapters/`.

Built in this order. Each part ends with something you can run and starts with a failing test. One exception: 12f item 1, the exit codes, is built first, before 12a. See "Path to the first orchestrator run".

### 12a - `stations status <config> <board>`  [done]

1. One exported function in `internal/engine` gives each owned ticket's status and reason. It uses the stage lookup and factory filter that `Dispatch` and `Plan` share, the attempt-limit check, and the `decide` function they share, on the saved counts. It never repeats a rule.
2. `lockfile` gets a read-only function that says whether a live process holds the lock. It is built from the code `Acquire` already uses.
3. The command reads the board, the history file and the lock. It takes no lock and writes nothing.
4. Tests, each written first:
   - `queued`: an agent stage under its limit; a human stage with an outcome a transition matches; a limit reached on a stage with `onError`.
   - `waiting`: a human stage with no outcome.
   - `stuck`: a human stage whose outcome matches nothing and has no `onError`; a limit reached with no `onError`; an unknown stage name; no stage in a column two stages share. Each reason names the cause.
   - `done`: a ticket whose Stage field names a `done` stage, even in a working column.
   - With `factory` set, another factory's tickets are not listed.
   - The lock function: true for a live owner, false for no file and for a dead owner. It never removes the file.
   - The command works while another dispatch holds the lock, and the board and state files are unchanged afterwards.

Finished when: `go test ./...` passes and `stations status` on a copy of `examples/three-stage.json` prints one line per ticket.

### 12c - `stations status --json`  [done]

1. A new package, `internal/snapshot`, turns the engine's answer into JSON with `version: 1`. It knows the format and no rules. It imports `engine`; `engine` does not import it.
2. Each ticket has `id`, `stage`, `column`, `status`, `reason`, and `folder`. The factory part has `state` (`busy` or `idle`) and `configChanged`.
3. `workdir` gets `PathOf(ticketID)`, and `Prepare` and `CleanUp` use it, so the path rule has one home. `cmd` builds the folders with the existing `ticketFolders` and passes each path to `snapshot`. `folder` is set only when the config has `repos`, the folder exists, and no other ticket gives the same name.
4. Tests, each written first:
   - A golden file pins the field names, so a rename fails.
   - `folder` is missing without `repos`, before the first stage made the folder, and for two tickets that give the same name. Otherwise it equals the path `Prepare` made.
   - `Prepare` and `CleanUp` still pass their tests after they use `PathOf`.
   - `configChanged` is true after a config edit, as in the dry run.

Finished when: `go test ./...` passes and `stations status --json` on the example parses with `jq`.

### 12f - the orchestrator skill, first version

Lives in `adapters/claude-code/run-factory/`: `SKILL.md`, `watch.sh` and shell tests. A symlink from `~/.claude/skills/run-factory` makes it a skill. It holds no use-case words.

1. Engine part: `dispatch` gets its own exit codes: 3 when another dispatch holds the lock, and 4 when the config changed. Today both are 1, like every other error, so a script cannot tell them apart. The codes are named once in `cmd`. This changes what slices 6a and 6b chose, and their tests change with it.
2. `/run-factory <config> <board> [--every <duration>]` starts `watch.sh`. The default is `--every 5m`, because each round reads the whole board twice and a GitHub board is read over the network.
3. `watch.sh` repeats one round:
   - It starts `stations dispatch`. While it runs, it checks `status --json` every minute, so a long stage does not hide the factory.
   - Exit 3: it says the round was skipped and goes on. Exit 4: it says the config changed and stops. The session asks the person before it adds `--accept-config`. Exit 1, for example a board that cannot be read: it prints the error and goes on.
   - After the dispatch it reads `status --json` again. It prints the dispatch lines and the snapshot as one line, only when the snapshot changed. `generatedAt` is left out of the comparison.
4. The session wakes on each line `watch.sh` prints. Check before building that Claude Code's Monitor tool does this. If it does not, `watch.sh` exits after a change and the session starts it again.
5. The report is short: tickets by stage, what moved since the last report, what is `waiting` or `stuck`, and the dispatch lines as printed. The session never works out a ticket status itself.
6. Tests, each written first. The Go tests cover the exit codes. The shell tests put a fake `stations` first on the PATH:
   - `dispatch` exits 3 with the lock held and 4 with a changed config, and 1 for other errors.
   - A changed snapshot prints one line. The same snapshot twice prints nothing, also when only `generatedAt` differs.
   - Exit 3 skips the round and the loop goes on. Exit 4 stops the loop with a message. Exit 1 prints the error and the loop goes on.

Finished when: the tests pass. Then by hand, on a copy of the example: `/run-factory` reports each change, a person sets an outcome in the board file, and the ticket reaches `done`.

Decided while building (each can change later):
- Item 4: the Monitor tool does wake the session on each line. But a Monitor watch ends after 30 minutes at most and kills what it started, which would stop a dispatch in the middle of a stage. So the session runs `watch.sh` as a background command that appends to a file, and the Monitor tool only runs `tail -F` on that file. The session starts the tail again when it ends. `watch.sh` itself never exits after a change.
- Each line `watch.sh` prints is one JSON object with an `event` field: `changed`, `skipped`, `error` or `config-changed`.
- `--accept-config` is passed to `watch.sh`, which uses it for the first round only.
- Engine gap: `dispatch` handles no signals. When `watch.sh` stops it, TERM ends the dispatch, but the stage command it started goes on running in its own process group and its result is lost. The next dispatch runs that stage again. A later slice could make `dispatch` stop its stage command on TERM.

### 12e - `stations decide [--wait <duration>] [--by <name>] <config> <board> <ticket> <outcome>`

1. `Board` gets `SetOutcome(ticketID, outcome) error`. The memory board's existing `SetOutcome` gets the error return. The file board saves at once. The GitHub board sets the Outcome field as text or as a single-select option, whichever the project has. It keeps the field's type when it reads the project.
2. `decide` refuses, exits 1 and changes nothing when the ticket is not in a human stage, belongs to another factory, or no transition matches the outcome. It checks the match with the engine's shared `decide` function on a copy of the counts.
3. `decide` takes the lock. When the lock is held it exits 3 at once. With `--wait` it tries again every few seconds until the time is up. `lockfile` gets the waiting function.
4. The event log gets a line with the ticket, the stage, the outcome and `by`.
5. `expr` gets a function that lists the words compared as `outcome == '<word>'` in a condition. Each `waiting` ticket in the snapshot lists them as `actions`.
6. Tests, each written first:
   - Each refusal above exits 1 and changes nothing.
   - A held lock exits 3. With `--wait`, a lock released in time lets `decide` go on, and one that is not gives 3 after the wait.
   - On the memory board, the file board and a fake GitHub client with a text Outcome field and with a single-select one, the outcome is set, and the next dispatch follows the matching transition.
   - A single-select Outcome field with no option for the outcome is an error that names it.
   - The event log line holds `by`.
   - `expr` lists `approved` and `retry` from `outcome == 'approved' || outcome == 'retry'`, and nothing from `outcome != 'x'` or `failuresInARow >= 3`.
   - `actions` lists a waiting ticket's outcomes, and is empty for other ticket statuses.

Finished when: `go test ./...` passes. Then by hand: with `/run-factory` running on a copy of the example, `stations decide` moves a waiting ticket on the next round.

### 12b - stage trail and attempt history

1. A runner wrapper in `cmd`, like `inTicketFolder`, appends a `started` line to the event log before a stage runs and a `finished` line after. The engine does not change. With these, `status` shows `running`.
2. A decision keeps the `reason` the stage wrote in its result. The event log stores it. A ticket's status reason adds the last one, so a ticket sent to a human stage says why.
3. `eventlog` gets a function that reads the log back.
4. The snapshot gets `trail` and `history` for each ticket, as in the design doc. The trail's `round` and `maxAttempts` come from the counts and the attempt limit.
5. Tests, each written first:
   - A stage run writes `started` and then `finished`. A run that times out or fails still writes `finished`.
   - During a run, `status` shows the ticket as `running`. A `started` line with no lock held, left by a crash, does not.
   - The stage result's reason reaches the event log and the status reason.
   - The trail shows `passed`, `failed`, `escalated`, `timed-out`, `skipped`, `waiting` and `pending` for a made-up history.
   - The history is newest first and holds `by` for a person's decision.
   - The golden file grows by the new fields, and `version` stays 1.

Finished when: `go test ./...` passes and the snapshot shows a ticket as `running` while its stage runs.

### 12g - helper sessions

1. `adapters/claude-code/run-factory/open-helper.sh <config> <board> <ticket>` reads the ticket's entry from `status --json` and builds the helper prompt: the ticket's whole JSON entry, with its trail and history, the config path, its `actions` and the exact `decide --wait` command. The helper runs `decide` in the background, because a dispatch may hold the lock for a long time.
2. It opens the session in the ticket's `folder`, or in the config's folder when there is none, through the launcher in `RUN_FACTORY_LAUNCHER`. With no launcher it prints a `claude` command to paste.
3. It keeps a small file of the ticket and stage pairs it opened a helper for, and opens none twice. A ticket that later needs a person in another stage gets a new helper.
4. The orchestrator calls it for each ticket that is `waiting` or `stuck`.
5. The helper explains what the ticket needs and runs `decide` only after the person agrees. For a `stuck` ticket it explains and suggests a fix, and decides nothing.
6. Tests, each written first, with a fake launcher and a fake `stations`:
   - The prompt holds the ticket id, its reason, its history, its actions and the `decide` command.
   - The launcher gets the folder, a session name with the ticket id, and the prompt. Without a folder it gets the config's folder.
   - With no launcher, the command is printed.
   - A second call for the same ticket and stage opens nothing, also after a restart. The same ticket in another stage opens a new one.

Finished when: the tests pass. Then by hand: a ticket that reaches a human stage opens one helper session, and the outcome it sets moves the ticket on the next round.

### 12d - the Herdr pane

Lives in `adapters/herdr/`. It is the screen: it shows tickets, trails and history, and has buttons. It uses only `stations status --json`, `stations decide` and `open-helper.sh`. It never runs `dispatch`; the orchestrator does that.

1. A button per action runs `stations decide --wait`.
2. A button on a `waiting` or `stuck` ticket calls `open-helper.sh`.
3. Tests, each written first, with a fake `stations`:
   - The pane draws each ticket's status, reason, trail and history from a saved snapshot.
   - An action button runs `decide` with the ticket and the outcome.
   - The helper button calls `open-helper.sh` with the ticket.

Finished when: the tests pass, and the pane shows a ticket's status, trail and history, and its buttons work on a copy of the example.

## Later (not planned as slices)

- Accept a project name as well as a number in `github:<owner>/<project>`, with an error when it matches zero or several projects.
- Keep saved counts, spend, the config hash, the event log and the lock on the board, so a CI run needs no local disk.
- Parallel branches as child tickets, because a ticket has one column today.
- The stage `trigger` field (`every-dispatch`) and `boardFields`.
