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

`-example` selects the supplied model, `-steps` accepts a nonnegative loop length, and
`-session` labels the report. The CLI uses shared, timestamped output directories.
Use separate working directories to isolate concurrent runs.

The `basic` scenario accepts two or three states. The `navigation` and
`exploration` scenarios accept two states. All three accept two actions and two
observations. Pass comma-separated names with `-states`, `-actions`, and
`-observations` to label the model in that order. The CLI trims surrounding
spaces. The compiled binary returns status 2 for empty or duplicate names or
unsupported list lengths.

```bash
go run ./cmd -example basic -states left,right -actions observe,move -observations low,high -steps 5 -session custom_demo
go run ./cmd -example basic -states left,right,centre -actions a1,a2 -observations o1,o2 -steps 1
```

The three-state basic example gives each state and action a transition over all
three states, a distribution over both observations, and a reward. The third
state can be reached from either of the first two states and can transition
back to either. The example reports all three labels in `pomdp_config`.
For other state, action, or observation counts, use `core.NewPOMDP` and supply
the model tables explicitly in Go.

The runner calls `Act` without a previous action on each step. The built-in
models specify observation rows for the named actions, so the belief updater
uses unit likelihood and leaves the normalized belief unchanged. The standalone
basic and comprehensive demos carry the previous action into `ActWithAction`.

Runs write logs, step traces, text visualizations, and a report under `output/`
relative to the module working directory. See the [examples guide](../examples/README.md)
for the separate PNG-producing demos.
