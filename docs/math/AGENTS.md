# Maintaining the mathematical notes

Check the implemented rules against the [belief updater](../../active-goference/pkg/belief/belief.go),
[inference engine](../../active-goference/pkg/inference/engine.go), and
[planner](../../active-goference/pkg/planning/planner.go). Keep the current
belief update, transition prediction, and policy scoring distinct.

State which belief and likelihoods a formula uses. Check normalization,
logarithm bases, and edge cases against the Go code and its
[numeric tests](../../active-goference/tests/). When discussing a full
active-inference formulation, cite the [implementation note](../manuscript/README.md)
and describe the current score limits documented in [foundations](foundations.md).
