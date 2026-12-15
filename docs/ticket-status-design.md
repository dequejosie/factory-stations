# Showing ticket status

Status: design. Slices 12a and 12c are built; the rest is not. Slices 12a-12g at the bottom.

## The idea

The engine works out status and publishes it as one JSON document, the **status snapshot**. Every screen is a small **adapter** that reads the snapshot and draws it. The engine never draws anything.

```
board + history file + event log + lock  -->  engine status  -->  internal/snapshot  -->  stations status --json
                                                                                              |
                                         orchestrator skill <-- Herdr pane <-- localhost dashboard <-- later: Slack, GitHub
```

Principles: 1 (a screen can be replaced without touching the engine), 2 (status is worked out in one place, never again inside an adapter), 3 (the engine does not know about screens), 4 (pull first; a push hook can be added later).

## Where the engine stops

The engine offers three commands to the outside: `dispatch`, `status` and `decide`. Each runs once and ends. An adapter builds everything else from them.

The engine never:
- runs `dispatch` again by itself, or waits between runs,
- opens a session, a terminal or a window,
- names an AI tool, a terminal app or a screen,
- decides what a person should do about a ticket.

Inside the engine, the work is split like this:
- The rules stay in `internal/engine`: how a ticket's stage is found, whether a stage will run, when the attempt limit is reached, and where an outcome sends a ticket. `status` and `decide` call the same functions as `Dispatch` and `Plan`. No rule is written a second time (principle 2).
- The JSON format lives in its own small package, `internal/snapshot`. It turns the engine's answer into JSON and knows no rules. It imports `engine`, and `engine` does not import it, like `historyfile` and `eventlog` (principle 3).
- Facts that other packages own are passed in. The ticket folder's path comes from `workdir`, through `cmd`, so `snapshot` does not import `workdir` (principle 3).
- `status` only reads. It takes no lock and writes nothing, like `dispatch --dry-run`. It asks `lockfile` whether the lock is held, through a new read-only function.
- `decide` writes only through the `Board` interface, under the lock, after the same check a dispatch would make (principle 1).

## Three levels of status

### 1. Ticket status (one badge per ticket)

Five values. Each ticket has exactly one. The test for each is: what would the next dispatch do with this ticket? The engine answers with the same code `Plan` uses.

| Ticket status | Means | How the engine knows |
|---|---|---|
| `queued` | The next dispatch runs or moves it | Its stage runs by itself and the attempt limit is not reached. Or the next dispatch would move it: a human stage with an outcome that a transition matches, or a limit reached on a stage with `onError` |
| `running` | A stage command is running now | The event log has `started` with no `finished` yet, and the lock is held. Needs slice 12b. Before 12b this status is never shown |
| `waiting` | A person must act | Its stage is a `human` stage, and no outcome is set |
| `stuck` | The next dispatch can neither run it nor move it | A human stage whose outcome matches no transition and has no `onError`; the attempt limit is reached and the stage has no `onError`; or the engine cannot find its stage (slice 6d): its stage name is unknown, or it has no stage and sits in a column that no stage uses or that several stages share |
| `done` | Finished | Its stage is a `done` stage |

An agent or script stage whose run matches no transition, and has no `onError`, stays where it is. The next dispatch runs it again, so it is `queued` until the attempt limit makes it `stuck`.

The engine finds a ticket's stage the way `Dispatch` does since slice 6d: the board's Stage field first, then the intake column, then a column only one stage uses. Status reads the stage, never the column alone. A finished ticket may still sit in a working column, so the column cannot say it is done.

With `factory` set in the config, status shows only this factory's tickets, the same ones `Dispatch` takes.

Every ticket status carries a `reason`, one short sentence, in the words the dry run uses. For example, `queued` says which stage runs next, and `stuck` names the unknown stage or the limit.

Today the engine drops the `reason` a stage writes in its result. So in slice 12a, a ticket that an error sent to a human stage shows only "waits for a person in <stage>". Slice 12b keeps the stage result's reason in the event log and adds the last one to the ticket's reason, for example "attempt limit reached".

An error is not a sixth ticket status. It sends the ticket to the `onError` stage, which is normally a `human` stage, so the ticket shows `waiting`.

### 2. Stage trail (slice 12b)

For one ticket, every stage in config order, each with:

