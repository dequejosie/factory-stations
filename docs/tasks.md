# Tasks for slices 1-3

Repo: `factory-stations`. Command: `stations`. Data folder: `~/.stations/`.
Language: Go, standard library only. Every slice starts with a failing test.

## The boundary: engine repo vs use-case repo

Two repos. The use case depends on the engine, never the other way round.

**`factory-stations` (the engine) knows only:** stages, columns, transitions, outcomes,
the human stage, lanes, budget, hours, the event log, a `Board` interface, a way to run a
stage command, and a way to list tickets from a source command.
It never knows what a stage does, what a ticket is about, or which repos, skills or people are involved.

**A use-case repo (the first one is an existing factory) owns:** its `stations.json` stage list, its skills,
its stage scripts, its ticket ids, thresholds, domain rules, and its dashboard extras.

Where the engine would otherwise need use-case knowledge, it gets a generic seam instead:

| Use-case need today | Generic seam in the engine |
|---|---|
| "Tickets under one parent, assigned to me" | `sources`: a command that prints ticket ids as JSON |
| Thresholds, dependencies between stages, repos | `settings` on a stage: opaque to the engine, passed to the stage |
| Merge check that runs on every pass | stage `trigger`: `column` (default) or `every-run` |
| Extra board fields | `fields` in the config; a stage result may set them |
| "Only a person moves a ticket into this column" | `entry: "human-only"` on a stage |
| Cards and buttons only one factory needs | use-case dashboard panels, added later |

Checks that keep the boundary honest:
- CI fails if the engine repo contains any word on a banned list of use-case names. The list lives in `scripts/banned-words.txt`, which the check skips.
- `examples/` holds only made-up factories. One of them is not about software at all (for example, a 3-stage content factory).
- The first use-case repo is the engine's test case (slice 10, after the engine works with the made-up examples). The port lives in that repo on its own branch, never in the engine repo.
- The old dispatcher keeps running real tickets during the port. The new engine first runs in dry-run against the real board and must make the same decisions. It replaces the old dispatcher only after the owner says so.
- Anything the port cannot express in config becomes a change to the engine's generic seams, not a special case.

## Layout

```
factory-stations/
  go.mod
  cmd/stations/main.go        the command; only wires things together
  internal/config/            reads and checks the stage list (slice 1)
  internal/graph/             prints the diagram (slice 2)
  internal/engine/            picks the next stage for a ticket (slice 3)
  internal/board/             the Board interface + an in-memory board for tests (slice 3)
  testdata/                   example configs, good and bad
  examples/three-stage.json   the config used to prove the engine is generic
```

## The config (v1)

```json
{
  "stages": [
    { "id": "draft",  "name": "Draft",  "kind": "agent", "column": "Draft",
      "skills": ["write-draft"], "transitions": [ { "when": "outcome == 'done'", "to": "review" } ],
      "onError": "needs-you" },
    { "id": "review", "name": "Review", "kind": "human", "column": "Review",
      "transitions": [ { "when": "outcome == 'approved'", "to": "done" } ] },
    { "id": "needs-you", "name": "Needs you", "kind": "human", "column": "Needs you" },
    { "id": "done", "name": "Done", "kind": "terminal", "column": "Done" }
  ]
}
```

Fields: `id`, `name`, `kind` (agent | script | human | terminal), `column`, `skills`,
`run` (script command), `lane`, `entry` ("human-only" or empty), `transitions`
(ordered list of `when` + `to`), `onError`, `onTimeout`.

## Slice 1 - schema and `stations validate`  (YOU write, Claude reviews)

Principle: 3 (one job, testable alone). Package `internal/config` knows nothing about GitHub or the engine.

Write these tests first, watch them fail, then make them pass:

1. Loads `testdata/good.json` and returns the stages in order.
2. Unknown `kind` -> error naming the stage: `stage "gate": unknown kind "scirpt"`.
3. Transition to a stage that does not exist -> `stage "gate", transition 2: unknown target "reveiw"`.
4. Two stages with the same `id` -> error.
5. A stage no other stage can reach, and that is not the start stage -> error.
6. A stage with no path to a human stage -> error.
7. A stage with `entry: "human-only"` that an agent or script stage transitions to -> error.
8. `kind: agent` without `skills`, or `kind: script` without `run` -> error.
9. A `when` that does not parse -> error naming the stage and transition.

Done when: `go test ./internal/config` passes and `stations validate <file>` prints
`ok` (exit 0) or each error on its own line (exit 1).

Claude's part: review each test and function, explain what idiomatic Go would change, and answer questions.

## Slice 2 - `stations graph`  (Claude writes, you review)

Principle: 2 (one home for the stage list; the diagram is generated, never hand-drawn).

1. Test: for `testdata/good.json`, `graph.Mermaid(stages)` equals `testdata/good.mmd`.
2. Test: a human stage is drawn with a different shape; a transition label shows its `when`.
3. `stations graph <file>` prints Mermaid text.

## Slice 3 - engine core with fake stages  (Claude writes, you review)

Principles: 1 (the engine talks to a `Board` interface, not to GitHub), 3 (engine knows nothing about skills or Claude).

1. `Board` interface: `Items() []Item`, `Move(itemID, column)`. In-memory version for tests.
2. Stage result file: `stage-result.json` with `outcome`, `reason`, `links`, `cost`.
3. Tests, each written first:
   - A ticket in column Draft runs the Draft stage's command; the result `done` moves it to Review.
   - The first matching transition wins when several match.
   - No transition matches -> goes to the stage's `onError`.
   - The stage command exits non-zero or writes no result -> goes to `onError`.
   - `failuresInARow` and `attempts` are counted per ticket per stage and can be used in `when`.
   - A stage never moves a ticket itself; only the engine calls `Move`.
4. `stations dispatch --dry-run <config> <board-file>` prints what it would run and where it would move each ticket, and changes nothing.

Done when: `go test ./...` passes and the dry-run prints correct decisions for `examples/three-stage.json`.

## Not in these slices

Human stage resume, GitHub board adapter, lanes, budget, hours, the agent runner,
install and release. They are slices 4-9 in the plan.
