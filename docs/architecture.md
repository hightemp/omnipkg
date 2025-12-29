# omnipkg — архитектура (MVP)

## Цели

`omnipkg` — локальный UI для управления пакетами из APT, Snap и Flatpak через единый API.

* `omnipkgd` (Go) работает от пользователя, слушает только localhost.
* Привилегированные операции (install/remove/update) выполняются через helper, запущенный `pkexec` и ограниченный allowlist-ом действий.
* UI (Vue 3 SPA) общается только с `omnipkgd` по REST + SSE.

## Компоненты и потоки

```mermaid
flowchart LR
  UI[Vue SPA] -->|REST| D[omnipkgd]
  UI -->|SSE events| D

  D --> JM[Job manager]
  D --> P[Providers]
  P --> A[APT CLI]
  P --> F[Flatpak CLI]
  P --> S[Snapd UNIX socket]

  JM --> H[Privileged helper via pkexec]
  H --> A2[apt-get]
  H --> F2[flatpak]
  H --> S2[snapd socket]
```

### Важные принципы

* **Безопасность**: никаких shell-строк. Только `exec.CommandContext` с аргументами.
* **Минимум прав**: чтение метаданных/поиск делаем без root, где возможно.
* **Деградация**: источники включаются автоматически по детекции бинарей/демона; UI скрывает недоступные вкладки/фильтры.
* **Производительность**: большие каталоги отдаются постранично; на бэкенде используются on-disk кэши.

## Детекция источников

Источник считается доступным, если:

* APT: есть `apt-cache`, `dpkg-query`, `apt-get` в PATH.
* Flatpak: есть `flatpak` в PATH.
* Snap: существует `/run/snapd.socket` и запрос к snapd успешен.

`GET /api/v1/sources` возвращает `available: true|false` и диагностическую информацию (например, версии, ошибка подключения).

## Репозитории и источники пакетов

Где редактируются источники для каждого менеджера:

* **APT**:
  * Основной файл: `/etc/apt/sources.list`
  * Дополнительные списки: `/etc/apt/sources.list.d/*.list`
  * После изменений обычно требуется `sudo apt-get update`.
* **Flatpak**:
  * Источники задаются через remotes: `flatpak remotes`, `flatpak remote-add`, `flatpak remote-modify`, `flatpak remote-delete`.
  * Для разработки удобно использовать `flathub`, но можно добавить локальный/корпоративный remote.
* **Snap**:
  * Стандартно используется централизованный Snap Store; “списка репозиториев” как у APT нет.
  * Для корпоративных сценариев используются Brand Store/Proxy Store (настройки snapd), см. документацию snapd.

## Нормализованные DTO

### Package

Единый объект, который UI использует во всех списках.

* `id`: string — уникален в рамках `source`.
* `source`: apt | snap | flatpak
* `name`: string
* `ref`: string — то, что нужно для установки (apt package name, snap name, flatpak appId/ref)
* `summary`: string
* `description`: string
* `versionAvailable`: string|null
* `versionInstalled`: string|null
* `installed`: boolean
* `sizeDownload`: number|null
* `homepage`: string|null
* `license`: string|null
* `publisher`: string|null
* `metadata`: object — source-specific
* `iconUrl`: string|null

### SearchResult

* `items: Package[]`
* `totalApprox?: number`
* `sourcesUsed: string[]`

### Job

* `id: string`
* `action: install|remove|update`
* `source: apt|snap|flatpak`
* `ref: string`
* `state: queued|running|success|failed|canceled`
* `progress: number` — 0..100 (best-effort)
* `createdAt, startedAt, finishedAt: string` — RFC3339
* `error?: { code: string, message: string, details?: object }`
* `logTail: { stream: stdout|stderr, line: string, ts: string }[]`

## Merge логика installed/status

Чтобы проставить `installed/versionInstalled` в выдаче поиска и каталога:

* `omnipkgd` периодически (TTL) обновляет кэш установленного по каждому источнику.
* На выдаче `search` и `catalog` выполняется merge: если `ref` найден в `installedIndex[source]`, то `installed=true` и `versionInstalled` берётся из кэша.
* В MVP сопоставление делаем строго по ключу источника:
  * APT: package name
  * Flatpak: applicationId
  * Snap: snap name

## Providers (контракт)

