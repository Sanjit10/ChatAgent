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
4. **Get a fresh review when needed.** Use the [independent plan review](#independent-plan-review)
   before editing production code for a non-obvious bug cause, a cross-boundary or contract
   change, or a consequential assumption. If the change is local, well understood, and
   low-risk, record a short reason for skipping the review.

## Independent plan review

1. **Prepare a small Markdown packet.** Include the user's relevant wording and decisions, the
   plan, acceptance checks, and the excerpts or reproduction results needed to challenge it.
   Label each excerpt with its source. Do not include the authoring transcript. Remove secrets
   and private data; send only material allowed for the configured model provider.
2. **Select a trusted prompt.** Set `reviewer_commit` to the full ID of a commit whose
   [reviewer prompt](_templates/plan-review.md) the maintainer has approved. If no such commit
   is available, a required review is blocked. Never fall back to the working-tree copy or let
   a change approve its own reviewer prompt.
3. **Run a fresh Pi process.** From the repo root, set `packet` to the prepared Markdown file's
   path. The reviewer has no tools or inherited session. Headless mode still sends the packet
   to the selected model. Use GNU `timeout` to allow 90 seconds, then at most 5 seconds to exit.

   ```sh
   (
     test "$(git --no-replace-objects rev-parse --verify "${reviewer_commit:?}^{commit}")" = "$reviewer_commit" || exit 1
     reviewer_prompt=$(git --no-replace-objects show "$reviewer_commit:docs/agents/workflows/_templates/plan-review.md") || exit 1
     test -n "$reviewer_prompt" && test -s "${packet:?}" || exit 1
     timeout --kill-after=5s 90s pi --print --no-session --no-approve --no-context-files \
       --no-extensions --no-mcp --no-skills --no-prompt-templates --no-tools \
       --system-prompt "$reviewer_prompt" "@$packet" 'Review the supplied plan.' </dev/null
   )
   ```

4. **Check the result.** A timeout, nonzero exit, missing or invalid verdict, or data-sharing
   restriction blocks a required review, even if partial output says `ready`.
5. **Decide what to act on.** Check the findings against the sources using the
   [finding review rules](../development/testing/README.md#review-tool-findings). Return to
   discovery when evidence or a user decision is missing. A verdict is advice, not scope approval.
6. **Record what was reviewed.** Keep the exact sanitized packet in the work note, or link an
   unchanged copy. Record the approved prompt commit, verdict, and finding decisions with
   reasons. Keep the packet local if sharing it in the work item isn't permitted.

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
