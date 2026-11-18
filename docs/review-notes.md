# Review notes

Issues found while walking through the code for slices 1-3. Nothing here is fixed yet.

## Open questions

- **`done` stages and the human-stage check.** Slice 1 says a stage with no path to a human stage is an error. We skip `done` stages, because `good.json` would fail otherwise. Confirm this is right.
- **Manual entry.** Slice 1 names transitions only. We also reject an agent or script stage that reaches a manual-entry stage through `onError` or `onTimeout`. Confirm this is right.

- **A person's decision resets `failuresInARow` for every stage of that ticket.** I chose this so a fixed ticket gets its tries back. `attempts` keeps counting, and a person's decision counts as an attempt of the human stage. Confirm this is right.

## Gaps in what we built

- **Config typos are silent.** `Load` ignores unknown JSON keys, so `"transitons"` passes validation. Fix: reject unknown keys.
- **`onTimeout` does nothing at run time.** `validate` checks it, but the engine never times a command out, and `CommandRunner` has no time limit.
- **Counts are lost between runs.** `attempts` and `failuresInARow` live in memory, so a new `dispatch` starts from zero. Real dispatch needs to store them.
- **`Board.Move` cannot fail.** The slice 3 task gives it no error result. A real board (GitHub) can fail, so it will need one.
- **`dispatch` without `--dry-run` is not built.** It prints usage. Human resume is therefore only visible in tests and in the dry run, because nothing saves a person's outcome or the counts between runs.
- **A bad transition target gives an empty plan line.** `plannedWait` assumes a validated config.
- **Banned-words check is not built.** The boundary section asks for a CI check on use-case names. No slice includes it.

- **A first stage with no id causes noisy errors.** The reachability check starts from that id, finds nothing, and reports every other stage as unreachable.
- **A stage with a duplicate id skips the column check.** Its column clash shows up only after the id is fixed.


## Ideas

- **Walk backwards for the human-path check.** Build a map from each stage to the stages that point at it, then walk once from the human stages. It would read like `reachableFrom`. Not needed while stage lists are small.

## Design review (subagent, spot-checked)

Verdict: partly modular and flexible. The engine only sees a `Runner`, a `Board` and the `when` variables, which is good. But most "flexible" config fields are not read by any code yet.

Done: one home for each kind (slice 3b), and human decisions reaching the engine (slice 4).

Checked by search: `Trigger`, `Lane` and `Settings` are never read. `boardFields` does not exist in the code. What a kind means is written in four packages (validate, engine, plan, graph).

- **Your own `when` variables.** `expr.Env` has three fixed fields. Make it a lookup, then let tickets and results add fields. Needed for "stage chosen by a ticket property".
- **Richer `Runner` input and `Result`.** `Run(stage, ticketID)` gets no ticket, attempt count or `settings`. `Result` drops any extra keys a script writes. Pass a context struct and keep extra result fields.
- **Pick a runner per kind.** Today one runner serves every kind, and `agent` stages always fail.
- **One lookup for stages.** `stageByID`, `stageInColumn` and the "targets of a stage" list exist in several packages. Plan also ignores `onTimeout`, which graph shows.
- **Parallel branches** are blocked because a ticket has one column. Model them later as child tickets, not a new feature.
- **`Plan` repeats `Dispatch`'s decision logic.** Share one function. `Board.Move` should return an error.

## Small cleanups

- `main.go`: `validate`, `drawGraph` and `dryRunDispatch` repeat the same "load config, print error, return 1" block.
- Dry-run lists every possible move per ticket, because the real outcome is only known after a stage runs.
- The engine, command runner and dry-run tests were not run red on their own. They failed to compile before the code existed.
