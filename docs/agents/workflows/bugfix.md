# Bug fix

[Workflows](CONTEXT.md) · [Shared code-change rules](../development/workflow.md)

1. **Prove the cause.** Record a reproduction at the real behavior boundary, including
   expected and actual results. Use a probe or comparison that rules out a plausible competing
   cause; remove temporary probes. Record the evidence and proposed scope in the issue or work note.
   Stop before implementation if reproduction or cause is uncertain, or the maintainer hasn't
   accepted the evidence and scope.
2. **Fix and verify.** Turn the reproduction into a [red-to-green regression test](../development/workflow.md#test-first-implementation).
   Apply the [readability check](../development/workflow.md#readability-check), rerun the original
   reproduction and relevant checks, and [sync affected docs](docs-sync.md).
