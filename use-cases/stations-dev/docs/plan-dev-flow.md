# Plan: a dev flow for building factory-stations itself

Goal: a factory that takes one GitHub issue of this repo to a merged pull request. Every change follows `AGENTS.md`. It lives in `use-cases/stations-dev/` and uses the engine only through `stations.json`.

Status: plan only. No stage, script or skill exists yet.

## New words

Each word has one meaning. The words in `docs/tasks.md` keep their meanings.

- **Subtask:** one part of a ticket. It has its own acceptance criteria and a check that a machine can run.
- **Check:** a command with an expected result, such as `go test ./internal/engine -run TestX` fails first, then passes.
- **Worker:** a separate AI session that the Build session starts for one subtask.
- **Lead:** the Build session when it hands subtasks to workers.

## Terms from elsewhere

- **Attempt, attempt limit, `onError`:** see "The config" and slice 6c in `docs/tasks.md`. An attempt is one run of a stage for a ticket since a person last decided for it. The engine's default limit is 3. `onError` names the stage a ticket goes to when a stage fails.
- **Safe name:** the ticket id turned into a name for a folder and a branch. For example `dequejosie/factory-stations#14` becomes `dequejosie-factory-stations-14`.
- **Prefix:** the word that starts a commit subject or a PR title. It is `feat`, `fix`, `docs`, `refactor`, `test` or `chore`.
- **Slices 6d, 9a and 9b:** pieces of building this project, listed in `docs/tasks.md`. 6d adds the Stage and Factory fields to a shared board. 9a adds lanes. 9b adds a budget and working hours.
- **The owner's skills:** `pr-review-cycle`, `pr-upkeep`, `factory-spec` and `write-tech-spec` live in `~/.claude/skills`.
  - `pr-review-cycle` has a fresh session review a PR, then fixes the valid comments.
  - `pr-upkeep` fixes review comments and merge conflicts on open PRs every 30 minutes.
  - `factory-spec` and `write-tech-spec` write specs for other flows. This plan copies their shape.
- **`/mdegen:qa`:** the `qa` skill of the `mdegen` plugin. It tests a change from the user's side.
- **Issues #14 and #15:** examples of the ticket format, [#14](https://github.com/dequejosie/factory-stations/issues/14) and [#15](https://github.com/dequejosie/factory-stations/issues/15).

## The flow

A ticket is one GitHub issue that has a Factory value. Its id is `dequejosie/factory-stations#<number>`. The board is a GitHub project. A sub-issue is not a ticket until child tickets exist (see "Subtasks now and later").

| # | Stage | Kind | Skill or script | Outcomes, and where they go | Timeout |
|---|---|---|---|---|---|
| 1 | Spec | agent | `stations-dev:spec` (new) | `specced` to Approve spec. `needs-split` to Split. `blocked` to Needs you. | 40m |
| 2 | Split (optional) | agent | `stations-dev:split` (new) | `split` to Approve spec. `blocked` to Needs you. | 20m |
| 3 | Approve spec | human | none | `approved` to Build. `changes-requested` to Spec. | none |
| 4 | Build | agent | `stations-dev:build` (new) and a worker agent (new) | `built` to Open PR. `blocked` to Needs you. | 90m |
| 5 | Open PR | script | `scripts/open-pr.sh` (new) | `opened` to Review | 5m |
| 6 | Review | agent | `pr-review-cycle` | `reviewed` to QA | 90m |
| 7 | QA | script | the shared `run-qa.sh` (new), which starts `/mdegen:qa` | `ready` to Merge. `not-ready` to Build. `blocked-on-question` and `not-tested` to Needs you. | 60m |
| 8 | Merge | human | none | `merged` and `closed` to Done | none |
| 9 | Needs you | human | none | `retry-spec` to Spec. `retry-build` to Build. `abandon` to Done. | none |
| 10 | Done | done | none | none | none |

An error, a timeout or a reached attempt limit in any agent or script stage sends the ticket to Needs you through `onError`.

Every agent and script stage uses the engine's default attempt limit of 3. Human stages have none, because a person is the limit.

The longest loop is a QA `not-ready`. Build, Open PR, Review and QA all run again on each pass. So a ticket gets 3 passes. Then it goes to Needs you, with no fourth Build run. A person's decision at Approve spec, Merge or Needs you starts the count again.

