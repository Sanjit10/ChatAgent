# Shared code-change rules

[Development instructions](README.md) · [Workflow index](../workflows/CONTEXT.md)

## Test-first implementation

See a test fail for the expected reason on unchanged code, then make it pass. Test observable
behavior, not incidental internals. If no seam exercises the behavior, report the blocker.
Follow [test placement and verification rules](testing/README.md).

## Readability check

Name the existing code path that should own the rule before editing. After green, remove
probes and unrelated cleanup. Justify new rules, state, wrappers, or config that the existing
path can't handle; keep required validation and error handling.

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
