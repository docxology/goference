# Maintaining the Goference how-to guides

Run native build, test, and CLI commands from [the Go module](../../active-goference/).
Check flags against [the CLI source](../../active-goference/cmd/main.go), and
use a disposable checkout for commands that write logs or results.

When updating [setup](setup.md), record the Go version, source revision, and
checks that ran. Use [go.mod](../../active-goference/go.mod) for the minimum
Go version and [go.sum](../../active-goference/go.sum) for dependency checksums.

For [rendering](rendering.md), use the documented Template pin and figure
registry. Verify both reader outputs with Stage 04 and check current provenance.
Follow the [manuscript maintainer guide](../manuscript/AGENTS.md) for render inputs.