Needs you can restart a ticket only at Spec or Build. That is on purpose. Build continues from the commits already on the branch, so `retry-build` after a failed Open PR, Review or QA loses no work.

Each stage has its own column on the board, and the Stage field names the stage. The config sets `factory` to `stations-dev` and `intakeColumn` to Spec's column. To hand over a ticket, a person sets its Factory and puts it in that column (slice 6d).

## What each stage does

The engine does not give a stage the issue's title or body. Each stage reads the issue with `gh issue view`. The issue is the only thing that passes between stages, so the contract lives in one place.

**Spec.** It writes the contract on the issue, in two steps.
- **Triage.** If the issue is closed, a duplicate, or too unclear to spec, the outcome is `blocked`. The open question goes in the reason. Nothing is posted.
- **Write.**
  - It saves the original body as a comment. The comment holds the attempt id, so a second run does not post it twice.
  - It rewrites the body in the format of issues #14 and #15: Problem (or Why), Plan, Out of scope, and Acceptance criteria as a checklist. The acceptance criteria are the product spec. Each one is a measurable outcome.
  - If the issue already has those sections, it keeps the author's text and only tightens the acceptance criteria.
  - It adds the tech spec in a `<details>` section, with the numbered steps and the tests to write first.
  - The outcome is `needs-split` when the work is too big for one reviewable PR, or when parts of it can be built and checked on their own. Otherwise it is `specced`. For `needs-split` it also adds a line to the tech spec, `Parent QA: yes` or `Parent QA: no`.
- **A second run.** A human stage can only set an outcome word, so a person writes the reason as a comment on the issue first. That covers `changes-requested`, and the answer to a `blocked` question before `retry-spec`. On a second run Spec does not save the body again, because the first comment already holds the original. It reads the people's comments, then revises the current body.
- **Sources.** The skill follows the shape of `factory-spec`, and follows `write-tech-spec` for the tech section. It reuses the checklist of `dequelabs:groom-ticket`, but does not call that skill. That skill and `/groom-ticket` ask questions and edit the issue only after a person approves.

**Split (optional).** It runs only after `needs-split`, so a small ticket never pays for it.
- It writes a subtask plan into the tech spec's `<details>` section, as a list and a JSON block. Each subtask has a key, a title, the paths it may touch, `blockedBy`, `parallelSafe` and a check.
- It creates one GitHub sub-issue for each subtask with `gh`, and links it to the parent. Each sub-issue holds the subtask's acceptance criteria and check. The exact `gh` call is checked in step 0.
- It adds each sub-issue to the project with no Factory value, so the engine ignores it until child tickets exist (see "Subtasks now and later").
- The size is not fixed by a number. The skill balances two goals: each subtask is small, and the subtasks depend on each other as little as possible. Parts that must change together stay in one subtask. Parts that can stand alone become separate subtasks. The plan says why it cut where it did.
- A subtask with no check a machine can run is folded into the subtask next to it. If that cannot be done, the outcome is `blocked`. This is the rule `factory-spec` uses.
- It comes before Approve spec, so a person approves the spec and the subtask plan together.

**Approve spec.** A person reads the acceptance criteria, the tech spec and the subtask plan on the issue.

**Build.**
- It reads the issue, `AGENTS.md`, `docs/design-principles.md` and the slice in `docs/tasks.md`. It stops with `blocked` if a dependency is not done or an open PR touches the same files.
- It writes one test for each acceptance criterion, in a `test:` commit, and watches the tests fail. Then it writes the code in a `feat:` commit.
- It runs the commands that `AGENTS.md` lists under Commands. All must pass before it reports `built`.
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
- It pushes with `git push origin HEAD:refs/heads/<prefix>/<safe name>`. The `<prefix>` is the prefix at the start of `pr-title.txt`, such as `feat`. The push is never forced.
- It opens a draft PR into `main`, unless a PR for that branch already exists. A second run then pushes new commits and opens nothing.
- It refuses a branch named `main`, and a title with no allowed prefix.

**Review.** It runs `pr-review-cycle` on the PR. That skill starts a fresh reviewer session that posts its findings, then fixes the valid ones, pushes and replies on every thread, for at most 3 cycles. Its design-principles check covers the repo's principles. Its spec check covers only axe tickets, so QA is what checks the acceptance criteria.

