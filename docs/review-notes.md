# Review notes

Issues found while walking through the code for slices 1-5. Crossed-out items are fixed.

## Open questions

- **`done` stages and the human-stage check.** Slice 1 says a stage with no path to a human stage is an error. We skip `done` stages, because `good.json` would fail otherwise. Confirm this is right.
- **Manual entry.** Slice 1 names transitions only. We also reject an agent or script stage that reaches a manual-entry stage through `onError` or `onTimeout`. Confirm this is right.

- **A person's decision resets `failuresInARow` for every stage of that ticket.** I chose this so a fixed ticket gets its tries back. `attempts` keeps counting, and a person's decision counts as an attempt of the human stage. Confirm this is right.

## Gaps in what we built

- ~~**Config typos are silent.** `Load` ignores unknown JSON keys, so `"transitons"` passes validation. Fix: reject unknown keys.~~ Fixed: `Load` rejects unknown keys. `Lane`, `Trigger` and `Settings` are still accepted and unused.
- ~~**`onTimeout` does nothing at run time.** `validate` checks it, but the engine never times a command out, and `CommandRunner` has no time limit. This matters more now: a script that hangs blocks the whole `dispatch` pass.~~ Fixed in slice 7.
- ~~**Counts are lost between runs.** `attempts` and `failuresInARow` live in memory, so a new `dispatch` starts from zero. Real dispatch needs to store them.~~ Fixed in slice 5 (history file).
- ~~**`Board.Move` cannot fail.** A real board (GitHub) can fail, so it needs an error result.~~ Fixed in slice 5.
- ~~**`dispatch` without `--dry-run` is not built.** It prints usage.~~ Fixed in slice 5.
- **Counts are saved only at the end of a run.** The board is saved after every move, but a crash in the middle loses that run's counts. The next run then undercounts `attempts` and `failuresInARow`.
- ~~**Nothing stops two `dispatch` runs at once.** Both would read and write the same board and history files. Lanes or a lock file would fix this. A real board such as GitHub makes overlapping runs much more likely, and a second run could move the same ticket twice. Do this before slice 6 (the GitHub board adapter). Not tested: I did not run two at once.~~ Fixed for one computer in slice 6a: `dispatch` takes `<board>.lock`, and a second run exits with 1. Tested with the real binary and a slow stage.
- **The lock covers one computer only.** Two CI runs, or a CI run and a laptop, cannot see each other's lock file. For CI, use the workflow's concurrency setting or a lock kept on the board.
- **Two runs can both take over a dead run's lock.** If both see the stale lock at the same moment, one can remove the other's new lock, and both then run. The window is tiny and needs a crash first. A fix would use a rename-based takeover.
- ~~**Slice 6 is not checked against real GitHub yet.**~~ Tests use a fake client and a fake `gh`. The hand check on a throwaway project passed: `init`, `dispatch --dry-run`, `dispatch` moved a ticket, and an outcome typed in the GitHub page was read on the next run.
- ~~**`init` refuses to add Status options when any item already has a Status.**~~ Checked by hand on a real project: adding an option back through the API kept the ticket's Status. The refusal is removed. `init` sends the existing options with their ids, which is what keeps the values.
- **`Outcome` is a text field.** A person can mistype it. A single-select field would give a dropdown, but its options would have to come from the stage rules. The reader accepts both kinds.
- **A GitHub move is two changes in one request (set Status, clear Outcome) and GitHub does not make them atomic.** If one fails, the next run reads the real state again.
- **Draft items are skipped, and a ticket with no Status gets the empty column**, so `dispatch` reports "no stage uses column".
- **`STATIONS_HOME` sets the data folder** (default `~/.stations`). I added it so tests do not write to the real home folder. Only `cmd/stations` reads it.
- ~~**`agent` stages always go to `onError`.** `CommandRunner` needs a `run` command, and there is no agent runner yet.~~ Fixed in slice 8.
- **A person sets an outcome by editing the board file.** There is no command for it. ~~The GitHub board adapter will make this natural.~~ On a GitHub board, a person types the outcome into the project's `Outcome` field.
- ~~**A bad transition target gives an empty plan line.** `plannedWait` assumes a validated config.~~ Fixed: the line now says `unknown stage`.
- **Banned-words check is not built.** The boundary section asks for a CI check on use-case names. No slice includes it.

- **A first stage with no id causes noisy errors.** The reachability check starts from that id, finds nothing, and reports every other stage as unreachable.
- **A stage with a duplicate id skips the name check.** Its name clash shows up only after the id is fixed. (Slice 6d replaced the column check with a name check.)


## Ideas

- **Walk backwards for the human-path check.** Build a map from each stage to the stages that point at it, then walk once from the human stages. It would read like `reachableFrom`. Not needed while stage lists are small.

## Design review (subagent, spot-checked)

Verdict: partly modular and flexible. The engine only sees a `Runner`, a `Board` and the `when` variables, which is good. But most "flexible" config fields are not read by any code yet.