| Field | Values |
|---|---|
| `state` | `pending`, `running`, `passed`, `failed`, `escalated`, `timed-out`, `skipped`, `waiting` |
| `round` and `maxAttempts` | "Round 3/3", from the attempt limit of slice 6c |
| `duration` | From the event log |
| `by` | Who decided, for a `human` stage |

`escalated` means the stage's error went to `onError`. `skipped` means a transition jumped over the stage.

Below the trail, the **attempt history**: one row per run with stage, round, outcome, time and duration. It is the event log, newest first.

### 3. Factory state (the header)

| Field | Source |
|---|---|
| `busy` or `idle` | `busy` while a dispatch holds the lock. `paused` is added if a pause flag is ever built |
| `configChanged` warning | slice 6b fingerprint |
| Last dispatch time | not built: dispatch saves no time today |
| Spend today and limit | slice 9b |
| Lanes busy | slice 9a |

The factory is `busy` or `idle`, never `running`, so `running` keeps one meaning: a ticket whose stage command runs now.

## What the engine must not put in the snapshot

The snapshot has no "PR", "gate" or "spec check" field, because those are one use case's words. A stage result has `links` and `cost`. When a later slice stores them, the snapshot passes each stage's links through as `{label, url}` and an adapter picks the ones it wants. A use case's own cards are an adapter's job.

## The snapshot, in short

What slices 12a-12e build:

```json
{
  "version": 1,
  "generatedAt": "2026-12-02T19:30:00Z",
  "factory": { "state": "busy", "configChanged": false },
  "tickets": [
    {
      "id": "owner/repo#1232",
      "status": "waiting", "reason": "waits for a person in Review",
      "stage": "review", "column": "In progress", "folder": "/Users/me/work/owner-repo-1232",
      "actions": [ { "outcome": "approved" }, { "outcome": "retry" } ]
    }
  ]
}
```

Slice 12b adds to each ticket:

```json
      "trail": [ { "stage": "draft", "state": "passed", "round": 1, "maxAttempts": 3, "durationSec": 480 } ],
      "history": [ { "at": "…", "stage": "draft", "round": 1, "outcome": "succeeded", "durationSec": 480 } ]
```

Not planned yet: `title` and `url` (the board does not carry them, see slice 8b), and `costUsd` and `links` (nothing stores them yet).

`stage` is the stage id. `folder` is the ticket folder. It is there only when the config has `repos`, the folder exists, and no other ticket gives the same folder name. Its path comes from the one function `workdir` uses to make and remove the folder.

A field with no value is left out, never written as an empty string. A ticket with no stage has no `stage`, and a ticket with no folder has no `folder`. An adapter reads a missing field as "none".

`version` is the only promise to adapters. A change that removes or renames a field raises it. New fields do not. `generatedAt` changes on every call, so an adapter that looks for changes leaves it out of the comparison.

## Actions: the engine is the only writer

An adapter never writes to the board. To act, it runs an engine command, and the engine checks the request, takes the lock and writes.

`stations decide [--wait <duration>] [--by <name>] <config> <board> <ticket> <outcome>` does what a person does today by editing the board: it sets the outcome of a ticket in a human stage. The engine refuses when:
- the ticket is not in a human stage,
- the ticket belongs to another factory (slice 6d),
- no transition of that stage matches the outcome. The engine checks this with the same function a dispatch uses, on a copy of the counts, as the dry run does,
- another dispatch holds the lock.

A dispatch holds the lock while every stage runs, which can take a long time. So without `--wait`, `decide` exits at once with its own exit code for "busy". With `--wait`, it tries the lock again every few seconds until the time is up. Waiting for a lock is `lockfile`'s job, not the engine's (principle 3).

`decide` writes the outcome where a person would, so the next dispatch reads it exactly as it reads a typed one. There is still one path for outcomes. This needs `Board.SetOutcome(ticketID, outcome) error`:
- The memory board's `SetOutcome`, used by tests today, gets the error return.
- The file board sets the ticket's `outcome` and saves the file.
- The GitHub board sets the project's Outcome field. `init` makes it a text field, but a person may have made it a single-select field, which a read accepts. So `SetOutcome` handles both, and refuses an outcome a single-select field has no option for.

Each `waiting` ticket in the snapshot lists its `actions`, so an adapter draws buttons without knowing any rules. An action is an outcome that the stage's transitions name as `outcome == '<word>'`. The condition language lists them, because it is the one place that reads conditions (principle 2). A transition that uses `!=`, or tests only counts, adds no action. `decide` still accepts any outcome a transition matches.

