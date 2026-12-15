# Plan: a dev flow for building factory-stations itself

Goal: a factory that takes one GitHub issue of this repo to a merged pull request. Every change follows `AGENTS.md`. It lives in `use-cases/stations-dev/` and uses the engine only through `stations.json`.

Status: plan only. No stage, script or skill exists yet.

## New words

Each word has one meaning. The words in `docs/tasks.md` keep their meanings.

- **Subtask:** one part of a ticket. It has its own acceptance criteria and a check that a machine can run.
- **Check:** a command with an expected result, such as `go test ./internal/engine -run TestX` fails first, then passes.
- **Worker:** a separate AI session that the Build session starts for one subtask.
- **Lead:** the Build session when it hands subtasks to workers.

## The flow

A ticket is one GitHub issue. Its id is `dequejosie/factory-stations#<number>`. The board is a GitHub project.

| # | Stage | Kind | Reuses | Outcomes, and where they go | Timeout |
|---|---|---|---|---|---|
| 1 | Groom | agent | `stations-dev:groom` (new) | `clear` to Spec. `drafted` to Spec. `blocked` to Needs you. | 15m |
| 2 | Spec | agent | `stations-dev:spec` (new) | `specced` to Approve spec. `needs-split` to Split. `blocked` to Needs you. | 30m |
| 3 | Split (optional) | agent | `stations-dev:split` (new) | `split` to Approve spec. `blocked` to Needs you. | 20m |
| 4 | Approve spec | human | none | `approved` to Build. `changes-requested` to Spec. | none |
| 5 | Build | agent | `stations-dev:build` (new) and a worker agent (new) | `built` to Open PR. `blocked` to Needs you. | 90m |
| 6 | Open PR | script | `scripts/open-pr.sh` (new) | `opened` to Review | 5m |
| 7 | Review | agent | `pr-review-cycle` | `reviewed` to QA | 90m |
| 8 | QA | script | the shared `run-qa.sh` (new), which starts `/qa` | `ready` to Merge. `not-ready` to Build. `blocked-on-question` and `not-tested` to Needs you. | 60m |
| 9 | Merge | human | none | `merged` and `closed` to Done | none |
| 10 | Needs you | human | none | `retry-groom` to Groom. `retry-spec` to Spec. `retry-build` to Build. `abandon` to Done. | none |
| 11 | Done | done | none | none | none |

An error, a timeout or a reached attempt limit in any agent or script stage sends the ticket to Needs you through `onError`.

Build has `maxAttempts` 4. Every other stage uses the engine default of 3.

Each stage name is also its column.

## What each stage does

The engine does not give a stage the issue's title or body. Each stage reads the issue with `gh issue view`. The issue is the only thing that passes between stages, so the contract lives in one place.

**Groom.** It checks whether the issue already has a clear outline. An outline is clear when it has a Problem (or Why), a Plan, Out of scope, and Acceptance criteria as a checklist, in the format of issues #14 and #15. Each criterion must be a measurable outcome, and no open question may remain.
- A clear outline: outcome `clear`, and nothing is posted.
- An unclear outline: it drafts one in that format and posts it as an issue comment. The issue body is left alone. Outcome `drafted`. A person sees the outline once, at Approve spec.
- It cannot tell what the issue is about, or the issue is closed or a duplicate: outcome `blocked`.
- The new skill reuses the checklist of `dequelabs:groom-ticket`. It does not call that skill, because that skill and `/groom-ticket` ask questions and edit the issue only after a person approves.

**Spec.** It writes the contract on the issue.
- First it saves the original body as a comment. The comment holds the attempt id, so a second run does not post it twice.
- Then it rewrites the body. The product spec is the acceptance criteria. The tech spec goes in a `<details>` section with the numbered steps and the tests to write first.
- Outcome `needs-split` when the work is too big for one reviewable PR, or when parts of it can be built and checked on their own. Otherwise `specced`.
- It adds a line to the tech spec: `Parent QA: yes` or `Parent QA: no`. Only a split ticket needs it.
- The skill follows the shape of `factory-spec`, and follows `write-tech-spec` for the tech section.

**Split (optional).** It runs only after `needs-split`, so a small ticket never pays for it.
- It writes a subtask plan into the tech spec's `<details>` section, as a list and a JSON block. Each subtask has a key, a title, the paths it may touch, `blockedBy`, `parallelSafe` and a check.
- It creates one GitHub sub-issue for each subtask and links it to the parent. Each sub-issue holds the subtask's acceptance criteria and check. The exact `gh` call is checked in step 0.
- It adds each sub-issue to the project with no Factory value, so the engine ignores it until child tickets exist (see "Subtasks now and later").
- The size is not fixed by a number. The skill balances two goals: each subtask is small, and the subtasks depend on each other as little as possible. Parts that must change together stay in one subtask. Parts that can stand alone become separate subtasks. The plan says why it cut where it did.
- A subtask with no check a machine can run is folded into the subtask next to it. If that cannot be done, the outcome is `blocked`. This is the rule `factory-spec` uses.
- It comes before Approve spec, so a person approves the spec and the subtask plan together.

