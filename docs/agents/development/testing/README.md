# Testing and verification

[Development instructions](../README.md)

Read this page when implementing or verifying work, then only the relevant leaf.

| Need | Read |
| --- | --- |
| Test placement, Go conventions, or unit tests | [Go tests](go.md) |
| PostgreSQL, RabbitMQ, WebSocket, or other dependency-backed tests | [Integration tests](integration.md) |

## Verification

- Add behavior-focused tests for changed behavior, including failure cases, following the
  [Go conventions](go.md). For dependency changes, also follow the
  [integration guidance](integration.md); unit tests alone do not verify a real dependency.
- Run focused tests and repository checks using the
  [project README](../../../../README.md#local-development) and
  [Makefile](../../../../Makefile). Keep command definitions there, not in agent guidance.
- Report the exact checks run and distinguish passed, failed, skipped, and blocked results.
  A package with no test files has only compiled; a skipped integration suite is not a pass.
- For documentation-only changes, validate local links and whitespace. Do not start services,
  mutate external data, or alter machine configuration merely to validate documentation.

Historical verification and remaining gaps belong in
[operational implementation status](../../../architecture/implementation/operations.md).

## Quality gates

**Inputs:** The scoped diff, agreed acceptance criteria, and relevant code and design. Run these
final gates in order. During implementation, continue [test-first work](../workflow.md#test-first-implementation).

### Gate 1: Design and readability

1. **Check design with Archify (`/skill:archify`).** If the diff changes a flow, state transition,
   or boundary in code or docs, trace it against source and accepted design. Build or update a
   focused, source-backed diagram. Require a passing `finalize` receipt; it verifies the diagram,
   not runtime behavior.
2. **Check readability with Deslopify (`/skill:deslopify`).** Review changed prose and comments.
   Keep the meaning, behavior, and safeguards intact.
3. **Decide what to fix.** [Review each finding](#review-tool-findings) before editing.
4. **Check before advancing.** Both checks must pass or be marked **not applicable** with a
   reason. Stop if an applicable tool can't run, a required check fails, or a blocker remains.

### Gate 2: Tests and code quality

1. **Run repository checks.** Use the applicable checks [above](#verification) on the reviewed
   diff, including agreed acceptance checks.
2. **Run UB Mode (`/skill:ub-mode`).** For code changes, check the affected code with `crapper`,
   `dryer`, and `mutator`. Use the skill's thresholds to surface findings. For docs-only changes,
   mark the analyzers not applicable.
3. **Decide what to fix.** [Review each finding](#review-tool-findings). Add a test only if it
   catches a [meaningful regression](../workflow.md#test-first-implementation).
4. **Recheck the final diff.** If a fix changes the diff, repeat the affected Gate 1 checks before
   rerunning Gate 2. Stop if a required check fails, an applicable analyzer can't run with its
   required inputs, or a blocker remains.

**Output:** Record raw results, evidence, finding decisions, and the gate verdict in the existing
work item or [handoff](../../workflows/_templates/handoff.md). An analyzer may exit nonzero
because it found something (for example, a surviving mutant). Review the finding and keep the
raw result. A reviewed non-blocking finding doesn't hold the gate; a failed acceptance check
or a tool execution error does. A gate verdict doesn't replace maintainer approval.

## Review tool findings

The reviewing agent decides what to recommend or fix within approved scope. Tool output alone
isn't a reason to change code, write a test, or open an issue. A finding blocks if an agreed
criterion or required safeguard is unmet, or the evidence that it holds is materially incomplete.

1. **Verify.** Check the source, reproduction, or test evidence. Name the affected behavior,
   contract, or concrete maintenance cost. Record uncertainty instead of assuming the tool is right.
2. **Check scope.** Decide whether the finding is part of the agreed change or needed to ship it.
   A finding in a touched file is not automatically in scope.
3. **Weigh the fix.** Compare the smallest useful remedy and its risks or upkeep with the cost
   of leaving the issue as-is. A better score alone is not a benefit.
4. **Record a decision.** Include the evidence, scope, and reason:
   - **Fix now:** The finding is real, in scope, and worth addressing now.
   - **Defer:** The finding is real but non-blocking and not worth taking on in this change.
   - **Dismiss:** Evidence shows a false positive, equivalent mutant, or no meaningful issue.
   - **Escalate:** Evidence is insufficient to clear a potential blocker, or the remedy needs a
     [user decision](../ownership.md) on scope, contract, or tradeoffs. Report the blocker and
     ask with a recommendation. Don't silently waive an agreed requirement.
