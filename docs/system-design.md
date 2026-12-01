# ChatAgent — System Design

Architecture entry point for the group-chat learning project. This tree describes intended
design; [implementation status](architecture/implementation/README.md) records what the code
actually does. Read only the branches relevant to the feature being explored.

## System orientation

Three independent Go processes under `server/cmd/` separate HTTP APIs (`chat-api`), WebSocket
connections (`ws-gateway`), and durable message persistence/delivery (`message-delivery`).
RabbitMQ connects `ws-gateway` and `message-delivery`; PostgreSQL owns durable state for
`chat-api` and `message-delivery` (`ws-gateway` has no database dependency).

## Explore by concern

| Question | Branch |
| --- | --- |
| Why this architecture, and what is deliberately excluded? | [Goals and scope](architecture/context/scope.md) |
| Which service owns a responsibility? | [Service boundaries](architecture/services/README.md) |
| How do messages move between services? | [Messaging](architecture/messaging/README.md) |
| How are channels, membership, and recovery represented? | [Data and recovery](architecture/data/README.md) |
| How should processes start, fail, and stop? | [Runtime lifecycle](architecture/runtime/lifecycle.md) |
| What exists, what remains, and what was verified? | [Implementation status](architecture/implementation/README.md) |

Local setup and commands live in the [project README](../README.md).
Agent working rules live in [agent documentation](agents/README.md).