**Approve spec.** A person reads the acceptance criteria, the tech spec and the subtask plan on the issue.

**Build.**
- It reads the issue, `AGENTS.md`, `docs/design-principles.md` and the slice in `docs/tasks.md`. It stops with `blocked` if a dependency is not done or an open PR touches the same files.
- It writes one test for each acceptance criterion, in a `test:` commit, and watches the tests fail. Then it writes the code in a `feat:` commit.
- It runs `go build ./...`, `go vet ./...`, `gofmt -l .` and `go test ./...`. All must pass before it reports `built`. It adds no module to `go.mod`.
- It writes `pr-title.txt` and `pr-body.md` in the ticket folder, outside the repo. The body lists which test covers which criterion.
- When the issue has a subtask plan, Build is the lead.
  - It follows `blockedBy`.
  - It gives each subtask to a worker, with only that subtask's scope and check.
  - It runs the check itself after each worker, because a worker's report is only a claim.
  - It comments the check's result on the subtask's sub-issue and closes the sub-issue when the check passes.
  - Each subtask becomes its own commit in the one branch.
  - Subtasks marked `parallelSafe` may run together, each worker in its own worktree.
- After a `not-ready` from QA, it reads `qa-report.md` in the ticket folder and fixes what the report says.
- It does not edit `docs/tasks.md`. A person updates the slice's row after the merge. It does strike fixed items in `docs/review-notes.md`.

**Open PR.**
- It pushes with `git push origin HEAD:refs/heads/<prefix>/<safe name>`. The prefix comes from the prefix of `pr-title.txt`. The push is never forced.
- It opens a draft PR into `main`, unless a PR for that branch already exists. A second run then pushes new commits and opens nothing.
- It refuses a branch named `main`, and a title with no allowed prefix.

**Review.** It runs `pr-review-cycle` on the PR. That skill starts a fresh reviewer session that posts its findings, then fixes the valid ones, pushes and replies on every thread, for at most 3 cycles. Its design-principles check covers the repo's principles. Its spec check covers only axe tickets, so QA is what checks the acceptance criteria.

**QA.** `/qa` cannot be started by an agent, and it must start in a fresh session, so the tester has not seen the code.
- The shared `run-qa.sh` takes a target, a PR URL or a branch. It starts `claude -p "/qa verify <target>" --unattended` with `--model` and `--effort` set.
- QA judges only from the user's side: it builds and runs `stations` and tests it against the acceptance criteria on the issue. It posts nothing.
- The script reads QA's verdict and sets the outcome: `ready`, `not-ready`, `blocked-on-question` or `not-tested`. The config's transitions decide where each goes. For `not-ready` it copies the report to `qa-report.md` in the ticket folder.
- QA has no product reference for a command-line tool. It works out how to build and run `stations` from the README, so the README must say how to build `stations` and run it on `examples/three-stage.json`. QA also needs Node 22.18 or later on the PATH.

**Merge.** A person reads the PR and merges it on GitHub, then sets `merged`. After `merged` or `closed`, Done removes the ticket's worktree and branches. The branch was pushed, so the cleanup is allowed to remove it.

## Subtasks now and later

**Now (no engine change).** Subtasks are commits in one branch, built by workers. Each has a sub-issue on the board, so progress is visible: a comment with its check result, then closed. The one PR gets one Review and one QA at the end, and that QA tests the parent's acceptance criteria. `Parent QA` is not needed yet.

**Later (engine work first).** Each subtask becomes its own ticket with its own branch, PR and QA:
- A child ticket enters at Build, because the spec is already approved. It goes Build, Open PR, Review, QA, Merge, Done.
- Each child PR merges into `main`, and a person merges each one.
- A child with `blockedBy` waits until the child it depends on is Done. Its branch then starts from `main` with the earlier work in it.
- The parent waits in a Subtasks stage until every child is Done.
- Then the parent runs one QA on `main` against its own acceptance criteria when its spec says `Parent QA: yes`. Otherwise it goes to Done.

The engine lacks four things for this. Each is a small slice, starts with a failing test, and holds no use-case word:
1. A `parent` field on a ticket. The GitHub board reads it from the sub-issue link.
2. `blockedBy`. The engine does not run a ticket while a blocker is not in a done stage. The ticket's status is `waiting`, and the reason names the blocker.
3. A way to hold the parent: the stage `trigger: every-dispatch` that the config accepts and nothing uses yet, and a condition such as `openChildren == 0`.
4. Creating the children. Split's script can create the issues and set Factory and Stage on the project, so this may need no engine change. Check that GitHub's API exposes the sub-issue and blocked-by links.

Until lanes (slice 9a) exist, children run one after another. They are still tracked and tested separately.

The subtask plan keeps the same fields in both versions, so only Split's last step changes.

## How the rules in AGENTS.md are kept

