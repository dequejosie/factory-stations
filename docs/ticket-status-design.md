# Showing ticket status

Status: design, not built. Slices 12a-12e at the bottom.

## The idea

The engine works out status and publishes it as one JSON document, the **status snapshot**. Every screen is a small **adapter** that reads the snapshot and draws it. The engine never draws anything.

```
board + history file + event log + lock  -->  status.Snapshot()  -->  stations status --json
                                                                          |
                          terminal text <-- Herdr pane <-- localhost dashboard <-- later: Slack, GitHub
```

Principles: 1 (a screen can be replaced without touching the engine), 2 (status is worked out in one place, never again inside an adapter), 3 (the engine does not know about screens), 4 (pull first; a push hook can be added later).

## Three levels of status

### 1. Ticket status (one badge per ticket)

Five values. Each ticket has exactly one.

| Status | Means | How the engine knows |
|---|---|---|
| `queued` | In a stage that runs by itself, waiting for the next dispatch | Column of an `agent` or `script` stage, not running |
| `running` | A stage command is running now | Event log has `started` with no `finished` yet, and the lock is held |
| `waiting` | A person must act | Column of a `human` stage, no outcome set |
| `stuck` | The engine cannot move it and a person must look | No matching transition and no `onError`, attempt limit reached with no `onError` (slice 6c), or a column no stage uses |
| `done` | Finished | Column of a `done` stage |

Every status carries a `reason`, one short sentence. `waiting` and `stuck` always have one, taken from the stage result's `reason`.

An error is not a sixth status. It sends the ticket to the `onError` stage, which is normally a `human` stage, so the ticket shows `waiting` with the error as the reason.

### 2. Stage trail (the pipeline in your screenshots)

For one ticket, every stage in config order, each with:

| Field | Values |
|---|---|
| `state` | `pending`, `running`, `passed`, `failed`, `escalated`, `timed-out`, `skipped`, `waiting` |
| `round` and `maxAttempts` | "Round 3/3". Needs slice 6c |
| `duration` | From the event log |
| `by` | Who decided, for a `human` stage |

`escalated` means the stage's error went to `onError`. `skipped` means a transition jumped over the stage.

Below the trail, the **attempt history**: one row per run with stage, round, outcome, time and duration. It is the event log from slice 6b, newest first.

### 3. Factory status (the header)

| Field | Source |
|---|---|
| `running` or `paused` | the lock and a pause flag |
| Last dispatch time | the history file |
| Spend today and limit | slice 9b. Until then, the sum of stage `cost` |
| Lanes busy | slice 9a |
| `configChanged` warning | slice 6b fingerprint |

## What the engine must not put in the snapshot

The snapshot has no "PR", "gate" or "spec check" field, because those are one use case's words. A stage result already has `links` and `cost`. The snapshot passes each stage's links through as `{label, url}` and an adapter picks the ones it wants. A use case's own cards are an adapter's job.

## The snapshot, in short

```json
{
  "version": 1,
  "generatedAt": "2026-12-02T19:30:00Z",
  "factory": { "state": "running", "configChanged": false },
  "tickets": [
    {
      "id": "owner/repo#1232", "title": "…", "url": "…",
      "status": "waiting", "reason": "all PRs merged, 11 mismatches found",
      "stage": "review", "costUsd": 1.42, "startedAt": "…",
      "links": [ { "label": "PR #1236", "url": "…" } ],
      "trail": [ { "stage": "draft", "state": "passed", "round": 1, "durationSec": 480 } ],
      "history": [ { "at": "…", "stage": "draft", "round": 1, "outcome": "succeeded", "durationSec": 480 } ]
    }
  ]
}
```

`version` is the only promise to adapters. A change that removes or renames a field raises it. New fields do not.

## Actions: the engine is the only writer

An adapter never writes to the board. To act, it runs an engine command, and the engine checks the request, takes the lock and writes.

`stations decide <config> <board> <ticket> <outcome> [--by <name>]` does what a person does today by editing the board: it sets the outcome of a ticket in a human stage. The engine refuses when:
- the ticket is not in a human stage,
- the outcome matches none of that stage's transitions,
- another dispatch holds the lock.

`decide` writes the outcome where a person would. On the GitHub board that is the project's Outcome field, so the next dispatch reads it exactly as it reads a typed one. This needs a new `Board.SetOutcome(ticketID, outcome)`, with a file version and a GitHub version. There is still one path for outcomes.

Each ticket in the snapshot lists the `actions` allowed now, so an adapter draws buttons without knowing any rules:

```json
"actions": [ { "outcome": "approved", "label": "approved" }, { "outcome": "retry", "label": "retry" } ]
```

Only `waiting` tickets have actions. The `by` name goes in the event log, so the trail can show "approved by @name".

## Adapters

| Adapter | Lives in | Reads |
|---|---|---|
| `stations status` (terminal text) | this repo, `cmd/stations` | `status.Snapshot` directly |
| Herdr pane | its own folder, outside `internal/` | `stations status --json` |
| Your localhost dashboard | the dashboard's repo | `stations status --json`, mapped to its tab format |
| Slack, GitHub Project field, CI summary | later | same JSON |

An adapter calls the command and parses JSON. It imports no engine code. That keeps the engine free to change inside, and it works from any language.

**Pull first, push later.** Pull is `stations status --json`, run by a screen that polls. Push would be a `sinks` list in the config: commands that receive the snapshot on stdin after each dispatch, like `sources` in reverse. Do not build push until an adapter needs it. The pull command already serves a Herdr pane and a dashboard.

## Slices

Each one ends with something you can run. Each starts with a failing test.

| Slice | What | Needs |
|---|---|---|
| 12a | `stations status <config> <board>` prints one line per ticket with its status and reason, for the five ticket statuses. Built from the board, the history file and the lock | nothing new |
| 12b | Stage trail and attempt history in `status`. `started` and `finished` events let `running` be exact | slice 6b |
| 12c | `--json` with `version: 1`. A test pins the field names, so an accidental rename fails | 12a |
| 12d | First adapter: a Herdr pane showing tickets, trail and history. Lives outside `internal/` and only calls `--json` | 12c |
| 12e | `stations decide`, and `actions` in the snapshot. Then the pane gets buttons that run the command | 12c, 12b for `by` |

Then, when the engine has them: round `n/max` (6c), spend and lanes (9a, 9b).

## Decide before building

- Should the stage trail show stages a ticket will probably never reach (for example the `onError` stage)? Suggestion: show only stages on the main path, plus any stage the ticket actually visited.
- Where does the `paused` flag live? Suggestion: a file next to the lock, `<base>.paused`, because it is the smallest thing that works on one computer. The board can hold it later for CI.
