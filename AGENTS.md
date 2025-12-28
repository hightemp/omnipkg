# Repository Guidelines

## Project Structure & Module Organization
- `backend/` holds the Go daemon (`cmd/omnipkgd`) and privileged helper (`cmd/omnipkg-helper`) plus internal packages under `internal/`.
- `frontend/` is a Vue 3 + Vite SPA (`src/`, `index.html`, `vite.config.ts`). Built assets land in `frontend/dist/`.
- `docs/` contains architecture and API references (`docs/architecture.md`, `docs/api.md`).
- `plans/` tracks design notes and TODOs; treat as planning context, not executable code.
- `dist/` is created by build targets and is not the source of truth.

## Build, Test, and Development Commands
- `make dev-backend`: run the Go API daemon with dev CORS; binds to `OMNIPKGD_ADDR` (default `127.0.0.1:9761`).
- `make dev-frontend`: run the Vite dev server (`http://localhost:5173`).
- `make build-backend`: build `dist/omnipkgd` from `backend/cmd/omnipkgd`.
- `make build-helper`: build `dist/omnipkg-helper` used for privileged actions.
- `make build-frontend`: build the SPA into `frontend/dist`.
- `make test`: run `go test ./...` in `backend/` and `npm run typecheck` in `frontend/`.

## Coding Style & Naming Conventions
- Go: use `gofmt` formatting and keep packages under `backend/internal/` (no new exported APIs unless needed). Prefer `cmd/<binary>` for entry points.
- Frontend: TypeScript + Vue SFCs. Keep views in `frontend/src/views/` and state in `frontend/src/stores/` (Pinia). Use `PascalCase.vue` for components and `camelCase` for stores and modules.
- File names follow existing patterns (`*_handlers.go`, `*_view.vue`), so match those when adding new files.

## Testing Guidelines
- Backend tests use Go’s built-in tooling (`go test ./...`). Add tests alongside packages in `backend/internal/...` as needed.
- Frontend checks are type-only via `npm run typecheck` (`vue-tsc --noEmit`). There is no unit test runner configured yet.

## Commit & Pull Request Guidelines
- Git history is not available in this checkout, so no commit convention can be inferred. Use short, imperative summaries (e.g., “Add snap provider cache”).
- PRs should include: a clear description, how to run changes locally, and UI screenshots when frontend behavior changes.

## Security & Configuration Tips
- `omnipkgd` is designed to listen on localhost only and delegates privileged actions to `omnipkg-helper` via `pkexec` (see `docs/architecture.md`).
- Avoid shelling out with raw strings; use argument lists (the backend already follows this pattern).