**QA.** `/mdegen:qa` cannot be started by an agent, and it must start in a fresh session, so the tester has not seen the code.
- The shared `run-qa.sh` takes three arguments: the skill name, a target (a PR URL or a branch) and the path for the report. It starts `claude -p "/mdegen:qa verify <target>" --unattended` with `--model` and `--effort` set. Both this use case and `systematic-bug-fix` call it.
- QA judges only from the user's side: it builds and runs `stations` and tests it against the acceptance criteria on the issue. It posts nothing.
- The script reads QA's verdict and sets the outcome: `ready`, `not-ready`, `blocked-on-question` or `not-tested`. The config's transitions decide where each goes.
- For `not-ready` the script copies QA's report to the path it was given. This use case passes `qa-report.md` in the ticket folder. The `systematic-bug-fix` use case passes `evidence/feedback-qa.md`.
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

The engine lacks three things for this. Each is a small slice, starts with a failing test, and holds no use-case word:
1. A `parent` field on a ticket. The GitHub board reads it from the sub-issue link.
2. `blockedBy`. The engine does not run a ticket while a blocker is not in a done stage. The ticket's status is `waiting`, and the reason names the blocker. This widens `waiting`, which today means only a human stage with no outcome.
3. A way to hold the parent: the stage `trigger: every-dispatch` that the config accepts and nothing uses yet, and a condition such as `openChildren == 0`.

Creating the children needs no engine change. Split's agent creates the issues with `gh` and sets Factory and Stage on the project. Step 0 checks that GitHub's API exposes the sub-issue and blocked-by links.

Until lanes (slice 9a) exist, children run one after another. They are still tracked and tested separately.

The subtask plan keeps the same fields in both versions, so only Split's last step changes.

## How the rules in AGENTS.md are kept

| Rule | How |
|---|---|
| Own branch and worktree | The engine makes both for each ticket. `repos` is `["factory-stations"]`, `reposDir` is `~/Deque`, and `workRoot` is `~/Deque/factory-stations-worktrees`. The local branch is named after the ticket. Only the pushed branch is `<prefix>/<safe name>`. |
| Never push to `main` | Spec, Split and Build get no `git push` permission. Open PR is the only stage that creates the pushed branch, and it refuses `main`. The engine's branch does not track `origin/HEAD`. Review must push fixes to the PR branch, and a permission rule cannot limit a push to one branch. GitHub's `main` is not protected, so branch protection is an open item below. |
| Tests first | Build follows `AGENTS.md`. Nothing in the flow checks it by machine. A person asked for no separate Check stage. Review and the person reading the PR are the checks. |
| Standard library only | Build follows `AGENTS.md`. Review looks for a new `require` in `go.mod`. |
| Design principles | Build reads `docs/design-principles.md` first. Review checks the diff against it. |
| Comments say why | Build follows `AGENTS.md`. |
| Commit and PR title prefixes | Build follows `AGENTS.md`. Open PR holds the one machine copy of the allowed prefixes and refuses any other. Its test fails if that list differs from `AGENTS.md`. |

The skills point at `AGENTS.md` and never copy its rules, so each rule has one home.

## Design principles

`docs/design-principles.md` applies to this plan too.

| Principle | How the plan follows it |
|---|---|
| 1. Easier to change | The config names skills as plain text, so a skill can be swapped without touching the engine. `run-qa.sh` gets the skill name, target and report path as arguments. Spec saves the issue's original body before it rewrites it, so that choice can be undone. |
| 2. One home for each piece of knowledge | The issue is the one place the contract lives. `AGENTS.md` is the one home for the repo's rules. `agent.sh` and `run-qa.sh` have one shared home. The attempt limit is the engine default, written once. |
| 3. One purpose each | Spec writes the contract, Split cuts it, Build writes code, Open PR pushes, Review reviews, QA tests. The lead only hands out and checks subtasks. Each worker builds one. |
| 4. Keep decisions reversible | Sub-issues now and child tickets later use the same subtask fields. Subtask size has no fixed number. Outline approval, a Check stage and a waiting parent are left out until needed. |

The plan bends two principles on purpose:
- Spec does two jobs, triage and writing. A separate Groom stage repeated the same outline, which broke principle 2 more. If the skill grows, split Triage back out. It is a small config edit.
- Review and QA use skills from the owner's own machine, which weighs against principle 1. Another person names their own skills in the config.

