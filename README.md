# omnipkg

Local package manager UI that unifies APT, Snap, and Flatpak behind a single API. The stack is a Go daemon (`omnipkgd`) plus a Vue 3 SPA. For privileged operations (install/remove/update), the daemon runs a small helper via `pkexec` with a strict allowlist.

Docs:
- Architecture: `docs/architecture.md`
- API contract: `docs/api.md`
- Implementation plan: `plans/implementation-plan.md`

## Requirements

- Go 1.23+
- Node.js 20+ (22+ recommended)
- Linux with APT/Snap/Flatpak available as needed

## Quick start (dev)

Backend:
```bash
make dev-backend
```

Frontend:
```bash
cd frontend
npm install
npm run dev
```

```bash
make dev-frontend
```

Open: `http://localhost:5173`

Health checks:
```bash
curl -s http://127.0.0.1:9761/api/v1/health
curl -s http://127.0.0.1:9761/api/v1/sources | jq
```

## Build (single binary with embedded UI)

```bash
make build
```

Outputs:
- `dist/omnipkgd` (Go daemon with embedded frontend)
- `dist/omnipkg-helper` (privileged helper)

Run:
```bash
./dist/omnipkgd
```

Open: `http://127.0.0.1:9761`

## Privileged actions (optional)

Install helper and polkit policy so installs/removals can run from the UI:
```bash
make install-privileged
```

If the helper is in a non-standard path, set:
```bash
export OMNIPKGD_HELPER_PATH=/path/to/omnipkg-helper
```

## Config

Environment variables:
- `OMNIPKGD_ADDR` (default `127.0.0.1:9761`)
- `OMNIPKGD_DEV_CORS` (default `1` for dev)
- `OMNIPKGD_HELPER_PATH` (default `omnipkg-helper`)
- `OMNIPKGD_USE_PKEXEC` (default `1`)
