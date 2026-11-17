# factory-stations

A small engine for factories made of stations. Each station is a stage with its
own name, skills and rules. A ticket moves from station to station, and a human
station asks for a person when something goes wrong.

The engine knows nothing about what a station does. A factory is a stage list
in a config file, plus the skills and scripts its stages run.

Status: just started. See [docs/tasks.md](docs/tasks.md) for the first slices.
