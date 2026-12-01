# Documentation maintenance and progressive discovery

[Documentation instructions](README.md)

## Document ownership

| Information | Owner |
| --- | --- |
| Agent navigation only | [Root AGENTS.md](../../../AGENTS.md) |
| Agent working rules | Relevant leaf under `docs/agents/` |
| Architecture navigation and system orientation | [System design](../../system-design.md) |
| Intended feature behavior and constraints | Relevant leaf under `docs/architecture/` |
| Implemented behavior, missing work, and historical verification | [Implementation branch](../../architecture/implementation/README.md) |
| Local setup, repository layout, configuration, and commands | [Project README](../../../README.md) |
| Domain vocabulary and accepted decisions, when present | See [domain documentation](domain.md) |
| Assigned work and acceptance criteria | GitHub issue; see [issue conventions](../issues/github.md) |

## Structure and editing rules

- Keep entry points and branch indexes short: describe what a reader can find and link to it.
- Group leaves by responsibility or feature. Add a branch index when readers need a choice
  between multiple related topics; avoid both flat dumps and unnecessary one-file branches.
- Give each fact or instruction one home. Link to its owner instead of copying detailed
  policies, commands, architecture flows, or status into another document.
- Read the nearest index, then the needed leaf and its relevant cross-references. Do not
  require every task to consume unrelated branches.
- Label intended behavior, observed implementation, proposed work, and unresolved decisions
  distinctly. Do not promote a proposal into an accepted design without the user's decision.
- Update the owning leaf when implementation changes, and update indexes only when navigation
  changes. Keep code paths and recorded review baselines accurate.
- When moving files, update inbound and relative links and remove superseded copies.
  Validate local links and whitespace before handing off.
