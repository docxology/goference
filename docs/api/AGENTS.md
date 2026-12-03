# Maintaining the Go API reference

Start with the [package index](index.md) and the [parent docs guide](../AGENTS.md).
Check signatures and defaults against [the packages](../../active-goference/pkg/)
and behavior against [the package tests](../../active-goference/tests/).
Run `go doc ./pkg/core` from `active-goference/` to inspect the exported model and
agent types. Substitute the relevant package for other signatures.

Document probability row requirements, missing-observation fallbacks, and
working-directory side effects where callers need them. Cross-reference the
[mathematical foundations](../math/foundations.md) when describing score limits.
