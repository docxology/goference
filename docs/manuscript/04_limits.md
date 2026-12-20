# Limits {#sec:limits}

The CLI uses a simple observation-selection helper and hard-coded scenario
tables. Separate flags supply state, action, and observation labels within the
dimensions supported by each scenario. At every step the CLI calls the belief
updater with an empty previous action. The built-in tables have observation
rows for the named actions and leave the empty-action row absent. The updater
therefore uses its unit-likelihood fallback and
preserves the normalized belief. The standalone basic and comprehensive demos
carry forward the previous action. Step traces record each run's results.

The expected free-energy interface receives a model and a policy without a
current-belief argument. The entropy helper uses a policy lookup at a uniform
belief and can aggregate observation masses without normalization. Model
setters check labels. Input probability bounds and row normalization remain
the caller's responsibility. The policy representation rounds belief keys
before lookup. These boundaries matter when comparing the demo outputs with
an independently specified active-inference model.
