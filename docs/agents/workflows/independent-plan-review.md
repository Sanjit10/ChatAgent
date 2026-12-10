# Run an independent plan review

Use this procedure when [discovery requires a review](discovery.md#independent-plan-review).

## Procedure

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
