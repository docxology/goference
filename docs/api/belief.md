# Belief representations

[`pkg/belief`](../../active-goference/pkg/belief/) exposes:

- `CategoricalBelief` with `Normalize`, likelihood-vector `Update`,
  `GetProbability`, and entropy in bits. `Update` leaves the belief unchanged
  when the likelihood vector has the wrong length.
- `GaussianBelief` with mean and diagonal variance, a componentwise update,
  and differential entropy in bits. Use positive variances and observation
  noise. An observation vector of the wrong dimension leaves the belief
  unchanged.
- `DirichletBelief` with concentration counts, count updates, sampling, and
  mean. Supply positive concentrations. Count updates ignore observations
  outside the configured index range. The type exposes sampling and mean
  without an entropy method.

`NewBeliefUpdater` supplies the discrete updater used by the agent.
`UpdateBelief` accepts the prior, observation, previous action, and POMDP.
It copies the prior, multiplies by each state's likelihood for the supplied
observation and action, then normalizes. With no observation row for the action
it uses a unit likelihood for that state. A missing observation in an existing
row has zero likelihood. For a moving state, call the planner's
`PredictNextBelief` on the previous posterior and applied action before
conditioning on the next observation. Planning a policy only propagates its
own rollout. Supply prior weights in the model's state order and a prior of the
same length. Both discrete normalizers divide only when the sum is positive.
All-zero weights stay zero. Supply finite nonnegative inputs and handle
degenerate results before interpreting them as a distribution.
