# Comparisons with other projects

We compared Stations with other projects that take a ticket through stages with AI agents. This page keeps the four lessons that shape the design, then one section per project with the facts behind them.

To add a project, copy the "Template" at the bottom. Name the commit you read, never "main". Say what you did not read.

## Lessons

These are our own conclusions from reading the code. No project states them.

1. **Keep a small local record for each ticket, next to the board.**
   - Percolator and ferry both save a run record on disk: state, attempt counts and an event log. Stations already saves attempt counts in a history file next to the board (slice 5). It saves nothing else.
   - The board stays the visible view. Grow the history file to hold what the board can't: a fingerprint of the whole stage config (the engine can't read skill files without learning where they live, so that part is a decision in slice 6b), why each transition fired, and an id for each attempt.
   - Do this before the agent stage (slice 8).
2. **The engine decides what counts as done, not the agent.**
   - An agent's own report is a claim. Percolator requires a result file that matches a schema. Ferry's checks are strong where the tool runs them, and weak where the agent writes its own evidence (its review evidence and its `skip-review` note).
   - For Stations: pair an agent stage with a script stage that checks the work, and trust only that check. Affects slices 3, 5 and 8.
3. **Make limits impossible to leave out, not just advised.**
   - Percolator's config format requires a cap on every loop. Stations leaves it to a `failuresInARow >= 3` line.
   - Stations' counts already survive between runs, in the history file. The gap is that nothing forces a config to use them. Add a limit the engine applies to every stage. Affects slices 3 and 4, which are built, so it becomes a new slice.
4. **Treat every outside write as something a resume must find again.**
   - The identity of a post comes from ticket, stage and attempt. The engine puts a marker in the post and looks it up before posting.
   - Ferry saves "already replied" after posting, which leaves a crash window. Percolator's issue lookup checks only the last 50 issues. Affects slices 6 and 6a.

Also keep: the engine knows nothing about use cases. Both other projects build their workflow into the engine. Guardrails such as budgets belong in stage settings. Label each limit as a guardrail (stops mistakes) or a boundary (stops a determined agent).

## Percolator

- Repo: https://github.com/Zidious/percolator
- Commit read: `ba70b619577b167a3b9a8feebc27daa12c42d0b0` (2026-11-30)
- Read: the docs (`README.md`, `AGENTS.md`, `docs/how-it-works.md`, `docs/pipelines.md`), and the engine, graph build, config schema, exec, markers, exits, worktree and state code. A helper agent read most of the code. We checked `engine.ts`, `util/exec.ts` and `tracker/exits/comment.ts` ourselves.
- Not read: the Herdr panel, the watch loop, most tests.

### What it is

A command, `perc`, in TypeScript. `perc run owner/repo#42` reads a GitHub issue and walks it through the stages of a named pipeline. The default, `feature`, is groom, plan, implement, review, deliver. It ends with a pull request and stops once for the owner's approval.

### What it has that Stations does not

- Many named pipelines, each with its own stages, inputs and ending.
- Seven typed exits: `pr`, `comment`, `issue`, `none`, `release`, `pr_review`, `private_fork_pr`.
- A router pipeline that picks another pipeline and hands the ticket to a new linked run.
- Fan-out: one plan splits into slices, and each slice is a child run with its own PR.
- Triggers: `perc watch` starts runs from events or a schedule.
- Config layers where a layer can lock a step.

### What the code showed

- Loop caps are required by the config format. A config cannot make an unbounded loop. The counters reset on each owner resume.
- The resume check hashes step definitions and loops. It leaves out prompt files, ground versions and the Percolator version.
- State is saved with an atomic write after every step.
- Commands start with an argument array, never a shell. Ticket text goes into files, not command arguments.
- There is a per-step time limit that pauses the run and does not kill the agent. There is no cost budget.

### How it differs from Stations

| | Stations | Percolator |
|---|---|---|
| A workflow | A free graph of stages with `when` transitions | A fixed list of stages, with capped loops back |
| Where state lives | The ticket's board column | A run folder on disk |
| What the engine knows | Nothing about the use case, and CI checks it | It ships the `feature` pipeline |
| Runs | One dispatch pass over all tickets | One driver process per ticket |
| Install | Go, standard library only | Node 24, `gh`, Herdr's `hc` |

## ferry

- Repo: `dequelabs/playground-claude-marketplace`, folder `plugins/mdegen/ferry` (private to Deque)
- Commit read: `aebc3d6422c7c45e623670c9d54c33599fb75bcd`, branch `feat/mdegen-ferry-driver`
- Read: `README.md`, `docs/status.md`, `defaults/config.json`, and the hook, budget, approval, ticket and driver code. A helper agent read most of the code. We checked `cli-driver.ts`, `cli-driver-limits.ts`, `modes.ts`, `ticket.ts` and `driver-hook.ts` ourselves, only for the points we quote.
- Not read: most tests, and `cli-driver.ts` (about 210 KB) as a whole.

### What it is

A Claude Code plugin in TypeScript. A `/ferry` skill, which is a Claude session, plans and chooses each next step. A `ferry` command runs checks, keeps the review findings, and guards every push and GitHub write. It takes a ticket, a plain task or an open PR to a draft pull request, then handles CI and review comments.

### What it has that Stations does not

- Evidence checks before a PR opens: a full check run on a clean tree, a review of the latest commit, and an answer to every serious finding.
- Three modes (`supervised`, `attended`, `unattended`) that change how much approval each action needs.
- A per-run budget priced from Claude's own transcripts.
- A hook that blocks raw `git push` and `gh` writes.

### What the code showed

- The hook is a guardrail. Its file header says it stops mistakes, not an agent set on working around it. It does not cover `curl`, scripts the agent writes, or aliases.
- The soft budget stops new work. The hard budget only limits how far someone can raise it. A model with no price counts as free.
- The `words` approval level is a string the agent can supply. Only the `prompt` level is strong.
- Ticket text is labelled "data, not instructions", but only PR comment authors are checked for permission.
- A run keeps the config snapshot from its start. There is no check that refuses to resume on a changed config.
- A blocked tool call logs only that it was blocked, not why.

### How it differs from Stations

| | Stations | ferry |
|---|---|---|
| Who picks the next step | The engine, from `when` rules | The agent, inside limits the code enforces |
| Where state lives | The ticket's board column | A run folder on disk |
| Scope | Any factory | One job: ticket to PR |
| Install | Go, standard library only | Node 22.18+, `gh`, Claude Code |

## Template

Copy this for the next project.

```
## <Project name>

- Repo: <url>
- Commit read: `<full sha>`
- Read: <files, and who read them>
- Not read: <files>

### What it is
### What it has that Stations does not
### What the code showed
### How it differs from Stations
```
