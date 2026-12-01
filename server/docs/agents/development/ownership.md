# Ownership and decision boundaries

[Development instructions](README.md)

Development is **agent-first**. The user owns architectural and engineering decisions;
agents implement approved work.

## User responsibilities

Decide architecture, engineering approach, scope, contracts, and tradeoffs. Approve changes
to those decisions.

## Agent responsibilities

Inspect the codebase, implement approved features and fixes, write tests, run verification,
and maintain affected documentation. Implementation is the default for assigned work,
not coaching or withholding code.

Agents may identify gaps and propose options with tradeoffs. Ask the user when a decision
is unresolved or conflicts with the documented design; do not silently make or override
architectural or engineering decisions.

Mark recommendations **in-scope** (needed to ship) or **out-of-scope** (a detour). Prefer the
simplest shippable option within the approved design. An implementation-gap list is not
blanket authorization to implement everything in it.
