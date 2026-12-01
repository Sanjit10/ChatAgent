# Development workflow

[Development instructions](README.md)

1. Read the assigned request or issue, relevant code, and the affected branch of
   [system design](../../system-design.md). Consult [domain documentation](../documentation/domain.md)
   when exploring terminology or decisions.
2. Confirm approved scope and surface unresolved choices before implementing affected work.
3. Implement focused changes with appropriate tests.
4. Follow [testing and verification guidance](testing/README.md); report passed, failed,
   skipped, and blocked checks.
5. Update the affected feature/status documents using the
   [documentation maintenance rules](../documentation/maintenance.md). Summarize the result
   and decisions still needed from the user.

## Change boundaries

- Distinguish intended design from implemented behavior. Use the
  [implementation index](../../architecture/implementation/README.md) to find known gaps,
  then verify against the current code.
- Never commit `.env`, TLS keys, or local runtime artifacts.
- Do not edit generated `internal/store/` code. Change SQL and use the code-generation step
  in the [project README](../../../README.md#database-code-generation).
- Preserve existing environment-variable names, including the legacy `PROT` spelling.
- Do not reset broker state or change certificate trust without permission.
- Follow [issue conventions](../issues/github.md) when ticket work is requested.
