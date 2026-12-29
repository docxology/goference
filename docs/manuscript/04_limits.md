# Limits {#sec:limits}

The CLI uses fixed scenario tables with configurable labels. It selects the
most probable observation under the predicted belief and the applied action.
Ties follow the supplied observation order. The standalone navigation and
exploration demos sample observations from a simulated hidden state. After
each action they propagate both the hidden state and the belief. Reaching a
particular state in a simulation does not establish goal-directed behavior.

The simplified expected free-energy score combines expected conditional
observation entropy with a KL term against a uniform prior. It excludes
rewards and preferences. Observation rows with zero mass contribute zero
entropy. Policy prediction sums the available transition entries without
renormalizing the result.
Model setters reject probabilities outside [0, 1], NaN, and infinities, but
they do not require an incrementally built row to sum to one. Policy lookup
uses full-precision belief keys. These boundaries matter when comparing the
demo outputs with an independently specified active-inference model.
