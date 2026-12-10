# Documentation maintenance and progressive discovery

[Documentation instructions](README.md) · [Documentation workflow](../workflows/docs-sync.md)

## Document ownership

| Information | Owner |
| --- | --- |
| Agent navigation only | [Root AGENTS.md](../../../AGENTS.md) |
| Agent working rules | Relevant leaf under `docs/agents/` |
| Architecture navigation and system orientation | [System design](../../system-design.md) |
| Intended feature behavior and constraints | Relevant leaf under `docs/architecture/` |
| Public wire formats | [HTTP](../../../contracts/http-api.md) and [WebSocket](../../../contracts/ws-events.md) contracts |
| Implemented behavior, missing work, and historical verification | [Implementation branch](../../architecture/implementation/README.md) |
| Local setup, repository layout, configuration, and commands | [Project README](../../../README.md) |
| Domain vocabulary and accepted decisions, when present | See [domain documentation](domain.md) |
| Assigned work and acceptance criteria | GitHub issue; see [issue conventions](../issues/github.md) |

## Structure and editing rules

- Keep indexes as routing tables, not summaries of the pages they link to. Add a branch index
  only when readers need to choose among related pages.
- Give each fact or instruction one owner. Label intended, implemented, and proposed behavior
  distinctly; only the user can accept a design change.
- When moving docs, update inbound and relative links and remove superseded copies.
