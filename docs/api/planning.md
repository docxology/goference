# Policy planner

[`pkg/planning`](../../active-goference/pkg/planning/) supplies
`NewPolicyPlanner(horizon, temperature, engine)`. `PlanPolicy` picks the
lowest-scoring action at each rollout step and propagates the belief through
that action's transition table. The rollout stores each choice at the current
rounded belief key. A later step at the same key can replace an earlier
choice. `PredictNextBelief` accumulates weighted transition entries. Missing
entries contribute zero and the result is returned without normalization.

The rollout keys each candidate policy by its current belief. The expected
free-energy scorer looks up the action at the uniform prior. A candidate
stored at a different rounded belief can therefore leave that lookup empty.

`SoftmaxActionSelection` offers a separate temperature-based draw. Use a
positive temperature and a nonempty action list. `SelectBestAction` keeps the
first action encountered when the lowest scores tie.
`HierarchicalPlanning` calls the same greedy planner repeatedly from the
supplied belief and merges the resulting mappings. `MergePolicies` gives
entries from its second argument precedence for shared keys.
Score interpretation follows the [inference engine's limits](inference.md).