## Steps

Each step is one commit. Each starts with a failing test, as `AGENTS.md` requires, and ends with something you can run.

0. **Hand tests, to find out before building.**
   - Can `pr-review-cycle` start its own `claude -p` sessions from inside an agent stage, with the permissions the stage grants?
   - Can a worker run `go` and `git` under `claude -p`, and can it get its own worktree? If not, workers run one at a time.
   - Can `/mdegen:qa` test `stations` once the README says how to build and run it?
   - Which `gh` call creates a sub-issue and links it to its parent?
   - Do the Stage and Factory fields of slice 6d work on a throwaway GitHub project? That slice is built but not checked by hand.
1. **Refactor the shared scripts, in its own pull request first.** The a11y use case holds the one agent command, `agent.sh`, with its test and the `git-repo.sh` test helper. Move them to one shared home that every use case points at. Tests first: the a11y tests still pass from the new place. Then `agent.sh` passes `--model` and `--effort` from a stage's `settings`, with a test. This pull request edits files the a11y branches in flight also touch, so check those first. `run-qa.sh` does not exist yet. Step 5 writes it in this same home.
2. **Flow test.** `tests/flow.test.sh` runs a copy of `stations.json` through `stations dispatch` with a fake agent command, like step 1 of `a11y-bug-fix/docs/plan-fewer-stages.md`. `stations validate` and `stations graph` pass on the config.
3. **Every path with fakes.** Fake outcomes carry a ticket through each transition in the table. Cases include Spec `blocked` and `needs-split`, and QA `not-ready` back to Build.
4. **`open-pr.sh`**, with a fake `gh` and a local bare remote. Tests: it refuses `main`, refuses a title with no allowed prefix, accepts exactly the prefixes `AGENTS.md` lists, opens a draft, reuses an existing PR, and never forces a push.
5. **`run-qa.sh`**, in the shared home, with a fake `claude`. Tests: each verdict maps to its outcome, the skill name, target and report path come from its arguments, `--model` and `--effort` are passed, the report is copied to the given path for `not-ready`, and a missing result is an error.
6. **The skills and the worker agent.** Shell tests check that each skill names its outcome words and the files it uses. Whether Claude follows the text can only be checked in step 8.
7. **README** for the use case, and the README line that tells QA how to build and run `stations`.
8. **First real run** on one small real issue, then on one that needs a split. Check that the spec lands on the issue, that Build reads it, that the PR is a draft, that Review and QA run, that sub-issues get their comments, and how long each stage takes against its timeout.

## Open items

Each has a default. The default is used until a person decides.

- **Where the shared scripts live.** Default: `adapters/claude-code/`, because the agent command is specific to Claude Code. It is not an adapter in the sense of `docs/tasks.md`, because it does not read the status snapshot. The Layout section of `docs/tasks.md` should then say what else lives there. Only the coordinating session edits that file.
- **Other shared scripts.** `run-qa.sh` is shared from the start. `open-pr.sh` is shared only if the `systematic-bug-fix` Open PR turns out to use the same guards.
- **No "changes requested" loop at Merge.** Default: none, because `pr-upkeep` already handles review comments on open PRs.
- **`docs/tasks.md`.** Default: a person edits the slice's row after the merge, because the file says only the coordinating session edits it. The engine slices under "Subtasks now and later" also need rows there.
- **Branch protection.** Turn on branch protection for `main` on GitHub, so a stray push is refused.
- **Review and QA cost.** `pr-review-cycle` starts a reviewer that fans out 12 sub-agents, and every `not-ready` repeats Build, Open PR, Review and QA. No spend limit exists until slice 9b. Only the timeouts and the attempt limit of 3 bound it.
- **Split guideline.** After the first real splits, write down in the Split skill what balance worked.

## Limits to know

- One `dispatch` runs one stage at a time, because lanes (slice 9a) are not built. A long Build blocks every other ticket.
- Run the factory with a `stations` binary built from `main`, never from a ticket's worktree.

## Not in this plan

- A Check stage that re-runs the local tests by script. A person asked for none.
- CI. It is slice 10.
- A stage that moves a ticket to `merged` by itself. A person sets it.
