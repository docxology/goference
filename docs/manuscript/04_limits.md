# Limits {#sec:limits}

The CLI uses a simple observation-selection helper and hard-coded scenario
tables. Separate flags supply state, action, and observation labels within the
dimensions supported by each scenario. At every step the CLI calls the belief
updater with an empty previous action. The built-in tables have observation
rows for the named actions and leave the empty-action row absent. The updater
therefore uses its unit-likelihood fallback and preserves the normalized
belief. The standalone basic and comprehensive demos carry the previous action
into the belief update. The navigation and exploration demos also advance a
simulated hidden state and sample observations from it. Step traces record
each run's results.

The expected free-energy score takes the current belief and policy and
normalizes its predicted observation mixture before computing entropy. The
score remains a simplified active-inference model: it combines expected
observation entropy with a KL term against a uniform prior and does not include
reward or preference terms. Policy prediction accumulates only transition rows
that exist; missing rows contribute zero and the result is not renormalized.
Model setters reject probabilities outside [0, 1], NaN, and infinities, but
they do not require an incrementally built row to sum to one. Policy lookup
uses full-precision belief keys. These boundaries matter when comparing the
demo outputs with an independently specified active-inference model.