Done: one home for each kind (slice 3b), and human decisions reaching the engine (slice 4).

Checked by search: `Trigger`, `Lane` and `Settings` are never read. (Since slice 8, `Settings` is passed to the stage command.) `boardFields` does not exist in the code. ~~What a kind means is written in four packages (validate, engine, plan, graph).~~ Fixed in slice 3b.

- ~~**Your own `when` variables.** `expr.Env` has three fixed fields. Make it a lookup, then let tickets and results add fields. Needed for "stage chosen by a ticket property".~~ Fixed: `expr` takes a `Schema` and an `Env` map, and `config` owns the variable names. Still open: nothing yet feeds ticket properties into the `Env`.
- **Richer `Runner` input and `Result`.** ~~`Run(stage, ticketID)` takes loose arguments.~~ Fixed: `Run` takes a `RunRequest`. ~~Still open: it carries no attempt count or `settings`.~~ Fixed: `RunRequest` has `Attempt`, and the command gets `settings` in `stage-settings.json`. Still open: `Result` drops any extra keys a script writes.
- ~~**Pick a runner per kind.** Today one runner serves every kind, and `agent` stages always fail.~~ Fixed in slice 8: `routeByKind` in `cmd/stations`.
- **One lookup for stages.** ~~`stageByID` and `stageInColumn` exist in several packages.~~ They now live only in `engine`. ~~The "targets of a stage" list exists in `validate`, `graph` and `plan`, and `plan` ignores `onTimeout`.~~ Fixed: `Stage.Exits()` in `config` is the one list.
- **Parallel branches** are blocked because a ticket has one column. Model them later as child tickets, not a new feature.
- **`Plan` repeats `Dispatch`'s decision logic.** Share one function. ~~`Board.Move` should return an error.~~ Fixed in slice 5.

## Slice 5 design-principles review

- ~~**DRY: the dry run ignores saved counts.** `plannedWait` in `plan.go` always uses `Counts{Attempts: 1}`, but `dispatch` loads the history file. The two can show different moves. The comment above `plannedWait` is now wrong too. Fix: load the history the same way `dispatch` does.~~ Fixed: the dry run loads the history file and shares `recordPersonDecision` with `Dispatch`.
- **DRY: the board file's shape is written twice.** `LoadTickets` and `File.save` in `board.go` each declare `{"tickets": [...]}`. Fix: one named type that both use.
- ~~**Easier to change: `File` embeds `*Memory`.** `File` gets `SetOutcome`, which changes a ticket without saving. Fix: keep `Memory` as a private field and pass on only `Tickets` and `Move`.~~ Fixed.
- ~~**DRY: two formats for a move.** The real run prints stage ids (`draft -> review`). The dry run prints columns (`move to "Review"`). Fix: have the dry run build `Decision` values and print them with `Decision.String`.~~ Fixed: the dry run uses `decide` and `Decision.String` for a person's outcome, and prints stage ids for possible moves.
- ~~**One purpose: the shell runner lives in the engine package.** It also holds the `stage-result.json` format.~~ Fixed: moved to `internal/shellrunner`, which owns the file format. `engine.Result` has no JSON tags.
- **DRY: the error-print block.** It appears six times in `main.go`. A failed save also returns `exitInvalid`, the code for bad input.

## Small cleanups

- `main.go`: `validate`, `drawGraph`, `dryRunDispatch` and `dispatch` repeat the same "load config, print error, return 1" block (see the slice 5 review above).
- Dry-run lists every possible move per ticket, because the real outcome is only known after a stage runs.
- The engine, command runner and dry-run tests were not run red on their own. They failed to compile before the code existed.
- Saving the board rewrites the file with a different indent than a hand-written one. It changes no meaning, but it makes a hand-edited board file show as changed in a diff. Seen in a real run of `dispatch` on a copy of `examples/three-stage.board.json`.

## Module focus (found while writing docs/modules.md)

Work that sits outside its module's focus today. Nothing here is fixed yet.

- **`cmd/stations` does more than wire things together.** Layout says it only wires. It also holds the saved-state file names (`historyPathFor`, `eventsPathFor`, `lockPathFor`, `withFactory`), the kind-to-runner router (`routeByKind`), the folder wrapper for stage runs (`inTicketFolder`, `ticketFolders`), and `boardNeeds`, which turns config into what a GitHub project needs.
- **The engine formats text.** `Decision.String` and `DryRun.String` make the printed lines. Showing a result is a different job from deciding.
- **`workdir` reads the home folder.** It expands a leading `~/`. The config docs say `reposDir` and `workRoot` may start with `~/`, so one rule about config values lives in `workdir`, not `config`.
- **Layout in tasks.md is out of date.** `cmd/stations` also has `boardarg.go`. `adapters/claude-code/run-factory/` exists, with `SKILL.md` and `watch.sh`, but Layout lists it as planned and the slice 12f row says not started. I left tasks.md alone here because only the coordinating session edits it.

