# Domain documentation

[Documentation instructions](README.md)

How agents and engineering skills consume domain documentation while exploring the codebase.

## Before exploring

- Read `CONTEXT.md` at the repository root when it exists.
- If `CONTEXT-MAP.md` exists instead, read the context files it identifies for the area being changed.
- Read ADRs under `docs/adr/` that concern the area being changed.

If these files do not exist, proceed silently. The `/grill-with-docs` workflow creates them when domain terms or architectural decisions need to be recorded.

## Layout

This is a single-context repository: when present, root `CONTEXT.md` owns domain language
and `docs/adr/` owns system-wide decisions. The progressive [architecture tree](../../system-design.md)
organizes feature documentation; its folders do not introduce separate bounded contexts.

## Vocabulary

Use domain terms as defined in `CONTEXT.md`. Avoid synonyms the glossary explicitly rejects. If a needed concept is absent, reconsider whether the term belongs or note the gap for `/grill-with-docs`.

## ADR conflicts

Surface any conflict with an existing ADR explicitly instead of silently overriding it.
