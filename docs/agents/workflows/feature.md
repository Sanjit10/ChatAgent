# Feature implementation

[Workflows](CONTEXT.md) · [Shared code-change rules](../development/workflow.md)

## Inputs

The feature request, accepted design, and existing code and contracts at the affected boundaries.

## Procedure

1. **Discover and plan.** Follow [discovery and plan review](discovery.md). Start implementation
   only after its check clears.
2. **Implement.** Follow the [test-first procedure](../development/workflow.md#test-first-implementation)
   in small, verifiable changes.
3. **Review the diff.** Apply the [readability check](../development/workflow.md#readability-check).
4. **Sync documentation.** Update the affected docs using [docs sync](docs-sync.md).
5. **Verify.** Run the [quality gates](../development/testing/README.md#quality-gates) on the
   full scoped diff, including the agreed acceptance checks.

## Output

The scoped diff and [handoff](_templates/handoff.md) with evidence, gate results, and blockers.

## Check

Confirm the diff meets the agreed acceptance criteria before marking the work verified.
