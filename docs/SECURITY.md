# Security analysis

This document lists the main risks of the User API, how each one is handled, and what is still open. It follows the ideas of the OWASP API Security Top 10.

## Summary

| # | Risk | Status | Mitigation |
|---|------|--------|------------|
| 1 | SQL injection | Mitigated | Parameterized queries (`$1`, `$2`...) with pgx |
| 2 | Denial of service by request flooding | Mitigated (partial) | Per-IP rate limiting (token bucket) on `/users` |
| 3 | Rate limit bypass with spoofed `X-Forwarded-For` | Mitigated | Trusted proxies disabled, client IP taken from the connection |
| 4 | Internal error details leaked to the client | Mitigated | Generic 500 message; details only written to server logs |
| 5 | Mass assignment (client sets its own `id`) | Mitigated | The repository assigns the ID; the value in the body is ignored |
| 6 | Container running as root | Mitigated | Dockerfile runs the binary as user `appuser` (UID 10001) |
| 7 | Database reachable from outside Docker | Mitigated | docker-compose does not publish the PostgreSQL port |
| 8 | Hardcoded credentials | Mitigated | Configuration from environment variables; `.env` ignored by Git and Docker |
| 9 | Duplicate emails under concurrent requests | Mitigated | `UNIQUE` constraint on `email` in PostgreSQL |
| 10 | Huge request bodies exhaust memory | Open | Planned: limit body size with `http.MaxBytesReader` |
| 11 | Slow clients keep connections open (Slowloris) | Open | Planned: read/write/idle timeouts on `http.Server` |
| 12 | No authentication or authorization | Open | Outside the challenge scope; planned: JWT or API keys |
| 13 | `GET /users` returns every user at once | Open | Planned: pagination with `limit` and `offset` |
| 14 | Database queries without timeouts | Open | Planned: pass the request context to the repository |
| 15 | Unencrypted traffic | Open | Acceptable for local development; production needs TLS behind a reverse proxy |
| 16 | Weak default configuration (empty DB password) | Open | Planned: fail at startup if `DB_PASSWORD` is not set |
| 17 | Vulnerable dependencies | Mitigated | Upgraded `golang.org/x/net` to v0.64.0 and `quic-go` to v0.59.1; `govulncheck` reports no known vulnerabilities |
| 18 | Email enumeration through `409 Conflict` | Accepted trade-off | See below |

## Mitigated risks

**SQL injection.** All queries use placeholders. The database driver sends the values separately from the SQL, so user input is never parsed as SQL.

**Denial of service (rate limiting).** Each client IP gets a token bucket of 10 requests per second with bursts of up to 20. Requests above that return `429 Too Many Requests`. `/health` is excluded so the Docker healthcheck never fails because of the limit. Idle IPs are removed from memory after three minutes.

Known limits of this approach:
- The counters live in the memory of one process. With several API instances, each one would count separately. The fix is a shared store such as Redis.
- Clients behind the same NAT or proxy share one bucket.

**Rate limit bypass.** Gin trusts `X-Forwarded-For` by default, so any client could spoof its IP. Trusted proxies are disabled, so only the real connection address counts. If a reverse proxy is added later, it must be listed explicitly as a trusted proxy.

**Information leakage.** Unexpected errors (for example, a lost database connection) return `500 internal error`. The real message is written to the server log only.

**Mass assignment.** Clients may send an `id` in the body. The repository ignores it on create and uses the ID from the URL on update.

**Container hardening.** The image is built in two stages, so it contains only the binary and Alpine. It runs as a non-root user, and the database is only reachable on the internal Docker network.

**Duplicate emails.** The check is done by the database, not by the code. Two simultaneous requests with the same email cannot both succeed, because the `UNIQUE` constraint rejects the second one.

## Open risks and proposed solutions

**Request body size (10).** Add a middleware that wraps `c.Request.Body` with `http.MaxBytesReader`, for example at 1 MB. Oversized bodies are then rejected before they reach the JSON decoder.

**Slow clients (11).** The API uses `router.Run`, which has no timeouts. Replacing it with an `http.Server` that sets `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout` and `IdleTimeout` stops clients from holding connections open forever.

**Authentication and authorization (12).** Today anyone can read, change or delete any user. The next step would be JWT tokens for identity and a rule that users can only modify their own record.

**Unbounded listing (13).** `GET /users` returns the full table and all emails. Pagination with `limit` (default 20, maximum 100) and `offset` limits both the data exposed and the work done by the database.

**Database timeouts (14).** Repository methods use `context.Background()`, so a slow query never stops. Passing `c.Request.Context()` through the layers cancels queries when the client disconnects.

**Transport security (15).** The connection to PostgreSQL uses `sslmode=disable`, and the API serves plain HTTP. This is acceptable for a local environment. For production, put a reverse proxy with TLS in front of the API and enable TLS to the database.

**Default configuration (16).** `DB_PASSWORD` defaults to an empty string. The application should refuse to start if it is missing.

**Dependencies (17).** Run `govulncheck ./...` before each release to check the dependencies against the Go vulnerability database.

## Accepted trade-offs

**Email enumeration (18).** A `409` on create reveals that an email is registered. This is what makes duplicate detection clear for the client. Protecting against it would need a different flow, such as sending a confirmation email, which is out of scope for this challenge.

## Dependency scan

`govulncheck ./...` reported 6 vulnerabilities in 2 modules that the code reaches through Gin and `net/http`:

- `golang.org/x/net` v0.51.0 (5 vulnerabilities: HTTP/2 crashes, CPU and memory exhaustion). Fixed in v0.64.0.
- `github.com/quic-go/quic-go` v0.59.0 (1 vulnerability: HTTP/3 memory exhaustion). Fixed in v0.59.1.

Both modules were upgraded. The scan should be repeated before each release, because new vulnerabilities are published over time.