Provider отвечает за read-only методы и за формирование запросов на действия.

* `Search(ctx, query, opts) -> []Package`
* `Get(ctx, ref) -> Package`
* `ListInstalled(ctx, opts) -> []Package`
* `ListAll(ctx, opts) -> Page[PackageSummary]`
* `Install/Remove/Update(ctx, ref, opts) -> JobSpec`

`JobSpec` описывает, как выполнить действие (например, запустить helper с конкретным allowlisted subcommand).

## Кэши и хранение

Минимальный набор кэшей:

* installed cache (in-memory):
  * TTL по источнику (например 10–30 секунд) для UI responsive.
* APT catalog cache (on-disk sqlite):
  * таблица `apt_pkgnames(name TEXT PRIMARY KEY)` + `meta(updated_at)`.
  * обновление по таймеру или по ручному refresh.
* Flatpak catalog cache (on-disk sqlite):
  * таблица per-remote `flatpak_remote_ls(remote, appId, name, summary, version, branch, ref)`.
* Snap sections cache (in-memory):
  * TTL (например 1 час).

## Job система

### Состояния

`queued -> running -> success|failed|canceled`

### Логи

* job хранит ring-buffer последних N строк stdout/stderr.
* UI получает лог через SSE события `job.log` и через `GET /api/v1/jobs/{id}` (tail).

### Отмена

* `POST /api/v1/jobs/{id}/cancel`
* Для CLI: `CommandContext` + kill process group.
* Для Snap changes: best-effort cancel через snapd (если поддержано), иначе помечаем canceled и перестаём poll.

### Прогресс

* APT/Flatpak: псевдо-прогресс (0, 10 после старта, 90 при завершении команды, 100 на success) + живые строки.
* Snap: маппинг snapd change tasks в процент (best-effort).

## Привилегированный helper (pkexec)

### Назначение

Helper запускается через `pkexec` только для allowlisted действий:

* `apt.install`, `apt.remove`, `apt.update`
* `flatpak.install`, `flatpak.remove`, `flatpak.update`
* `snap.install`, `snap.remove`, `snap.update`

### Модель вызова

`omnipkgd` стартует job и запускает:

* `pkexec omnipkg-helper --action <...> --ref <...> --options-json <...>`

Helper:

* валидирует `action`, `ref` и `options` (строгая схема)
* выполняет фиксированную команду (apt-get/flatpak) или snapd request
* транслирует stdout/stderr как есть (для UI)
* возвращает код завершения и краткий JSON result на stdout в конце (опционально)

### Polkit policy (пример)

Ниже минимальный шаблон policy для `pkexec`. Обратите внимание на путь к бинарю — он должен совпадать с фактическим местом установки.

```xml
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE policyconfig PUBLIC
  "-//freedesktop//DTD PolicyKit Policy Configuration 1.0//EN"
  "http://www.freedesktop.org/standards/PolicyKit/1/policyconfig.dtd">
<policyconfig>
  <action id="com.omnipkg.helper">
    <description>Run omnipkg privileged helper</description>
    <message>Authentication is required to manage packages</message>
    <defaults>
      <allow_any>no</allow_any>
      <allow_inactive>no</allow_inactive>
      <allow_active>auth_admin_keep</allow_active>
    </defaults>
    <annotate key="org.freedesktop.policykit.exec.path">/usr/local/bin/omnipkg-helper</annotate>
    <annotate key="org.freedesktop.policykit.exec.allow_gui">true</annotate>
  </action>
</policyconfig>
```

Шаги установки (пример для локальной разработки):

1. Установить helper: `sudo install -m 0755 dist/omnipkg-helper /usr/local/bin/omnipkg-helper`
2. Установить policy: `sudo install -m 0644 packaging/polkit/com.omnipkg.helper.policy /usr/share/polkit-1/actions/com.omnipkg.helper.policy`
3. При необходимости перезапустить polkit: `sudo systemctl restart polkit`
4. Если helper установлен не в PATH, задать `OMNIPKGD_HELPER_PATH` в окружении `omnipkgd`.

## Ошибки и маппинг

* HTTP ошибки нормализуются как `{ error: { code, message, details } }`.
* Для CLI ошибок `details` включает `exitCode`, `stderrTail`.
* Для snapd ошибок — `status`, `kind`, `message` из snapd response.
