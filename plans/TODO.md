# omnipkg — TODO (текущее состояние)

Этот файл — «живой» список статусов по реализации.

## Итерации (как в плане)

Источник истины по описанию итераций: `plans/implementation-plan.md`.

- [x] Итерация 0 — каркас репозитория + dev loop
  - backend каркас + базовые endpoints
  - frontend каркас + dev proxy
  - Makefile + README
- [x] Итерация 1 — read-only (search/details/installed)
  - APT read-only
  - Snap read-only
  - Flatpak read-only (реализовано, но зависит от наличия remotes)
- [-] Итерация 2 — Catalog (all packages)
  - APT catalog (наивно через `apt-cache pkgnames`, без on-disk кэша)
  - Snap catalog (prefix/section через find; нет endpoint/UI для списка секций)
  - Flatpak catalog (remote-ls; зависит от remotes)
- [-] Итерация 3 — Actions + Jobs + SSE
  - Jobs+SSE сделаны
  - Actions работают через `omnipkg-helper` + pkexec (snap — через CLI, не snapd API)
- [ ] Итерация 4 — polish
  - i18n, иконки, улучшение кэшей, UX polish, тесты/интеграции

## Сделано

- [x] Архитектура и решения (daemon/providers/jobs/pkexec helper, кэши): [`docs/architecture.md`](docs/architecture.md)
- [x] Контракт REST+SSE API v1: [`docs/api.md`](docs/api.md)
- [x] План итераций MVP→polish: [`plans/implementation-plan.md`](plans/implementation-plan.md)
- [x] Документация: раздел про репозитории APT/Snap/Flatpak: [`docs/architecture.md`](docs/architecture.md)

- [x] Backend каркас + endpoints:
  - [x] Health: [`GET /api/v1/health`](backend/internal/api/server.go:82)
  - [x] Sources: [`GET /api/v1/sources`](backend/internal/api/server.go:86)

- [x] Job manager + SSE:
  - [x] SSE broker: [`jobs.NewBroker()`](backend/internal/jobs/broker.go:16)
  - [x] Job manager: [`jobs.NewManager()`](backend/internal/jobs/manager.go:130)
  - [x] SSE endpoint: [`GET /api/v1/events`](backend/internal/api/jobs_handlers.go:33)
  - [x] Jobs API: [`GET /api/v1/jobs`](backend/internal/api/jobs_handlers.go:78), [`GET /api/v1/jobs/{id}`](backend/internal/api/jobs_handlers.go:88), cancel: [`POST /api/v1/jobs/{id}/cancel`](backend/internal/api/jobs_handlers.go:100)

- [x] Providers (read-only, MVP):
  - [x] APT provider: [`apt.Provider`](backend/internal/providers/apt/apt.go:16) (search/get/listInstalled/listAll naive)
  - [x] Snap provider (snapd socket): [`snap.Provider`](backend/internal/providers/snap/snap.go:18) + snapd client: [`snapd.Client`](backend/internal/snapd/client.go:14)
  - [x] Snap search/catalog fallback without `scope=wide` on errors.
  - [x] Flatpak provider: [`flatpak.Provider`](backend/internal/providers/flatpak/flatpak.go:16) (search/get/listInstalled/listAll)

- [x] Unified API (read-only):
  - [x] Search: [`GET /api/v1/search`](backend/internal/api/packages_handlers.go:15)
  - [x] Package details: [`GET /api/v1/package/{source}/{ref}`](backend/internal/api/packages_handlers.go:37)
  - [x] Installed: [`GET /api/v1/installed`](backend/internal/api/packages_handlers.go:59)
  - [x] Catalog: [`GET /api/v1/catalog/{source}`](backend/internal/api/packages_handlers.go:79)
  - [x] Repos management: [`/api/v1/repos/*`](backend/internal/api/repos_handlers.go:1)

