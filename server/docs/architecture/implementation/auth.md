# Authentication implementation status

[Implementation status](README.md) · [Intended auth contract](../services/auth.md)

## Present

The auth routes, Argon2id password helpers, access/refresh-token issuance, refresh exchange,
and revocation code exist. The browser client supports signup, login, refresh, and logout.

## Remaining in scope

- Align revoke with its documented contract. Unknown refresh tokens currently return 401;
  known tokens return 204, exposing whether a token exists.
- Add server-side signup/login input validation and deliberate duplicate-signup handling.
- Validate required JWT claims, including expiration, and cover missing/invalid claims.
- Add automated tests for credentials, token expiry, refresh/revoke behavior, malformed
  requests, and duplicate accounts. There are no auth/token test files in the baseline.

Code: `internal/auth/`, `internal/token/`, `internal/password/`, and
`cmd/user-management/main.go`. Process readiness and shutdown gaps live in
[operations status](operations.md).
