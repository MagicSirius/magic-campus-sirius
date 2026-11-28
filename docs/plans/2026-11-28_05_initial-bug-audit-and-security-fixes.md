# Initial project audit and security corrections

Date: 2026-11-28  
Scope: first pass across the dashboard authentication boundary, Docker exposure, setup scripts, and project build documentation.

## Confirmed findings and changes applied

### 1. Administrative sessions were fabricated

Before the correction, `dashboard/src/lib/server/admin-session.ts` returned an administrative session for every request without checking a Supabase identity. API handlers that relied on this helper therefore did not receive meaningful authentication.

**Correction:** the helper now verifies the current Supabase user with `auth.getUser()`, requires the user's email to appear in `ADMIN_ALLOWED_EMAILS`, and fails closed if the shared `ADMIN_SECRET` is absent.

### 2. Dashboard pages and API routes were not protected centrally

The previous root middleware always called `NextResponse.next()`. Several data routes used the Supabase service-role client without route-level authentication.

**Correction:** middleware now verifies Supabase sessions for dashboard pages and every `/api/*` route. Unauthorized API requests receive HTTP 401 JSON; unauthorized dashboard requests are redirected to login. The login page only treats allowlisted administrators as already signed in.

### 3. Game configuration API did not verify administrator identity

The `GET`, `PATCH`, and `DELETE` handlers in `dashboard/src/app/api/game-config/[group]/route.ts` used the service-role client without checking an administrator session.

**Correction:** all three handlers now require the verified admin session in addition to the central middleware check.

### 4. Default shared admin secret was predictable

The Compose configuration fell back to the literal value `admin` for both the dashboard and game-server admin API.

**Correction:** Compose now requires `ADMIN_DASHBOARD_SECRET` to be set. `make game setup` generates a 32-byte random hex secret and writes it to the private `docker/.env` file. The setup script preserves `ADMIN_ALLOWED_EMAILS` when regenerating the environment.

### 5. Internal game-server admin HTTP API did not validate its shared secret

The Go admin HTTP server registered player-session, item-delivery, player-action, and activity-broadcast handlers directly. The dashboard already sent both `Authorization: Bearer` and `X-Admin-Secret`, but the server did not validate either header.

**Correction:** these four internal routes now pass through constant-time shared-secret validation. A missing server secret fails closed with HTTP 503; missing or incorrect request credentials receive HTTP 401. The health endpoint remains available without admin credentials. Focused Go tests cover the missing, incorrect, and valid secret cases.

### 5. Redis and metrics were published on all host interfaces

Redis had no password and was published on host port 6379. The Prometheus metrics listener was published on host port 2112.

**Correction:** both host bindings are now restricted to `127.0.0.1`. Container-to-container communication is unchanged.

### 6. Environment example contained credential-like placeholders

The dashboard environment example used a credential-shaped value in both the public and service-role key slots and a weak sample admin secret.

**Correction:** those values were replaced with explicit placeholders. The service-role key remains server-only.

### 7. Build documentation was stale

The root README named Go 1.23 while `go.mod` requires Go 1.26.0.

**Correction:** README build requirements now match `go.mod`.

### 8. Security policy was still template text

**Correction:** `SECURITY.md` now directs vulnerability reports through GitHub's private vulnerability reporting flow and describes the expected acknowledgement process.

## Required administrator configuration

After generating the local Docker environment, set `ADMIN_ALLOWED_EMAILS` in `docker/.env` to the exact email address (or comma-separated addresses) of the Supabase Auth account(s) allowed to administer the game.

The allowlist is intentionally fail-closed. If it is empty, no account can access the dashboard or its APIs.

Do not paste secrets into chat or commit `docker/.env`.

## Verification status

- Changes were committed directly to `main` and read back from GitHub.
- A GitHub Actions workflow was added at `.github/workflows/ci.yml` to run `go test ./...`, `go vet ./...`, dashboard TypeScript checking, and a Next.js production build.
- At the time this report was written, the GitHub Actions API had not returned a workflow run. Therefore, **no compilation or runtime test is claimed as passed**.
- The full Go server, database migrations, all dashboard business logic, RTMP/AMF compatibility, and the original SWF still require systematic review and executable testing.
- Original SWF binaries, Flash assets, and decompiled ActionScript reference files were not modified.

## Remaining audit work

1. Review all Go packages for correctness, race conditions, lifecycle handling, and protocol compatibility.
2. Review SQL migrations, RPC functions, indexes, constraints, and seed consistency.
3. Review every dashboard API's validation, error handling, pagination, and data exposure.
4. Review Docker service exposure, Nginx routing, secrets, health checks, and startup ordering.
5. Review client configuration and verify the Portuguese language in the actual SWF runtime.
6. Run CI and resolve every reproducible failure before any public deployment.
