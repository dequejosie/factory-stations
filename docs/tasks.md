# Tasks for slices 1-3

Repo: `factory-stations`. Command: `stations`. Data folder: `~/.stations/`.
Language: Go, standard library only. Every slice starts with a failing test.

## Words used in this project

Each word has one meaning. If a doc or test needs a second meaning, pick a new word.

- **Engine:** the program in this repo. It moves tickets between stages.
- **Use case:** a separate repo that holds one factory's stage list, skills and scripts.
- **Factory:** the engine plus one use case's stage list.
- **Stage:** one step of a factory, with a name, a kind and rules. Say "stage", never "station". "Stations" is only the project's name.
- **Kind:** what a stage does. `agent` runs an AI with skills. `script` runs a command. `human` waits for a person. `done` means the ticket is finished.
- **Ticket:** one piece of work that moves through the stages.
- **Board and column:** the board is where tickets are tracked. Each stage has exactly one column, and no two stages share one. That is how the engine finds a ticket's stage.
- **Source:** a command that lists new tickets. New tickets enter at the first stage in the list.
- **Outcome:** the word a stage reports when it ends, such as `succeeded`, `failed` or `approved`. Only the stage's own transitions read it.
- **Transition:** a rule with a condition (`when`) and a target stage (`to`). The first condition that is true wins.
- **Error:** a stage command that fails, writes no result, runs too long, or has no matching transition. It sends the ticket to the stage named in `onError`.
- **Dispatch:** one pass of the engine. It looks at every ticket and runs the stage each one is in.
- **Lane:** a queue that runs one stage at a time. Stages in different lanes can run together.
- **Extension point:** a generic hook (such as `settings`) where a use case adds its own knowledge without the engine learning it.
- **Slice:** one small piece of building this project. It has nothing to do with stages.

## The boundary: engine repo vs use-case repo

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
| "Tickets under one parent, assigned to me" | `sources`: a command that prints ticket ids as JSON |
| Thresholds, dependencies between stages, repos | `settings` on a stage: the engine ignores them and passes them to the stage |
| A check that must run on every dispatch | stage `trigger`: `column` (runs when a ticket is in the stage's column, the default) or `every-dispatch` |
| Extra board fields | `boardFields` in the config; a stage result may set them |
| "Only a person moves a ticket into this column" | `entry: "manual"` on a stage |
| Cards and buttons only one factory needs | use-case dashboard panels, added later |

Checks that keep the boundary honest:
- CI fails if the engine repo contains any word on a banned list of use-case names. The list lives in `scripts/banned-words.txt`, which the check skips.
- `examples/` holds only made-up factories. One of them is not about software at all (for example, a 3-stage content factory).
- The first use-case repo is the engine's test case (slice 10, after the engine works with the made-up examples). The port lives in that repo on its own branch, never in the engine repo.
- The old dispatcher keeps running real tickets during the port. The new engine first runs in dry-run against the real board and must make the same decisions. It replaces the old dispatcher only after the owner says so.
- Anything the port cannot express in config becomes a change to the engine's extension points, not a special case.

## Layout

```
factory-stations/
  go.mod
  cmd/stations/main.go        the command; only wires things together
  internal/config/            reads and checks the stage list (slice 1)
  internal/graph/             prints the diagram (slice 2)
  internal/engine/            picks the next stage for a ticket (slice 3)
  internal/shellrunner/       runs a stage's `run` command and reads its result file
  internal/board/             the Board interface + an in-memory board for tests (slice 3)
  testdata/                   example configs, good and bad
  examples/three-stage.json   the config used to prove the engine is generic
```

## The config (v1)

```json
{
  "stages": [
    { "id": "draft",  "name": "Draft",  "kind": "agent", "column": "Draft",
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
`run` (script command), `lane`, `entry` ("manual" or empty), `transitions`
(ordered list of `when` + `to`), `onError`, `onTimeout`, `trigger`, `settings`. The first stage in the list is where new tickets enter.

## Slice 1 - schema and `stations validate`  (YOU write, Claude reviews)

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
10. Two stages with the same `column` -> error.

Finished when: `go test ./internal/config` passes and `stations validate <file>` prints
`ok` (exit 0) or each error on its own line (exit 1).

Claude's part: review each test and function, explain what idiomatic Go would change, and answer questions.

## Slice 2 - `stations graph`  (Claude writes, you review)

Principle: 2 (one home for the stage list; the diagram is generated, never hand-drawn).

1. Test: for `testdata/good.json`, `graph.Mermaid(stages)` equals `testdata/good.mmd`.
2. Test: a human stage is drawn with a different shape; a transition label shows its `when`.
3. `stations graph <file>` prints Mermaid text.

## Slice 3 - engine core with fake stages  (Claude writes, you review)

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

## Slice 3b - one home for what a kind means  (Claude writes, you review)

Principle: 2. Four packages (validate, engine, plan, graph) each compare against the kinds `human`, `done`, `agent` and `script`. Adding a kind would mean editing all four.

1. Test: `Kind.Info()` gives each kind's role (runs by itself, waits for a person, or finishes) and the fields it needs. An unknown kind is reported as unknown.
2. Test: for every kind in `config.Kinds()`, `Dispatch` calls the runner only if the kind runs by itself.
3. `validate`, `engine`, `plan` and `graph` ask the table. Existing tests stay green.

Finished when: `go test ./...` passes and no non-test file outside `internal/config` names a kind constant.

## Slice 4 - human stage resume  (Claude writes, you review)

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

## Slice 5 - real `dispatch`  (Claude writes, you review)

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

## Not in these slices

GitHub board adapter, lanes, budget, hours, the agent runner, a time limit for stage commands,
install and release. They are slices 6-9 in the plan. Slice 10 ports the first use case.
