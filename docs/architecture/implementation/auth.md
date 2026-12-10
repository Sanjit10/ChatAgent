# Authentication implementation status

[Implementation status](README.md) · [HTTP contract](../../../contracts/http-api.md)

- Unknown refresh tokens return `401` on revoke, as documented; successful revoke returns
  `204`. The response distinguishes known from unknown tokens.
- Signup/login still need input validation and deliberate handling of duplicate signup.
  Access-token validation needs explicit handling and coverage for missing required claims.
- An [HTTP unit test](../../../server/internal/services/chatapi/auth/service_test.go) covers
  signup, login (including wrong password), refresh, and revoke with an in-memory store.
  Malformed requests, duplicate accounts, and expiry edge cases still need focused coverage.