- [x] Frontend каркас + основные экраны (MVP):
  - [x] Search: [`SearchView`](frontend/src/views/SearchView.vue)
  - [x] Package: [`PackageView`](frontend/src/views/PackageView.vue)
  - [x] Installed: [`InstalledView`](frontend/src/views/InstalledView.vue)
  - [x] Catalog: [`CatalogView`](frontend/src/views/CatalogView.vue)
  - [x] Jobs: [`JobsView`](frontend/src/views/JobsView.vue)
  - [x] SSE client: [`connectEvents()`](frontend/src/lib/sse.ts:10)
  - [x] Actions UI (Install/Remove/Update): [`PackageView`](frontend/src/views/PackageView.vue)
  - [x] Flatpak hardening (remotes detection + UI setup hint)
  - [x] UI smoke test (puppeteer): Home, Sources, Search (APT/Snap), Catalog (APT/Snap/Flatpak), Package, Installed, Jobs
  - [x] Repositories UI (APT/Flatpak/Snap): [`ReposView`](frontend/src/views/ReposView.vue)
  - [x] UI polish: единый дизайн, sticky filters, skeletons/empty states, pagination, error banners, Jobs UX, package tabs.

## В процессе

- [-] Actions plumbing (privileged path):
  - [x] Добавлен executor: [`actions.Executor`](backend/internal/actions/executor.go:16)
  - [x] Executor подключен к API: [`handleAction()`](backend/internal/api/jobs_handlers.go:62)
  - [-] `omnipkg-helper` реализован (CLI для apt/flatpak/snap): [`cmd/omnipkg-helper`](backend/cmd/omnipkg-helper/main.go:1)
  - [x] Polkit policy/desktop integration для `pkexec`.
  - [ ] Миграция snap actions на snapd `/v2/snaps` + polling изменений (вместо CLI).
  - [x] E2E actions smoke:
    - [x] Install apt/vim через UI → success.
    - [x] Remove apt/vim через UI → success.
    - [x] Update apt/vim через UI → success.
    - [x] Install snap/hello-world через UI → success.
    - [x] Remove snap/hello-world через UI → success.
    - [-] Update snap/hello-world через UI → failed (snap not installed).
    - [x] Install flatpak/org.gnome.Calculator через UI → success.
    - [x] Update flatpak/org.gnome.Calculator через UI → success.
    - [x] Remove flatpak/org.gnome.Calculator через UI → success.

- [-] UI wiring и UX:
  - [x] Install/Remove/Update подключены к API в `PackageView`.
  - [-] Обработка ошибок/стейтов (done), корректный URL-encoding `ref` в роутинге (todo).
  - [-] Catalog UI: селектор секций Snap + пагинация длинных списков.
  - [x] Jobs: лучшее отображение прогресса + tail логов, retry/reconnect.

## Следующие шаги (приоритет)

1. [ ] Polkit policy/desktop integration для `pkexec` (чтобы helper был вызываем из UI).
2. [ ] Миграция snap actions на snapd `/v2/snaps` + polling изменений (вместо CLI).
3. [ ] Snap catalog polish:
   - [ ] sections endpoint в backend (проксирование snapd `/v2/sections`)
   - [ ] UI selector по секциям
4. [ ] APT catalog cache on-disk (sqlite/bbolt) вместо `apt-cache pkgnames` на каждый запрос.
5. [ ] Тесты:
   - [ ] Unit: apt parser fixtures, flatpak parser fixtures, snapd mock responses
   - [ ] Integration best-effort: docker для apt read-only
6. [x] Prod: раздача `frontend/dist` из `omnipkgd` (static/embedded).
7. [ ] Документация: dev-setup + troubleshooting + pkexec/polkit.
8. [ ] UI/UX улучшения:
   - [x] Унификация визуального стиля и замена inline-стилей на общие компоненты/классы.
   - [x] Явные состояния загрузки/пустые списки (skeletons, empty states).
   - [x] Пагинация для Search/Installed/Catalog.
   - [x] Улучшенные ошибки и retry (баннеры, последняя успешная выдача).
   - [x] Jobs UX: компактные карточки, auto-collapse success, полный лог.
   - [x] Package detail: tabs + Copy ref + size/channels.
