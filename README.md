# factory-stations

A small engine for factories made of stages. Each stage has its own name,
skills and rules. A ticket moves from stage to stage, and a human stage asks for
a person when something goes wrong.

The engine knows nothing about what a stage does. A factory is a stage list in a
config file, plus the skills and scripts its stages run.

Status: just started. See [docs/tasks.md](docs/tasks.md) for the first slices.
