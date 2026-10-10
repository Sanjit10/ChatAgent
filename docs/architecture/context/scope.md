# Goals and scope

[System design](../../system-design.md)

## Goals

This is a learning project and CV capstone. Its goals are to:

- Build a pseudo-production multi-service group-chat architecture.
- Learn RabbitMQ for inter-service messaging and fan-out across gateway instances.
- Learn WebSocket connection management in Go.
- Understand routing, session management, durable persistence, and offline delivery.

These technologies are part of the project, not detours to remove for convenience.

## Deferred / out of scope

- **gRPC:** an original learning goal, deferred in favor of RabbitMQ for inter-service
  communication. One messaging paradigm is simpler to reason about and fits fan-out better
  than unary RPC.
- **Redis-backed `userID -> gatewayID` routing:** replaced by per-gateway fan-out queues and
  local filtering. An unused Redis adapter remains in `internal/platform/redis/`; Redis is
  not an active service dependency.
- **Gated channel membership:** no invites or approval. Membership exists for backlog
  recipients, not access control; see [channel semantics](../data/channels.md).
- **In-process crash supervision:** rely on an external process manager rather than a
  hand-written restart loop; see [runtime lifecycle](../runtime/lifecycle.md).
- Refresh-token rotation on every use.
- TLS on the internal-only health/readiness port.
- A permanent AI agent room member.
- Production deployment machinery and stronger guarantees for the best-effort live hint
  are not prerequisites for finishing the local end-to-end project.

Revisit exclusions only through an explicit architectural decision, not as part of routine
implementation.
