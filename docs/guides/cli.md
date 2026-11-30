# CLI guide

From `active-goference/`, list the flags or check CLI argument handling
and reporting. Use the [standalone examples](../examples/README.md) to
run the scenario models with their own labels.

```bash
go run ./cmd -h
go run ./cmd -example basic -steps 5 -session basic_demo
go run ./cmd -example navigation -steps 5 -session nav_demo
go run ./cmd -example exploration -steps 5 -session explore_demo
```

`-example` selects the supplied model, `-steps` controls loop length, and
`-session` labels the report. The CLI uses shared, timestamped output directories.
Use separate working directories to isolate concurrent runs.

Each supplied CLI model has two states, two actions, and two observations.
Use two comma-separated names with `-states`, `-actions`, or `-observations`
to relabel its existing table rows. The order of the names determines the
mapping. The CLI trims surrounding spaces. The compiled binary returns status 2
for empty or duplicate names or unsupported list lengths.

```bash
go run ./cmd -example basic -states left,right -actions observe,move -observations low,high -steps 5 -session custom_demo
```

Use `core.NewPOMDP` and supply the model tables explicitly when working with
other state, action, or observation counts in Go. The three-state CLI
example remains covered by the [open work list](../TODO.md).

Runs write logs, step traces, text visualizations, and a report under `output/`
relative to the module working directory. See the [examples guide](../examples/README.md)
for the separate PNG-producing demos.
