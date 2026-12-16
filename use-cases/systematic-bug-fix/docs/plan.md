# Plan: a bug-fix factory around the `systematic-debugging` skill

Goal: a factory that fixes a bug from a GitHub issue to an opened PR. The `systematic-debugging` skill (`~/.claude/skills/systematic-debugging/SKILL.md`) runs **unchanged**, as one agent stage. The stages automate only the work around it. The factory is general and knows nothing about accessibility. The `a11y-bug-fix` use case stays as it is.

Source of the stage list: how issue #10166 was fixed by hand, compared with what the skill covers.

## What the skill covers, and what it does not

| The skill covers | The skill does not cover, so a stage does |
|---|---|
| Four phases: root cause, pattern analysis, hypothesis, implementation | Reading the ticket, its comments and earlier PRs |
| "No fix without a root cause", and "stop after 3 failed fixes" | Setting up a real-product run |
| A failing test, then a passing one, then the full suite | Checking that the new test fails without the fix |
| | Asking whether the chosen fix is the best one |
| | Review, QA, opening the PR, cleanup |
| | Asking a person for missing information: it has no pause rule |

## Stages

| Stage | Kind | What it does | Outcomes, and where they go |
|---|---|---|---|
| Prepare | script | Makes the ticket folder. Writes the issue, comments and linked PRs to `evidence/ticket.md`. Sets up a real-extension run (matching Chromium, extension folder, `AXE_API_URL`, cookie). | `succeeded` to Debug |
| Debug | agent | Runs `systematic-debugging` start to finish. Makes two commits: the failing test first, then the fix. Reads every `evidence/feedback-*.md` file. | `fixed` to Verify. `cannot-reproduce`, `needs-info` and `architectural-problem` (the skill's "three fixes failed, stop") to Needs you. |
| Verify | script | Finds the test commit: the one commit after the base branch whose subject starts with `test:`. If there is not exactly one, the outcome is `invalid-test`. The fix is `HEAD`, so later Debug and Self-review commits do not confuse it. Checks out the test commit alone and runs the new test, expecting a real assertion failure. Then checks out `HEAD` and runs the full suite. The test command comes from the stage's `settings`. On any other outcome it writes the reason to `evidence/feedback-verify.md`. | `confirmed` to Self-review. `test-passes-without-fix`, `invalid-test` (the test breaks before it runs) and `suite-fails` to Debug. |
| Self-review | agent | Runs `dequelabs:review-pr`, fixes the valid findings. | `clean` to Design review. `fixed` to Verify. |
| Design review | agent | A fresh session. Reads the issue and the diff, not the author's notes. Lists at least one other way to fix it. On `concerns` it writes `evidence/feedback-design-review.md`. | `sound` to QA. `concerns` to Debug. |
| QA | script | The shared `run-qa.sh` starts `/mdegen:qa` on the ticket's branch in a fresh session, because an agent cannot start it and the tester must not have seen the code. The script takes the skill name, the target and the report path as arguments. For `not-ready` it copies QA's report to `evidence/feedback-qa.md`. | `ready` to Approve PR. `not-ready` to Debug. `blocked-on-question` and `not-tested` to Needs you. |
| Approve PR | human | The person reads the diff and PR text. For `changes-requested` the person first writes `evidence/feedback-approve.md`. | `approved` to Open PR. `changes-requested` to Debug. |
| Open PR | script | Pushes, reopens the issue, writes the PR body from a template that names the trade-offs. | `succeeded` to Cleanup |
| Cleanup | script | Deletes the dev test records and any extra browser installs. | `succeeded` to Done |
| Needs you | human | Catches errors, `cannot-reproduce`, `needs-info`, `architectural-problem`, and the attempt limit. | `retry-debug` to Debug. `retry-open-pr` to Open PR. `retry-cleanup` to Cleanup. `abandon` to Done, which also removes the ticket's worktree. |
| Done | done | | |

A script stage that fails sends the ticket to Needs you through `onError`. The person then picks the stage to retry, so a failed push does not re-run the Debug agent, and can `abandon` a ticket that cannot be fixed.

Verify was left out in an earlier draft because the skill's phase 4 runs the full test suite. It is back because the skill only asks for a failing test and trusts the agent's word. The factory already has this pattern in `a11y-bug-fix/scripts/check-reproduction.sh`, which rejects `passes-unexpectedly` and `not-a-real-failure`.

## Keeping the skill unchanged

The engine's prompt holds only the ticket id, stage, skill names, repo paths and the result-file instruction (`internal/shellrunner/agent.go`, `promptFor`). The only per-stage lever is `skills`. So the Debug stage lists two skills:

- `systematic-debugging`: the method, untouched.
- `systematic-bug-fix:debug-handoff`: a small wrapper in this use case's `plugin/skills/`. It holds routing only, never the phases:
  - the outcome words `fixed`, `cannot-reproduce`, `needs-info` and `architectural-problem`
  - the skill says to stop and "discuss with the team" after three failed fixes. In a stage there is no chat, so the wrapper maps that to `architectural-problem`: write what was tried to `evidence/question.md` and stop
  - the rule to write `needs-info` and stop, instead of asking, because a stage has no chat
  - where to write the question: `evidence/question.md`
  - to read `evidence/ticket.md` first, and `evidence/answer.md` if it exists
  - to make the failing test its own commit with a `test:` subject, then commit the fix, so Verify can check out the test commit alone
  - to read every `evidence/feedback-*.md` file and fix what it says, then move each file it has read into `evidence/feedback-done/`, so the next pass sees only new feedback

## How text gets back to Debug

A human stage can only set an outcome word. It cannot carry text. Four stages send a ticket back to Debug (Verify, Design review, QA, Approve PR), so without text Debug would not know why and would likely repeat its fix. Text travels in files:

1. The stage that sends the ticket back writes `evidence/feedback-<stage>.md`: Verify, Design review and QA write it themselves, and for Approve PR the person writes it before setting the outcome.
2. For a question, Debug writes `evidence/question.md` and ends with `needs-info`. The person writes `evidence/answer.md` and sets `retry-debug`.
3. Debug starts a fresh session. It reads the ticket, the question and answer, and every feedback file, then continues.

The engine does not check that these files exist. The wrapper skill must say what to do if `answer.md` is missing after `needs-info`: end with `needs-info` again. The a11y factory already passes text through files like this (`evidence/reproduction-check.txt`).

## Limits

- Every agent stage has a `timeout`, and so does every script stage. Starting values, to adjust after the first real run (the a11y Reproduce stage uses 45m): Prepare 20m, Debug 60m, Verify 30m, Self-review 30m, Design review 20m, QA 60m, Open PR 5m, Cleanup 10m.
- `maxAttempts`: Debug 3, Verify 8, Self-review 4. Design review uses the engine default of 3. It is not allowed on human stages.
- The attempt count is runs of one stage since a person last decided for the ticket. It does not reset when the ticket goes back to Debug. Approve PR and Needs you are people, so they reset it. QA is a script, so it does not.
- Between two person decisions, Debug can send the ticket round the loop at most 3 times. Each pass runs Verify once after Debug, plus once after each Self-review fix. Self-review's 4 caps the second kind of run across all passes. So Verify runs at most 3 + 4 = 7 times, and its 8 never binds. Design review runs once per pass, so the default 3 matches Debug.
- `onError` for every agent stage is Needs you. This backs up the skill's "three failed fixes, stop" rule.

## Where each piece lives

| Piece | Home |
|---|---|
| The debugging method | the existing skill, unchanged |
| Outcomes, the question, answer and feedback files, committing | wrapper skill `debug-handoff` |
| Stage order, limits, who decides | `stations.json` |
| Checks that must not depend on the agent | scripts: `verify.sh`, `open-pr.sh`, `cleanup.sh` |
| Setup of the real-product run | `prepare.sh` |

Reuse before building, decided now:
- `agent.sh` and `run-qa.sh` are shared scripts. They are generic: `agent.sh` reads each stage's `allowedTools` from `settings` and loads the `plugin` folder next to the config, and `run-qa.sh` maps QA's verdict to an outcome. The `stations-dev` plan (`use-cases/stations-dev/docs/plan-dev-flow.md`) moves `agent.sh` to one shared home in its own pull request first, and makes it pass `--model` and `--effort` from a stage's `settings`. It writes `run-qa.sh` in that same home. This use case's `stations.json` points at that home.
- `prepare.sh` and `check-reproduction.sh` are read as examples, and `prepare.sh` and `verify.sh` are new files. Each holds knowledge that differs: Prepare writes `ticket.md`, and Verify checks two commits. If a step finds a rule that is the same, move it into a shared file in that step, not a copy.
- Do not use the a11y `reproduce` skill: it is accessibility-specific.

## Steps

Each step is one commit and starts with a failing test, as `AGENTS.md` requires. Each ends with something you can run.

0. **Go or no-go check, by hand.** Run `claude -p` with `--plugin-dir` set to a plugin folder, and check that `systematic-debugging` from `~/.claude/skills` is found. If it is not, stop and change how the skill is loaded before any other step.
1. **Flow test.** `tests/flow.test.sh` runs the factory through `stations dispatch` with a fake agent command, like step 1 of `a11y-bug-fix/docs/plan-fewer-stages.md`. First case: Debug with outcome `cannot-reproduce` lands in Needs you.
2. **Happy path with fakes.** Fake outcomes carry a ticket from Prepare to Done. Every stage and transition above exists in `stations.json`.
3. **Verify script.** Tests first: a three-commit branch (test, fix, later fix) uses the `test:` commit and `HEAD`, and a branch with no or two `test:` commits gives `invalid-test`. A test that passes without the fix gives `test-passes-without-fix`. A test that fails on an assertion, with the fix making the full suite pass, gives `confirmed`. A test that breaks before running gives `invalid-test`. A full suite that fails with the fix gives `suite-fails`. Each non-`confirmed` outcome writes `evidence/feedback-verify.md`.
4. **Wrapper skill and the feedback files.** Tests: the wrapper `SKILL.md` names `question.md`, `answer.md`, `feedback-*.md`, `feedback-done/` and each outcome word. A fake agent checks that the files exist and that a second pass sees only new feedback. Whether Claude really reads them can only be checked in step 8.
5. **Loops and limits.** Test that Verify, with its limit of 8, is never the stage that trips first in the longest loop, that the fourth Debug run in a row goes to Needs you, that `architectural-problem` goes to Needs you, that a ticket looping Self-review and Verify stops at Self-review's limit, that each Needs you outcome reaches the right stage, and that `abandon` ends in Done.
6. **Design review reading list.** Test that the folder it reads has no author notes.
7. **Open PR and Cleanup scripts**, with a fake `gh`. The first real run happens only after the person approves.
8. **First real run** on a closed, already-fixed ticket such as #10166.

## Open items

- **QA.** `/mdegen:qa` needs a committed branch and refuses sessions that have seen the code, so `run-qa.sh` starts it in a fresh session. It needs the server-side prerelease flag in its test profile for flagged features. Decide who grants the flag, and whether the persistent QA profile can have it set ahead of time.
- **Cleanup.** No call exists yet to delete the dev test records. Find the walnut delete call before step 7.
- **Free-text answers.** The engine cannot carry them today, and no slice covers it. The file approach is a workaround. Slice 12e (`stations decide`) may be the right home later.
- **Secrets.** The dev bearer token comes from `pnpm dlx @deque/axe-auth@next token --server https://axe.dequelabs.com`. It must never reach a log, a prompt or an evidence file.
- **Design review independence.** "Not told the conclusion" holds only if the folder it reads has no author notes (step 6).
- **Where this lives.** Like `a11y-bug-fix`, it starts in this repo's `use-cases/`. It moves out when the engine first has a teammate installing it.
