# omnipkg — план реализации (итерации MVP → polish)

Версии:

* Go: 1.23
* Node: 20 LTS
* Transport: HTTP на `127.0.0.1` + SSE
* Privileged path: `pkexec` + polkit helper (allowlist действий)

Ссылки:

* Архитектура: `docs/architecture.md`
* API контракт: `docs/api.md`

## Итерация 0 — каркас репозитория и dev loop

Цель: получить сборку/запуск backend+frontend, чтобы быстро проверять функциональность.

### Backend

* `backend/go.mod` (module `omnipkg` или `github.com/<org>/omnipkg`).
* `backend/cmd/omnipkgd/main.go`:
  * конфиг: порт, путь к helper, пути к cache dir, log level.
  * bind только `127.0.0.1`.
* `backend/internal/api`:
  * router (например `chi`) + middleware (request id, logging, recovery).
  * JSON helpers, error envelope.
* CORS:
  * В dev режиме разрешить origin `http://localhost:5173`.
  * В prod UI будет раздаваться тем же процессом (см. ниже).

### Frontend

* `frontend/` — Vue 3 + Vite + TypeScript + Pinia + Router.
* Dev proxy: Vite proxy `/api` → `http://127.0.0.1:<port>`.

### Build/Run

* Makefile/Taskfile:
  * `make dev` (2 процесса) или отдельные команды.
  * `make build` (сборка backend, сборка frontend).
* Prod-serving UI:
  * `omnipkgd` раздаёт статические файлы из `frontend/dist` (через `embed` или через директорию).

DoD итерации:

* `GET /api/v1/health` отвечает.
* SPA открывается на `http://127.0.0.1:<port>/` и может дергать `/api/v1/health`.

## Итерация 1 — read-only функции (поиск, details, installed)

Цель: MVP UX без установок.

### Providers: общие правила

* Все вызовы CLI через `exec.CommandContext`.
* Таймауты:
  * Search: 5–10s
  * Get details: 10–20s
  * ListInstalled: 10–20s
* Parse строго, но tolerant (пропускать неизвестные поля).
* Нормализация в `Package` выполняется в provider.
* Merge installed делается в слое сервиса/агрегатора, используя кэш installed по источникам.

### APT provider (CLI)

Команды:

* Search: `apt-cache search <q>`
* Details: `apt-cache show <pkg>`
* Installed: `dpkg-query -W --showformat='${Package}\t${Version}\n'`

Парсинг:

* search: строка `name - summary` (первый ` - ` как разделитель).
* show: deb-control формат `Key: Value` + многострочные поля (Description).

Нормализация:

* `ref` = package name
* `id` = package name
* `versionAvailable` = Version (candidate best-effort)
* `homepage` из Homepage
* `publisher` = Maintainer (если есть)

### Flatpak provider (CLI)

Команды:

* Remotes: `flatpak remotes --columns=name`
* Search: `flatpak search <q>` и если доступно `--columns=application,name,description,version,branch,remotes`
* Installed: `flatpak list --columns=application,name,description,version,branch,origin`
* Details:
  * установленное: `flatpak info <appId>`
  * доступное: `flatpak remote-info <remote> <appId>` (если нужен remote)

Парсинг:

* Для tabular output использовать `--columns=...` и делить по табам/2+ пробелам (проверить реально).
* `metadata.remote` = origin/remotes

Нормализация:

* `ref` = applicationId (или `ref` из remote-ls позже)
* `id` = applicationId
* `name` = Name колонка, fallback = applicationId

### Snap provider (snapd HTTP по UNIX socket)

Клиент:

* `http.Client` с transport, dial по unix socket `/run/snapd.socket`.
* Обёртка: методы `Find`, `Sections`, `InstalledSnaps`, `Change`.

Read-only endpoints:

* Find: `GET /v2/find?q=<query>`
* Installed: `GET /v2/snaps`
* Details: `GET /v2/find?name=<snapname>`
* Sections: `GET /v2/sections` (нужен для Catalog в след. итерации)

Нормализация:

* `ref` = snap name
* `id` = snap id или name (если id есть — лучше id)
* `publisher` = publisher/owner/display-name (best-effort)
* `homepage` = website
* `metadata` включает `channels` (для update/install выбор), `confinement`, `grade`, `commonIds`.

