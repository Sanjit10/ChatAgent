# Discovery and plan review

[Workflows](CONTEXT.md) · [Ownership and approval](../development/ownership.md)

## Inputs

The original request, any decisions already made, and the existing issue or work note if there
is one. Read only the code and accepted design that can answer the questions below.

## Procedure

1. **Clarify intent.** Restate the observable outcome, what must stay unchanged, and non-goals.
   Separate settled points from open questions. Mark each open question as needing repo evidence
   or a user decision. Ask a focused question if the goal is too vague to identify what to inspect.
2. **Ground it in the repo.** Trace the actual code path, callers, and relevant contracts. Cite
   paths and lines; name the revision, and label evidence from uncommitted files as working-tree
   evidence. For bugs, record reproduction steps and expected and actual results at the real
   boundary. Test a competing explanation for the cause. For features, name the owner of the
   behavior and check affected callers, configuration, and rollout. Separate what the code does
   from what the design intends. If the evidence exposes a scope or contract choice, return to
   the user.
3. **Write the plan.** Name the smallest scoped change. Pair each acceptance criterion with a
   behavior check and cite the evidence behind any assumption the plan depends on. For a bug,
   carry the reproduction into the regression test. Mark explicitly what remains unknown.
4. **Decide if review is needed.** Apply the [review rule](#independent-plan-review) before
   editing production code.

## Independent plan review

Follow the [review procedure](independent-plan-review.md) for a non-obvious bug cause, a
cross-boundary or contract change, or a consequential assumption. If the change is local, well
understood, and low-risk, record a short reason for skipping the review.

## Output

Use the [handoff template](_templates/handoff.md) in the existing issue or work note. If neither
exists, use one local note for work that needs a durable plan, or a few lines in the final handoff
for a routine change. Link evidence instead of copying it into each handoff. Don't create an
issue or a folder just to hold the review packet.

## Check

1. **Recheck the evidence.** Before editing, confirm the material source excerpts and
   assumptions still match the plan. If scope, risk, or evidence changes materially before or
   during implementation, pause and repeat the affected discovery steps. Reapply the review
   rule even if the original plan was low-risk and review was skipped.
2. **Confirm readiness.** Check that scope is approved, every acceptance criterion has an
   observable check, and no material question or review blocker remains. For bugs, stop if the
   reproduction or cause is still uncertain, or if the maintainer hasn't accepted the evidence
   and scope. Discovery does not replace the final [quality gates](../development/testing/README.md#quality-gates).
