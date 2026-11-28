# Online Infrastructure Plan — Flash SWF Test

**Date:** 2026-11-28  
**Status:** Deployment plan only; no cloud resource created and no production configuration changed.  
**Goal:** Make the existing Flash SWF test stack reachable online, preserving RTMPE and the original asset tree.

## Recommended topology

For the first public test, use one Linux VPS and the repository's existing Docker Compose stack. Do not split services or introduce Kubernetes/managed services yet.

```text
Flash Player 32 Projector (player's computer)
  |-- HTTP :8888 --> public IP / DNS --> nginx rtmp-edge --> SWF + /s/ assets
  |-- RTMPE :1935 -> public IP / DNS --> nginx stream proxy --> Go game server
                                      |
                                      +--> PostgreSQL (private Docker network)
                                      +--> Redis (private Docker network)
                                      +--> Supabase Auth / REST / Envoy (private Docker network)
                                      +--> Admin dashboard (private; tunnel/VPN only)
```

## Hosting requirements

- Linux x86_64 VPS is the lowest-risk first target because the repository's full Compose stack includes many pinned third-party images and the current project has not been verified on ARM.
- Start with a test-size target of 4 vCPU, 8 GB RAM and at least 100 GB SSD/NVMe. This is a planning target, not a measured minimum; validate memory/CPU after first boot and scale if needed.
- Prefer a São Paulo region for lower player latency. Verify actual monthly bandwidth allowance, taxes, IPv4 charges and provider billing before provisioning.
- A no-cost alternative worth testing is Oracle Cloud Always Free Ampere A1: up to 2 OCPUs and 12 GB RAM. It is ARM, capacity can be unavailable, and all Docker images must be verified for ARM64 before relying on it. Do not upgrade to paid or provision paid resources without explicit owner approval.

## Required public ports

| Port | Protocol | Purpose | Exposure |
|---|---|---|---|
| 8888 | TCP/HTTP | SWF, game assets, crossdomain.xml | Public |
| 1935 | TCP | RTMPE game connection | Public |
| 22 | TCP/SSH | Server administration | Restrict to owner's IP; use SSH keys |
| 80/443 | TCP | Optional domain/HTTPS front door, dashboard protection or redirects | Public only if configured |

The Flash profile currently points to `http://localhost:8888/s/` and `127.0.0.1:1935/master/test/`. Once the public host is known, a deployment-specific edit to `frontend/s/sv/profile/config.xml` is required so the SWF connects to the public asset host and public RTMPE host. This is an existing runtime client config, not the read-only decompiled reference. Preserve a copy and keep the change isolated/reversible.

The nginx config serves `/crossdomain.xml` from the root and proxies TCP 1935 to the Go RTMPE server. Keep both paths available. Do not put RTMPE behind an HTTP-only reverse proxy or CDN proxy that cannot forward raw TCP.

## Ports that must remain private

- Postgres direct port 54322
- Supabase Studio / MCP port 54323
- Redis 6379
- Admin dashboard 3000 unless separately protected with a VPN/SSH tunnel and strong credentials
- Metrics 2112
- Game server internal admin HTTP 8080
- Supabase internal services and Docker-only ports

The Compose file binds Postgres and Studio to loopback on the host by design. Preserve this. Do not open database, Redis, Studio or metrics ports in the cloud firewall.

## Deployment sequence

1. Confirm hosting budget/provider and whether the owner already has an account.
2. Provision a single VPS only after approval; choose Ubuntu LTS x86_64 unless ARM64 image compatibility has been proven.
3. Configure SSH key access, update OS, firewall and automatic security updates. Allow only SSH from owner IP, TCP 8888 and TCP 1935 publicly (plus 80/443 only if needed).
4. Clone the private repository using a deploy key or GitHub connection with minimum necessary permissions. Never put a personal GitHub token in shell history or commit it.
5. Run the repository's documented one-time `make game setup` on the server to generate unique secrets. Do not commit or share `docker/.env`.
6. Review production values before first `make game up`: production log level, unique admin secret/password, public Supabase URLs only if Supabase endpoints are intentionally exposed, disable open signup unless required, and verify all defaults.
7. Start stack and verify container health. Do not run `make game reset` against any database with data to preserve.
8. Configure `frontend/s/sv/profile/config.xml` with the public asset URL and public RTMPE host/port. Rebuild or redeploy only the affected static config; keep original SWF and source assets intact.
9. Verify from an external network: SWF downloads, `crossdomain.xml` loads, resource files return 200, TCP 1935 is reachable, Flash Player connects, login/line/character flow works.
10. Back up Postgres and persistent Docker volumes; document restore steps before inviting testers.

## Security and rights gates

- The repository explicitly warns that `frontend/` game SWFs/assets and the Flash Player projector are third-party material, not covered by the source Apache-2.0 license. Confirm permission to host/distribute those files publicly before exposing them online.
- The project disclaimer warns that the stack has not had a formal security audit. Treat the first online instance as a private test; do not invite public players until secrets, signup, dashboard access, logs, firewall and backups are reviewed.
- Never expose Postgres, Redis, Studio/MCP, metrics or an unprotected admin dashboard.
- Do not store real personal data during the initial test unless privacy, retention and backup handling have been reviewed.
- No cloud account, paid VPS, DNS/domain, backup add-on, or public deployment is to be created without explicit approval.

## Current blockers

- Owner must choose a no-cost ARM experiment (Oracle Always Free, subject to ARM image verification and capacity) or approve a paid x86_64 VPS.
- Need a public IP/domain before editing the Flash profile's localhost endpoints.
- Need explicit confirmation that the owner has rights to host the client SWF/assets and bundled Flash Player for the intended testers.
