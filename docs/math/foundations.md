# Mathematical foundations

The discrete updater weights the supplied prior by the observation likelihood
for each state, then normalizes. The planner propagates beliefs separately
through the transition table. See [belief updates](../api/belief.md) for the
fallbacks in the current code.

The implemented variational free-energy score subtracts an expected log
likelihood from a KL divergence against the model prior. The expected
free-energy score adds an observation-entropy term to a policy KL term. The entropy term weights each state's observation row by the current
belief, normalizes the resulting observation mixture, and then computes its
entropy. The policy KL term compares the transition-predicted belief with the
model prior. [Inference details](../api/inference.md) describe the inputs to
these functions. The [implementation note](../manuscript/README.md) gives the
literature context and a dated plot.
