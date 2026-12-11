# Plan: fewer stages, more work inside one agent session

Goal: go from 7 stages to 5, with no engine change. A ticket then needs 2 dispatch passes before a person sees it, not 3.

| Stage | Kind | Change |
|---|---|---|
| Reproduce | agent | Becomes the first stage. It installs dependencies, checks its own test before it reports, and hands the regression search to a subagent. |
| Check reproduction | script | No change. It stays the check the agent cannot skip. |
| Confirm | human | Also takes `needs-screen-reader` tickets. One person records VoiceOver and approves. |
| Needs you | human | No change. |
| Reproduced | done | No change. |

Prepare and Run VoiceOver stop being stages.

## Before starting

Commit or stash your own edits in this folder. Every step edits `stations.json`, `prepare.sh`, `agent.sh`, their tests or the skill.

## Steps

Each step is one commit. Each one starts with a failing test, as AGENTS.md requires. Each one ends with something you can run. The factory works after every commit, as long as the board is fixed after steps 2 and 4 (see "Fix the board" below).

### 1. A test that runs the factory through the engine

No test today runs this factory through `stations dispatch`. `validate.test.sh` only validates the config. Steps 2 and 3 change how tickets move, so they need a test that watches a ticket move.

- Add `tests/flow.test.sh`. It copies `stations.json` to a temporary folder, with the `scripts/` folder next to it.
- It uses `jq` to change three things in the copy:
  - `agentCommand` becomes a fake script. It writes the outcome given in `FAKE_OUTCOME` and records that it ran.
  - `reposDir` points at a temporary folder holding a clone named `axe-extension`. The clone needs an `origin` it can fetch from and `origin/HEAD` set. Adapt `new_ticket` from `check-reproduction.test.sh`.
  - `workRoot` points at a separate empty temporary folder.
- It writes a board file with one ticket, such as `owner/repo#1`, and runs one `stations dispatch` pass. Then it reads the ticket's column from the board file.
- It needs the git identity variables, `jq`, and the binary in `STATIONS`, like `validate.test.sh`.
- First case, which already passes today: a ticket in Reproduce with outcome `not-reproduced` lands in Needs you. It proves the test itself works.
- Commit: `test: run the a11y factory through dispatch with a fake agent`.

### 2. Merge Run VoiceOver into Confirm

- Failing test first, in `flow.test.sh`: a ticket in Reproduce with outcome `needs-screen-reader` lands in Confirm after one pass. Today it lands in Run VoiceOver.
- In `stations.json`, send `needs-screen-reader` to `confirm`, and delete the `run-voiceover` stage.
- Confirm's `changes-requested` already covers what Run VoiceOver's `retry` did.
- Principle 3: both stages had one purpose, a person judging the reproduction. Principle 4: adding the stage back is a small config edit.
- Before the next real dispatch, fix the board for Run VoiceOver tickets.
- Commit: `feat: let Confirm take screen-reader tickets, and drop Run VoiceOver`.

### 3. The agent learns where the factory's scripts are

Permission rules match the command text exactly, so a variable in a command is not expanded before matching. The engine's prompt does not say where the config folder is. The agent could look the folder up, but a path written in the prompt is more reliable.

- Failing tests first, in `agent.test.sh`:
  - The prompt that reaches `claude` ends with a line that names the scripts folder: `$STATIONS_CONFIG_DIR/scripts`, expanded. The fake `claude` writes one argument per line, so a two-line prompt spans two lines of its file. Have the fake save the prompt to its own file and check that file.
  - The allow rule `Bash($STATIONS_CONFIG_DIR/scripts/prepare.sh:*)` reaches `claude` with the real path.
- `agent.sh` does both.
  - The engine's prompt ends with no newline, so `agent.sh` adds one before its own line.
  - The path goes in by a plain text replace, never `eval`. A jq `gsub` would treat `$` as a regex symbol.
- The `run` lines in `stations.json` already write paths this way, so the config keeps one style and never names a machine path (principle 1).
- Nothing uses this yet, so the factory works as before.
- Commit: `feat: tell the agent where the factory's scripts are, and expand that path in its allowed tools`.

### 4. Drop the Prepare stage. Reproduce installs dependencies itself

This is one commit. If `prepare.sh` stopped writing a result while the Prepare stage still ran it, every ticket would go to Needs you, because a script stage that writes no result fails.

- Failing tests first:
  - In `prepare.test.sh`: with a folder argument, it installs only in that folder. With no argument, it installs in every `STATIONS_REPO_PATH_*` checkout, as today. It never writes `STATIONS_RESULT_FILE`. The agent session has that variable too, so writing it would set the agent's result too early. The existing check "no succeeded result after a good install" turns into its opposite.
  - In `flow.test.sh`: a ticket in the column of the first stage (read from `.stages[0].column`) reaches the agent in one pass. Today Prepare runs first, so the fake agent does not run.
