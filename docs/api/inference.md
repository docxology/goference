# Inference engine

[`pkg/inference`](../../active-goference/pkg/inference/) supplies
`NewInferenceEngine(tolerance, maxIter)`. Its score methods compute:

- `ComputeVariationalFreeEnergy(pomdp, belief, policy)` from the belief's KL
  divergence against the prior and an expected log-likelihood term.
- `ComputeExpectedFreeEnergy(pomdp, policy)` from observation entropy and
  a policy KL term. It looks up the action at the uniform prior for both
  terms.
- `MinimizeFreeEnergy(pomdp, belief)` by scoring candidate single-action
  policies using the sum of VFE and EFE.

The constructor stores the tolerance and iteration limit. The current
`MinimizeFreeEnergy` performs one pass over the actions. The entropy helper
adds observation masses across states and uses those accumulated masses
directly with the natural logarithm. See the
[mathematical boundaries](../math/foundations.md) before interpreting the scores.
