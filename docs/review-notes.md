# Review notes

Issues found while walking through the code for slices 1-3. Nothing here is fixed yet.

## Open questions

- **Module owner.** `go.mod` says `github.com/dequejosie/factory-stations`. If the repo will live under `dequelabs`, rename the module before another repo imports it (slice 10).
- **`done` stages and the human-stage check.** Slice 1 says a stage with no path to a human stage is an error. We skip `done` stages, because `good.json` would fail otherwise. Confirm this is right.
- **Manual entry.** Slice 1 names transitions only. We also reject an agent or script stage that reaches a manual-entry stage through `onError` or `onTimeout`. Confirm this is right.

## Gaps in what we built

- **Config typos are silent.** `Load` ignores unknown JSON keys, so `"transitons"` passes validation. Fix: reject unknown keys.
- **`onTimeout` does nothing at run time.** `validate` checks it, but the engine never times a command out, and `CommandRunner` has no time limit.
- **Counts are lost between runs.** `attempts` and `failuresInARow` live in memory, so a new `dispatch` starts from zero. Real dispatch needs to store them.
- **`Board.Move` cannot fail.** The slice 3 task gives it no error result. A real board (GitHub) can fail, so it will need one.
- **`dispatch` without `--dry-run` is not built.** It prints usage.
- **Banned-words check is not built.** The boundary section asks for a CI check on use-case names. No slice includes it.

- **A first stage with no id causes noisy errors.** The reachability check starts from that id, finds nothing, and reports every other stage as unreachable.
- **A stage with a duplicate id skips the column check.** Its column clash shows up only after the id is fixed.

- **Human stage resume is missing.** The engine never reads a human stage's transitions, so a ticket sent to a human cannot come back to a stage on its own. Today a person must move it by hand on the board.

## Ideas

- **Reset `failuresInARow` when a person steps in.** Now the count keeps growing after a human fixes a ticket. A stage that failed 3 times, then was fixed, would be sent back to the human on its first new failure.
- **Walk backwards for the human-path check.** Build a map from each stage to the stages that point at it, then walk once from the human stages. It would read like `reachableFrom`. Not needed while stage lists are small.

## Small cleanups

- `main.go`: `validate`, `drawGraph` and `dryRunDispatch` repeat the same "load config, print error, return 1" block.
- Dry-run lists every possible move per ticket, because the real outcome is only known after a stage runs.
- The engine, command runner and dry-run tests were not run red on their own. They failed to compile before the code existed.