- In `stations.json`:
  - Delete the `prepare` stage, so Reproduce is first.
  - Add `Bash($STATIONS_CONFIG_DIR/scripts/prepare.sh:*)` to Reproduce's `allowedTools`.
  - Raise Reproduce's `timeout` from 30m to 45m. It now includes the installs, and Prepare had 15m of its own. A timeout stops the whole session and sends the ticket to Needs you.
- In the skill:
  - Step 1: run `prepare.sh <path>` before anything else, for each repo path the prompt lists. Pass the paths, because no doc says the agent's shell sees the `STATIONS_REPO_PATH_*` variables. Report a failed install as `unclear`, with the error.
  - Step 6: run `prepare.sh <folder>` on the older-code copy. Remove the prose that describes the install. The install rules then live in one file (principle 2).
- Principle 3 covers components, not board stages: `prepare.sh` stays one script with its own test.
- Before the next real dispatch, fix the board for Prepare tickets.
- Commit: `feat: drop the Prepare stage; Reproduce installs dependencies itself`.

### 5. Reproduce checks its own test before it reports

This has no new script. The skill's step 5 already says to run the test and read the failure. Make the last check explicit before step 7:

- Run the command on your `Run:` line once more, exactly as written, from the repo root. It must fail on an assertion.
- `git log --oneline origin/HEAD..HEAD` must show exactly one `test(repro):` commit.
- `git diff --name-only origin/HEAD...HEAD` must list test files only. Use three dots. Each new ticket folder fetches, so `origin/HEAD` may have moved on. Three dots compare from where the branch started, as `check-reproduction.sh` does.

Check reproduction still runs afterwards and decides. This step only lowers how often it sends a ticket back. No automated test covers skill text, so step 7's hand check covers it.

Commit: `feat: have Reproduce check its own test before it reports`.

### 6. The regression search becomes one worker subagent

**6a. A hand test first.** The docs do not settle all of these, so try them in one short headless run before building on them:
- A plugin agent at `plugin/agents/regression-search.md` loads through `--plugin-dir`, as `a11y-bug-fix:regression-search`.
- Under `claude -p` with `--allowedTools`, the subagent may run `git`, the package manager and `prepare.sh`. A call that needs approval is denied in `-p` mode, so test each one.
- The subagent's shell sees the `STATIONS_*` variables.

If any of these fails, stop here. The regression search stays inside the main session, as today.

**6b. Build it.**
- Move the skill's step 6 into `plugin/agents/regression-search.md`.
  - Its input: the test file, the lines that cause the bug, the ticket branch, and the scripts folder from the prompt.
  - Its output: one `Regression:` line in the form that step 7 already sets.
  - Its `tools` list holds only what the search needs. Plugin agents ignore `permissionMode`, `hooks` and `mcpServers`, so don't set them.
- The skill's step 6 becomes three things: run it only after step 5's check passes, start the subagent, and copy its line into the reason.
- Add `Agent` to Reproduce's `allowedTools`.
- This keeps the install, blame and bisect output out of the main session. The subagents page says to use one when "the work is self-contained and can return a summary" (principle 3).
- Commit: `feat: hand the regression search to a subagent`.

### Fix the board (after steps 2 and 4)

Do this before the next real dispatch. Until then, the real board must not be dispatched.

- Every move writes the stage name on the ticket. A ticket still marked with a removed stage stops with "no stage is named". A new ticket put in a removed column stops with "no stage uses column".
- After step 2, move Run VoiceOver tickets to Confirm. After step 4, move Prepare tickets to Reproduce. Set both the column and the stage name.
- Run `stations dispatch --accept-config` once, because the config's fingerprint (its hash) changed. It is needed only when the history already has counts.
- On a GitHub board, delete the old column by hand. `stations init` never removes columns.

### 7. Docs and hand check

- README: update the "Built so far" line and the stage list. Also fix the claim that the rest of the flow is planned in `docs/tasks.md`. tasks.md has no plan for this factory.
- Hand check: run one real issue on a file board, and confirm each point below.
  - The install runs inside Reproduce.
  - The agent reruns its own test before it reports.
  - The subagent returns its line.
  - The ticket reaches Confirm in 2 passes.
  - The event log shows the moves.
  - Note the run time against the 45m `timeout`.
- Commit: `docs: describe the five-stage a11y flow`.

## Order with slice 6d

Do steps 2 and 4 before the planned follow-up that moves this config onto the team's shared columns, with `factory` and `intakeColumn`. They are the plan's only stage changes, so fewer stages are left to map onto those columns.

## Not in this plan

- A self-check mode in `check-reproduction.sh` that the agent runs. Add it if the event log shows Check reproduction often sends tickets back to Reproduce (principle 4). It would need a decision on where the agent finds `testCommand`.
- The skill's commit template still writes `pnpm run test:file`, so the test command lives in the skill and in `stations.json`. That is true today too. Fix it together with the self-check.
- Running checks inside `agent.sh` after Claude exits. That would hide the retry count and the log from the engine.
- Splitting one ticket across stages that run at the same time. The engine cannot do that yet.
- A turn limit for the agent. Add one through `settings` only if the hand check shows long sessions.