### API слой

* `GET /api/v1/search`:
  * параллельно дергает providers по `sources`.
  * применяет merge installed.
  * сортирует и режет по limit/offset.
* `GET /api/v1/package/{source}/{ref}`:
  * provider.Get + merge installed.
* `GET /api/v1/installed`:
  * собирает union всех источников.

### UI

Экраны:

* Global Search (debounce через `@vueuse/core`).
* Package Details.
* Installed.

Pinia stores:

* `sourcesStore` — список доступных источников.
* `searchStore` — query/filters/results.
* `packageStore` — details cache per (source,ref).
* `installedStore` — список установленного.

DoD итерации:

* Поиск по всем доступным источникам отдаёт карточки.
* Details показывают `description`.
* Installed экран показывает объединённый список с версиями.

## Итерация 2 — Catalog (all packages)

Цель: большие списки + виртуализация в UI.

### APT catalog

* Источник: `apt-cache pkgnames`.
* Стратегия:
  * собрать список имён в on-disk cache.
  * отдавать страницами по `prefix` и `offset/limit`.
  * details (summary/description/versionAvailable) грузить лениво через `GET package`.

Схема кэша (sqlite):

* `apt_pkgnames(name TEXT PRIMARY KEY)`
* meta key-value (`updated_at`).

### Flatpak catalog

* `flatpak remotes` для выбора remote.
* `flatpak remote-ls <remote> --app --columns=application,name,description,version,branch,ref`
* Кэшировать per-remote.

### Snap catalog

* `GET /v2/sections` и UI selector.
* Browse:
  * `section=<sec>` + `name=<prefix>*`.
* Дополнительно: `q` как обычный поиск.

### UI

* Catalog tabs: APT/Snap/Flatpak.
* Виртуализация: `vue-virtual-scroller` или аналог.
* Для APT: список имён; по клику — запрос details.
* Для Snap: кнопки A..Z меняют prefix.

DoD итерации:

* APT каталог пролистывается и детали грузятся по клику.
* Flatpak показывает приложения выбранного remote.
* Snap секции + A..Z prefix browsing работает.

## Итерация 3 — Actions + Jobs + SSE

Цель: install/remove/update с прогрессом и логами.

### Job manager

* Очередь + ограничение параллелизма (по умолчанию 1–2).
* Job хранит ring-buffer логов.
* SSE broadcaster:
  * clients subscribe.
  * события `job.created`, `job.updated`, `job.log`, `job.finished`.

### Privileged helper

* Отдельный бинарь (например `omnipkg-helper`).
* Запускается `pkexec`.
* Принимает строго типизированные аргументы:
  * `--action` (allowlist)
  * `--source` (apt|flatpak|snap)
  * `--ref`
  * `--json-options`

APT actions:

* install: `apt-get install -y <pkg>`
* remove: `apt-get remove -y <pkg>`
* update: `apt-get install -y --only-upgrade <pkg>`

Flatpak actions:

* install: `flatpak install -y <remote> <appId>`
* remove: `flatpak uninstall -y <appId>`
* update: `flatpak update -y <appId>`

Snap actions:

* `POST /v2/snaps/<name>` с action.
* Если async → polling `GET /v2/changes/<id>` до финала.

### UI Jobs/Progress

* Панель текущих jobs.
* История последних N.
* Для каждой операции — прогресс + tail логов.
* Actions на details page: Install/Remove/Update.

DoD итерации:

* Любой install/remove/update стартует job, виден прогресс и логи.
* Ошибки отображаются в UI читабельно (message + tail stderr).

## Итерация 4 — polish

* i18n (ru/en) для UI.
* Улучшение нормализации:
  * Snap channel selector.
  * Flatpak runtime/runtime deps block.
  * APT dependencies best-effort.
* Иконки:
  * Snap iconUrl.
  * Flatpak/appstream позже.
* Улучшение кэшей:
  * background refresh.
  * eviction.
* UX:
  * skeleton loaders.
  * пустые состояния.
  * retry на сетевые/временные ошибки.

## Тесты

Unit:

* APT parser: search/show fixtures.
* Flatpak parser: list/remote-ls fixtures.
* Snap client: mock HTTP server responses.

Integration (best-effort):

* Docker image для APT read-only команд.
* Для snap/flatpak — моками.