| Rule | How |
|---|---|
| Own branch and worktree | The engine makes both for each ticket. `repos` is `["factory-stations"]`, `reposDir` is `~/Deque`, and `workRoot` is `~/Deque/factory-stations-worktrees`. The local branch is named after the ticket. Only the pushed branch is `<prefix>/<safe name>`. |
| Never push to `main` | Groom, Spec, Split and Build get no `git push` permission. Open PR is the only stage that creates the pushed branch, and it refuses `main`. The engine's branch does not track `origin/HEAD`. Review must push fixes to the PR branch, and a permission rule cannot limit a push to one branch. GitHub's `main` is not protected, so branch protection is an open item below. |
| Tests first | Build's skill requires it. Nothing in the flow checks it by machine. A person asked for no separate Check stage. Review and the person reading the PR are the checks. |
| Standard library only | Build's skill forbids a new `require`. Review looks for it. |
| Design principles | Build reads `docs/design-principles.md` first. Review checks the diff against it. |
| Comments say why | Build's skill states it. |
| Commit and PR title prefixes | Build's skill states it. Open PR refuses a title with no allowed prefix. |

## Steps

Each step is one commit. Each starts with a failing test, as `AGENTS.md` requires, and ends with something you can run.

0. **Hand tests, to find out before building.**
   - Can `pr-review-cycle` start its own `claude -p` sessions from inside an agent stage, with the permissions the stage grants?
   - Can a worker run `go` and `git` under `claude -p`, and can it get its own worktree? If not, workers run one at a time.
   - Can `/qa` test `stations` once the README says how to build and run it?
   - Which `gh` call creates a sub-issue and links it to its parent?
   - Do the Stage and Factory fields of slice 6d work on a throwaway GitHub project? That slice is built but not checked by hand.
1. **Refactor the shared scripts, in its own pull request first.** The a11y use case holds the one agent command, `agent.sh`, with its test and the `git-repo.sh` test helper. Move them to one shared home that every use case points at. Tests first: the a11y tests still pass from the new place. Then `agent.sh` passes `--model` and `--effort` from a stage's `settings`, with a test. This pull request edits files the a11y branches in flight also touch, so check those first.
2. **Flow test.** `tests/flow.test.sh` runs a copy of `stations.json` through `stations dispatch` with a fake agent command, like step 1 of `a11y-bug-fix/docs/plan-fewer-stages.md`. `stations validate` and `stations graph` pass on the config.
3. **Every path with fakes.** Fake outcomes carry a ticket through each transition in the table. Cases include Groom `clear` and `drafted`, Spec `needs-split`, and QA `not-ready` back to Build.
4. **`open-pr.sh`**, with a fake `gh` and a local bare remote. Tests: it refuses `main`, refuses a title with no prefix, opens a draft, reuses an existing PR, and never forces a push.
5. **`run-qa.sh`**, in the shared home, with a fake `claude`. Tests: each verdict maps to its outcome, `--model` and `--effort` are passed, the report is copied for `not-ready`, and a missing result is an error.
6. **The skills and the worker agent.** Shell tests check that each skill names its outcome words and the files it uses. Whether Claude follows the text can only be checked in step 8.
7. **README** for the use case, and the README line that tells QA how to build and run `stations`.
8. **First real run** on one small real issue, then on one that needs a split. Check that the spec lands on the issue, that Build reads it, that the PR is a draft, that Review and QA run, that sub-issues get their comments, and how long each stage takes against its timeout.

## Open items

Each has a default. The default is used until a person decides.

- **Where the shared scripts live.** Default: `adapters/claude-code/`, because the agent command is specific to Claude Code. It is not an adapter in the sense of `docs/tasks.md`, because it does not read the status snapshot.
- **Other shared scripts.** `run-qa.sh` is shared from the start. `open-pr.sh` is shared only if the `systematic-bug-fix` Open PR turns out to use the same guards.
- **No "changes requested" loop at Merge.** Default: none, because `pr-upkeep` already handles review comments on open PRs.
- **`docs/tasks.md`.** Default: a person edits the slice's row after the merge, because the file says only the coordinating session edits it. The engine slices under "Subtasks now and later" also need rows there.
- **Branch protection.** Turn on branch protection for `main` on GitHub, so a stray push is refused.
- **Review and QA cost.** `pr-review-cycle` starts a reviewer that fans out 12 sub-agents, and every `not-ready` repeats Build, Open PR, Review and QA. No spend limit exists until slice 9b. Only the timeouts and Build's limit of 4 bound it.
- **Split guideline.** After the first real splits, write down in the Split skill what balance worked.

## Limits to know

- One `dispatch` runs one stage at a time, because lanes (slice 9a) are not built. A long Build blocks every other ticket.
- Run the factory with a `stations` binary built from `main`, never from a ticket's worktree.

## Not in this plan

- A Check stage that re-runs the local tests by script. A person asked for none.
- CI. It is slice 10.
- A stage that moves a ticket to `merged` by itself. A person sets it.
