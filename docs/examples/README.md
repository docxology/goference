# Simulated examples

From the `active-goference/` module, invoke the standalone demo files individually:

```bash
go run examples/basic_example.go
go run examples/navigation_example.go
go run examples/exploration_example.go
go run comprehensive_demo.go
```

The basic demo illustrates belief updating with a small discrete state space.
The navigation demo advances a simulated hidden state with the selected action
and samples observations from that state. The exploration demo supplies a
different likelihood and reward table and tracks the states visited by its
simulated hidden state. The
[scoring limits](../math/foundations.md) apply to interpreting those runs.

All four demos write text under `output/`. The basic and comprehensive demos
also write PNGs under `output/png_simple/`. New runs use timestamped paths in
the module working directory. Use the [CLI scenarios](../guides/cli.md) when you
need configurable labels and scenario-specific dimensions.

The [retained basic plot](../../active-goference/output/png_simple/basic_belief_evolution_2025-09-22_08-39-19.png)
and [dated step traces](../../active-goference/output/traces/) record earlier
simulations. Observe the action and belief sequence in the traces, and treat
timings as local measurements.
