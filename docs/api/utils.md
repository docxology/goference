# Logging and visualization

[`pkg/utils`](../../active-goference/pkg/utils/) provides log streams,
elapsed-time logging, text traces, summaries, and chart and PNG helpers.
Importing the package does not create output directories or files. Call
`NewLogger` or `NewLoggerAt` explicitly and handle the returned error; log
files are written under `output/logs/` or the supplied directory. The
`Output` manager creates output directories only when a save method runs.
`VisualizeBelief` renders missing belief components and all-zero beliefs with
empty bars instead of producing NaN or indexing past the belief slice.
Run examples from a writable checkout or a disposable working directory.

See [CLI outputs](../guides/cli.md) and [example artifacts](../examples/README.md).
