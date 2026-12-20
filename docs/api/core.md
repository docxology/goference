# Core model and agent

[`pkg/core`](../../active-goference/pkg/core/) defines `POMDP`, `Belief`,
and `Policy`. `NewPOMDP(states, actions, observations)` initializes the model.
Populate its tables with `AddTransition`, `AddObservationProb`, and
`AddReward`. Check each returned error. Model setters validate labels, and
callers own the bounds and normalization of the numeric probability rows.

`NewBelief` initializes a uniform distribution over the supplied states.
`Belief.Normalize` divides the weights when their sum is positive and
leaves zero-total weights in place.
`Policy.SetAction` and `GetAction` use keys rounded to three decimal places
per belief component, which can merge close beliefs. A later assignment to
the same rounded key replaces the earlier one. A missing policy key reads
as an empty action string.

`NewActiveInferenceAgent` accepts a model, a belief updater, an inference
engine, and a planner. `Act` passes an empty previous action to the updater.
Use `ActWithAction` when supplying the previous action. Both plan from the
updated belief, look up the policy action for it, and return the selected
action, updated belief, and policy.
