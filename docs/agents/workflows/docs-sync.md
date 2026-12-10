# Documentation sync

[Workflows](CONTEXT.md) · [Document owners](../documentation/maintenance.md)

## Inputs

The docs request or parent diff, the owning page, and the relevant code and accepted design.

## Procedure

1. **Find the owner.** Use [document ownership](../documentation/maintenance.md) to locate the
   page that should make the claim.
2. **Check the claims.** Verify implemented behavior against code and intended behavior against
   accepted design. Flag unsupported claims or unresolved decisions.
3. **Record discrepancies.** Put mismatches in
   [implementation status](../../architecture/implementation/README.md). Don't rewrite design
   to match code.
4. **Edit.** Update the owning page and link to it instead of repeating it. Change navigation
   only where the reader's route changes. Leave code untouched in a docs-only pass.
5. **Walk the reader's route.** Start at the relevant index. Follow the links and anchors to
   the changed guidance.
6. **Verify.** For a docs-only task, run the [quality gates](../development/testing/README.md#quality-gates)
   without starting services. For a code change, include the docs in the parent change's gates.

## Output

The updated page and [handoff](_templates/handoff.md) with checks and any unverified claims.

## Check

Follow the reader's route and confirm the page distinguishes intended behavior, implemented
behavior, and unknowns.
