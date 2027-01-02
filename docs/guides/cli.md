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
Use separate working directories to isolate concurrent runs. The CLI accepts
only flags and exits with status 2 if given positional arguments.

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

The runner selects an initial action from the uniform belief. Each step
predicts a prior through the applied action and picks the observation with
the highest probability averaged over that prior. Ties follow the configured
observation order. `ActWithAction` conditions on the same applied action and
observation, then selects the next action. The log distinguishes the applied
action from the next selection. This CLI simulation is deterministic. The
standalone navigation and exploration demos sample a hidden state.

Runs write logs, step traces, text visualizations, and a report under `output/`
relative to the module working directory. If an artifact cannot be written, the
CLI attempts the remaining writes, reports incomplete output, and exits with
status 1. See the [examples guide](../examples/README.md) for the separate
PNG-producing demos.
