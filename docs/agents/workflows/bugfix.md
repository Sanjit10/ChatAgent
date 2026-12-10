# Bug fix

[Workflows](CONTEXT.md) · [Shared code-change rules](../development/workflow.md)

## Inputs

The bug report, the expected behavior from the accepted design, and the affected code path.

## Procedure

1. **Discover and plan.** Follow [discovery and plan review](discovery.md). Start implementation
   only after its check clears.
2. **Fix the cause.** Turn the reproduction into a [red-to-green regression test](../development/workflow.md#test-first-implementation).
3. **Review the diff.** Remove temporary probes and apply the
   [readability check](../development/workflow.md#readability-check).
4. **Sync documentation.** Update the affected docs using [docs sync](docs-sync.md).
5. **Verify.** Rerun the original reproduction as part of the
   [quality gates](../development/testing/README.md#quality-gates) for the complete fix.

## Output

The scoped fix and [handoff](_templates/handoff.md) with the cause, regression evidence, gate
results, and blockers.

## Check

Confirm that the original reproduction now gives the expected result before marking the fix verified.