A `stuck` ticket has no actions, because `decide` works only in a human stage with a matching outcome. A person fixes a stuck ticket on the board or in the config.

The `by` name goes in the event log, so the trail can show "approved by @name".

## Adapters

| Adapter | Lives in | Uses |
|---|---|---|
| Orchestrator skill (`run-factory`) | this repo, `adapters/claude-code/run-factory/` | runs `stations dispatch` and `stations status --json`; helper sessions run `stations decide` |
| Herdr pane | this repo, `adapters/herdr/` | `stations status --json` and `stations decide` |
| Your localhost dashboard | the dashboard's repo | `stations status --json`, mapped to its tab format |
| Slack, GitHub Project field, CI summary | later | same JSON |

An adapter calls the command and parses JSON. It imports no engine code. That keeps the engine free to change inside, and it works from any language. The text that `stations status` prints without `--json` is the engine's own output, not an adapter.

### The orchestrator and the Herdr pane

Both are adapters. They do different jobs.

- The **orchestrator** is a running terminal. It is one Claude Code session that runs the `run-factory` skill. It runs `dispatch` again and again, writes a short report when something changes, and opens a helper session for each ticket that needs a person.
- The **Herdr pane** is the screen. It shows tickets, trails and history, and has buttons. It never runs `dispatch`.

Rules that keep them apart:
- Neither one works out a ticket status. Both read it from the snapshot (principle 2). "Needs a person" means ticket status `waiting` or `stuck`, nothing else.
- Repeating `dispatch` is a small script, `watch.sh`, not engine code (principle 3). It prints one line when the snapshot changes. The session wakes on each line.
- The prompt for a helper session is built by one script, `open-helper.sh <config> <board> <ticket>`. The orchestrator calls it, and a pane button calls the same script (principle 2).
- `open-helper.sh` keeps a small file of the ticket and stage pairs it opened a helper for. A ticket gets one helper per stage that needs a person, also after the orchestrator restarts.
- `open-helper.sh` opens the session through a **launcher**: a command named by `RUN_FACTORY_LAUNCHER` that takes `<folder> <session-name> <prompt>`. That is the shape of the launchers in `~/.claude/skills/kickoff/launchers/`, so any of them plugs in. With no launcher set, the script prints a `claude` command to paste. The repo holds no personal path (principles 1 and 4).

**Pull first, push later.** Pull is `stations status --json`, run by an adapter that polls. Push would be a `sinks` list in the config: commands that receive the snapshot on stdin after each dispatch, like `sources` in reverse. Do not build push until an adapter needs it.

## Slices

Each one ends with something you can run. Each starts with a failing test. Listed in build order. The details are in [tasks.md](tasks.md).

| Slice | What | Needs |
|---|---|---|
| 12a | `stations status <config> <board>` prints one line per ticket with its ticket status and reason. Built from the board, the history file and the lock, with the engine's own functions | 6d |
| 12c | `--json` with `version: 1`, including `column` and `folder`. A test pins the field names, so an accidental rename fails | 12a |
| 12f | The orchestrator skill, first version: `watch.sh` repeats `dispatch` and `status --json`, and the session reports what changed. `dispatch` gets its own exit codes for a held lock and a changed config | 12c |
| 12e | `stations decide`, `Board.SetOutcome` for every board, `by` in the event log, and `actions` in the snapshot | 12c |
| 12b | `started` and `finished` events, the stage result's reason in the event log, and the trail and attempt history in the snapshot | 12c |
| 12g | Helper sessions: `open-helper.sh`, and the orchestrator opens one for each ticket that needs a person | 12b, 12e, 12f |
| 12d | The Herdr pane: tickets, trail and history, buttons that run `decide`, and a button that calls `open-helper.sh` | 12b, 12e, 12g |

Then, when the engine has them: spend and lanes (9a, 9b).

## Decide before building

- Should the stage trail show stages a ticket will probably never reach (for example the `onError` stage)? Suggestion: show only stages on the main path, plus any stage the ticket actually visited.
- Where does the `paused` flag live? Suggestion: a file next to the lock, `<base>.paused`, because it is the smallest thing that works on one computer. The board can hold it later for CI.
