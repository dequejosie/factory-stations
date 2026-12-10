# a11y-bug-fix

A factory that takes one axe-extension accessibility issue from a GitHub issue to a merged pull request.
It runs on the engine in this repo, through `stations.json` only.

Built so far: Prepare, Reproduce and Confirm. The rest of the flow is planned in `docs/tasks.md`.

## Parts

- `stations.json`: the stage list.
- `scripts/`: the stage commands. `agent.sh` is the one agent command and takes each stage's permissions from its `settings`.
- `plugin/`: the skills the agent stages use, loaded with `--plugin-dir`.
- `tests/`: shell tests. Run each one with `sh tests/<name>.test.sh`. `validate.test.sh` needs the `stations` binary, so set `STATIONS` if it is not on the PATH.

## Run it

```
stations dispatch --dry-run stations.json <board-file>
stations dispatch stations.json <board-file>
```

A ticket's id is `owner/repo#number`, for example `dequelabs/axe-extension#10410`.
