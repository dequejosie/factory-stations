# Comparisons with other projects

One section per project we compared Stations with. Each lesson names the slice in `docs/tasks.md` it affects.

To add a project, copy the "Template" at the bottom. Name the commit you read, never "main". Say what you did not read.

## Lessons at a glance

| Lesson | From | Affects | Status |
|---|---|---|---|
| The engine enforces loop caps | Percolator | 3, 8 | to decide |
| Refuse to resume when the config changed | Percolator | 4, 5 | to decide |
| Mark what a stage creates, so a resume finds it instead of creating it twice | Percolator | 6, 6a | to decide |
| One git worktree per run | Percolator | 8 | to decide |
| Never start commands through a shell | Percolator | 7, 8 | to decide |
| Docs change in the same commit as behavior, and a test checks doc links | Percolator | 10 | to decide |
| Record a router's choice, and the child run's id, before starting the child | Percolator | later | parked |
| Typed exits: built-in last stages that an agent never runs | Percolator | later | parked |
| Fan-out into linked child runs | Percolator | later | parked |

Status values: `to decide`, `adopted`, `rejected`, `parked`. Say why next to `rejected` and `parked`.

## Percolator

- Repo: https://github.com/Zidious/percolator
- Commit read: `ba70b619577b167a3b9a8feebc27daa12c42d0b0` (2026-11-30)
- Read: `README.md`, `AGENTS.md`, `docs/how-it-works.md`, `docs/pipelines.md`, the start of `src/engine/engine.ts`.
- Not read: the Herdr panel, the watch loop code, the tests, most of `src/`.

### What it is

A command, `perc`, in TypeScript. `perc run owner/repo#42` reads a GitHub issue and walks it through fixed stages (groom, plan, implement, review, deliver). It ends with a pull request. It stops once for the owner's approval.

### How it works

- The config is merged into one graph before the run starts. The graph never changes during the run.
- A run saves its state to a folder on disk after every step, so it can resume.
- A step is done only when it wrote `done.json` and its output files. The terminal's status is used only to notice an agent that needs a person.
- Each run has its own git worktree and branch.
- Every loop has a round cap, usually 3. At the cap the run pauses and asks the owner.
- The config holds many named pipelines. `feature` is only the default one. Each pipeline lists its own stages, inputs and ending.

### Features Stations does not have

- Seven typed exits: `pr`, `comment`, `issue`, `none`, `release`, `pr_review`, `private_fork_pr`. A pipeline can have several, and the first whose `when` guard holds runs.
- A router pipeline that picks another pipeline by label, comment or agent, and hands the ticket to a new linked run.
- Fan-out: one plan splits into slices, and each slice is a child run with its own PR.
- Pipelines that need no ticket (`ticket: none`) and take inputs instead.
- Triggers: `perc watch` starts runs from events or a schedule, with a ledger so nothing fires twice.
- Config layers (core, profile, repo) where a layer can lock a step.

### How it differs from Stations

| | Stations | Percolator |
|---|---|---|
| A workflow | A free graph of stages with `when` transitions | A fixed list of stages, with capped loops back |
| Where state lives | The ticket's board column | A run folder on disk |
| What the engine knows | Nothing about the use case, and CI checks it | It ships the `feature` pipeline |
| Runs | One dispatch pass over all tickets | One driver process per ticket |
| Install | Go, standard library only | Node 24, `gh`, Herdr's `hc` |

### Lessons

Take now, because they fix problems in slices we already plan:
1. **The engine enforces loop caps.** Percolator caps every loop itself. In Stations the cap is a `failuresInARow >= 3` line the config author must remember.
2. **Refuse to resume when the config changed.** Percolator stores a fingerprint of the graph and errors if it differs. A renamed column would strand Stations tickets.
3. **Mark what a stage creates.** Comments carry hidden markers and run ids are stable, so a resume finds what exists. This helps slice 6 and the overlapping-runs risk.
4. **One worktree per run.** Needed once agent stages edit code (slice 8).
5. **No shell.** Percolator passes argument arrays and never `shell: true`. Our `run` is a shell string. That is fine for trusted config, but ticket text must never be pasted into it.
6. **Docs stay true.** A rule in `AGENTS.md` plus a test that checks doc links.

Keep for later:
- **Router.** Needs several factories in one repo. Worth copying early: write the decision and the child's id before starting the child.
- **Typed exits.** Applies only if our `done` stage ever gets a side effect.
- **Fan-out.** Already under "Later" in `docs/tasks.md`.

Where Stations is ahead: a stricter engine/use-case boundary, a general `human` stage with `onError`, and a single Go binary that is easier for a teammate to try.

## Template

Copy this for the next project.

```
## <Project name>

- Repo: <url>
- Commit read: `<full sha>` (<date>)
- Read: <files>
- Not read: <files>

### What it is
### How it works
### Features Stations does not have
### How it differs from Stations
### Lessons
```
