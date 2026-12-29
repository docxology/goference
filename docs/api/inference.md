# Inference engine

[`pkg/inference`](../../active-goference/pkg/inference/) supplies
`NewInferenceEngine(tolerance, maxIter)`. Its score methods compute:

- `ComputeVariationalFreeEnergy(pomdp, belief, policy)` from the belief's KL
  divergence against the prior and an expected log-likelihood term.
- `ComputeExpectedFreeEnergy(pomdp, belief, policy)` from expected conditional
  observation entropy and a policy KL term.
- `MinimizeFreeEnergy(pomdp, belief)` by scoring candidate single-action
  policies using the sum of VFE and EFE.

The model prior gives equal weight to each state. For the action selected at
the current belief, `ComputeExpectedEntropy` normalizes each nonempty observation
row, computes its entropy and weights it by that state's current probability.
An absent action or a row with no probability mass contributes zero.
The policy KL term compares the transition-predicted belief
with the prior. The variational score, expected score, and KL helper use
natural logarithms. The constructor stores the tolerance and iteration limit.
`MinimizeFreeEnergy` performs one pass over the actions. See the
[mathematical foundations](../math/foundations.md) for the score definitions.
