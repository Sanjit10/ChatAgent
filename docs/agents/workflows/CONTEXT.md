# Workflows — choose the contract for the task

[Agent entry point](../../../AGENTS.md)

| Request | Start here |
| --- | --- |
| Existing behavior differs from the intended behavior | [Bug fix](bugfix.md) |
| Implement new or intentionally changed behavior | [Feature implementation](feature.md) |
| Improve documentation or sync it with verified behavior | [Documentation improvement or sync](docs-sync.md) |
| Clarify intent, gather evidence, or validate a plan | [Discovery and plan review](discovery.md) |
| Verify a scoped change before handoff | [Quality gates](../development/testing/README.md#quality-gates) |
| Decide what to do with a tool finding | [Review tool findings](../development/testing/README.md#review-tool-findings) |
| Explain a design, decision, or result to the user | [User explanations](explain.md) |

Load the affected [design branch](../../system-design.md). Record scope and required approvals
in the existing issue, and changes and verification in the PR. With neither, use an existing
work note and the final handoff. Keep the gate order in the verification contract and use the
[handoff template](_templates/handoff.md) to record verdicts, rather than adding stage folders
or separate check files. A passing check is not approval.
