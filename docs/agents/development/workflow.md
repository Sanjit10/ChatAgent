# Shared code-change rules

[Development instructions](README.md) · [Workflow index](../workflows/CONTEXT.md)

## Test-first implementation

1. **Name the regression.** State the agreed behavior and what a caller could observe if it
   broke: a result, an error, or a side effect promised by the contract.
2. **Choose the test.** Use the smallest existing boundary that exercises that behavior. Follow
   [test placement and verification rules](testing/README.md). If no seam exercises it, report
   the blocker. Add or change a test only if its assertion would catch a meaningful regression.
   Coverage gaps and surviving mutants are leads, not reasons by themselves. For example, test
   that a page includes its last result; don't assert the value of a private loop counter.
3. **See red.** Run the test on unchanged code. Confirm it fails for the expected reason, not
   because the fixture or environment is broken.
4. **See green.** Make the smallest fix or feature change and rerun the same test.

## Readability check

1. Before editing, name the existing code path that should own the rule.
2. After tests pass, remove temporary probes and drop unrelated cleanup from the diff.
3. Review new rules, state, wrappers, and config. Keep only what the existing path can't handle,
   without removing required validation or error handling.

## Change boundaries

- Distinguish intended design from implemented behavior. Use the
  [implementation index](../../architecture/implementation/README.md) to find known gaps,
  then verify against the current code.
- Never commit `.env`, TLS keys, or local runtime artifacts.
- Do not edit generated `server/internal/shared/store/` code; follow
  [code generation](../../../README.md#database-setup-and-code-generation).
- Preserve existing environment-variable names unless a contract change is approved.
- Do not reset broker state or change certificate trust without permission.
- Follow [issue conventions](../issues/github.md) when ticket work is requested.
