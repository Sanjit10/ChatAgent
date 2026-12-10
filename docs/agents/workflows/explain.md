# Explain the work to the user

[Workflows](CONTEXT.md)

## Inputs

The user's question, the affected design or code, and any verification evidence.

## Procedure

1. **Lead with the answer.** State what changed, what was found, or what the user needs to decide.
2. **Ground the explanation.** Separate intended behavior from observed results. Link the
   evidence behind each material claim and name any verification gap.
3. **Choose a visual if it helps.** Use `/skill:archify` for a flow, architecture, or tradeoff
   that is easier to understand visually. Reuse a verified diagram if it fits; otherwise follow
   the skill's rules for making or offering one. Use `/skill:visualize` if an inline diagram is enough.
4. **Coach only when wanted.** Use `/skill:learn-anything` when the user wants to learn, practice,
   or check their understanding. Don't turn an ordinary answer or implementation into a lesson.

## Output

A direct answer, with evidence links and any pending user decision.

## Check

Confirm the answer resolves the question and that each material claim matches its evidence.
