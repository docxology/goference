# Policy planner

[`pkg/planning`](../../active-goference/pkg/planning/) supplies
`NewPolicyPlanner(horizon, temperature, engine)`. `PlanPolicy` picks the
lowest-scoring action at each rollout step and propagates the belief through
that action's transition table. The rollout stores each choice at the current
exact belief key. A later step at the same belief can replace an earlier
choice. `PredictNextBelief` accumulates weighted transition entries. Missing
entries contribute zero and the result is returned without normalization.

The rollout keys each candidate policy by its current belief. The expected
free-energy scorer uses that current belief to weight conditional observation
entropies and to predict the next state distribution. `SoftmaxActionSelection` offers a separate
temperature-based draw. It shifts scores by the maximum before exponentiation,
so valid inputs produce finite probabilities that sum to one. A nonpositive or
non-finite temperature, or a non-finite score, falls back to deterministic
lowest-EFE selection; an empty action list returns the empty string.
`SelectBestAction` keeps the first action encountered when the lowest scores
tie. `HierarchicalPlanning` calls the same greedy planner repeatedly from the
supplied belief and merges the resulting mappings. `MergePolicies` gives
entries from its second argument precedence for shared keys. Score
interpretation follows the [inference engine](inference.md).
