# Architecture and limitations

The [Go module](../active-goference/) separates the POMDP model, belief updates,
inference scores, policy selection, and presentation of run results.

| Package | Role |
| --- | --- |
| [Core](api/core.md) | State, action, and observation labels, transition and observation tables, agent interfaces |
| [Belief](api/belief.md) | Discrete updates and separate Gaussian and Dirichlet utilities |
| [Inference](api/inference.md) | Variational and expected free-energy scores |
| [Planning](api/planning.md) | Greedy rollout and separate softmax selection |
| [Utilities](api/utils.md) | Logging, text reports, and PNG visualizations |

The CLI uses the most probable observation for the predicted belief and applied action.
The standalone examples exercise the discrete model in simulation. The
[CLI guide](guides/cli.md) explains how to label each scenario's model spaces.
Model setters validate probability bounds. Expected free energy weights
conditional observation entropies by the current belief. Policy keys preserve
full-precision beliefs and logging initializes explicitly.
The [TODO](TODO.md) records the completed remediation history.
