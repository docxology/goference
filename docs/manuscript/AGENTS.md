# Agent guide for the Goference implementation note

Start with the [manuscript index](README.md) and the [parent docs guide](../AGENTS.md).
Preserve the numbered section order and the coupling between the [method](02_method.md),
[worked example](03_example.md), [limits](04_limits.md), and [bibliography](references.bib).

Keep claims tied to the discrete model described in the note and the standalone
toy simulation used for the plot. The [figure registry](figure_registry.json)
maps the archived plot to the manuscript label. Treat that plot as evidence from
one archived run and check implementation claims against the Go package and
tests in [the module](../../active-goference/).

Follow the [pinned render recipe](../guides/rendering.md) to stage the existing
plot and registry and build the PDF and HTML. Check Stage 04 and the rendered
provenance under `output/reports/`. Use the [setup guide](../guides/setup.md)
for the separate checks of the Go module.
