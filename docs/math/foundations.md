# Mathematical foundations

The discrete updater weights the supplied prior by the observation likelihood
for each state, then normalizes. The planner propagates beliefs separately
through the transition table. See [belief updates](../api/belief.md) for the
fallbacks in the current code.

The implemented variational free-energy score subtracts an expected log
likelihood from a KL divergence against the model prior. The expected
free-energy score adds the expected conditional observation entropy to a
policy KL term. For current state probabilities $q_i$ and selected action $a$,
the entropy term in nats is

$$
\sum_i q_i H(p_i), \qquad H(p_i) = -\sum_{o:p_i(o)>0} p_i(o)\ln p_i(o).
$$

Here $p_i$ is the observation row for state $i$ and action $a$, divided by
its sum. Rows with zero mass contribute zero. A deterministic observation in
each state has zero conditional entropy even when the outcomes differ across
states. The policy KL term compares the transition-predicted belief with the
uniform model prior. Neither term uses rewards or preferences.
[Inference details](../api/inference.md) describe the inputs to
these functions. The [implementation note](../manuscript/README.md) gives the
literature context and a dated plot.
