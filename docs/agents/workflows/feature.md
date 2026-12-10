# Feature implementation

[Workflows](CONTEXT.md) · [Shared code-change rules](../development/workflow.md)

1. **Confirm scope.** Record observable acceptance checks, behavior that must stay unchanged,
   and non-goals in the issue or work note. Trace affected contracts, callers, configuration,
   and rollout. Stop and ask if scope or a design change isn't approved.
2. **Implement and verify.** Work [test-first](../development/workflow.md#test-first-implementation).
   Apply the [readability check](../development/workflow.md#readability-check), verify the agreed
   checks at the affected boundaries, and [sync affected docs](docs-sync.md).
