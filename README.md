# factory-stations

A small engine for factories made of stages. Each stage has its own name,
skills and rules. A ticket moves from stage to stage, and a human stage asks for
a person when something goes wrong.

The engine knows nothing about what a stage does. A factory is a stage list in a
config file, plus the skills and scripts its stages run.

Commands: `stations validate`, `graph`, `dispatch`, `status` and `init`. Run `stations`
with no arguments to see how to use them.

Build with `go build -o stations ./cmd/stations`. Test with `go test ./...`.

## Docs

- [AGENTS.md](AGENTS.md): rules and commands for anyone who changes this repo.
- [docs/design-principles.md](docs/design-principles.md): the principles every
  change is checked against.
- [docs/tasks.md](docs/tasks.md): the plan, slice by slice, with a table of what
  is done. It also holds the words we use, the layout and the config format.
- [docs/review-notes.md](docs/review-notes.md): known gaps and open questions.
- [docs/ticket-status-design.md](docs/ticket-status-design.md): the design for showing ticket status
  (slice 12; 12a is built).
