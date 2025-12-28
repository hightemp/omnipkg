# omnipkgd API v1 (REST + SSE)

База: `http://127.0.0.1:<port>` (по умолчанию порт задаётся конфигом `omnipkgd`).

* Все ответы JSON, кроме SSE.
* Ошибки нормализованы.

## Общие типы

### ErrorResponse

```json
{
  "error": {
    "code": "string",
    "message": "string",
    "details": {}
  }
}
```

### Source

`apt | snap | flatpak`

### Package (DTO)

```json
{
  "id": "string",
  "source": "apt",
  "name": "string",
  "ref": "string",
  "summary": "string",
  "description": "string",
  "versionAvailable": "string",
  "versionInstalled": "string",
  "installed": true,
  "sizeDownload": 0,
  "homepage": "string",
  "license": "string",
  "publisher": "string",
  "metadata": {},
  "iconUrl": "string"
}
```

Примечания:

* Поля `versionAvailable`, `versionInstalled`, `sizeDownload`, `homepage`, `license`, `publisher`, `iconUrl` могут быть `null`.
* В списках (search/catalog/installed) допускается отдавать `description` пустой строкой и подгружать его через details.

### SearchResult

```json
{
  "items": [],
  "totalApprox": 123,
  "sourcesUsed": ["apt", "snap", "flatpak"]
}
```

### Job

```json
{
  "id": "string",
  "action": "install",
  "source": "apt",
  "ref": "curl",
  "state": "running",
  "progress": 42,
  "createdAt": "2025-01-01T00:00:00Z",
  "startedAt": "2025-01-01T00:00:01Z",
  "finishedAt": null,
  "error": null,
  "logTail": [
    {"ts": "2025-01-01T00:00:02Z", "stream": "stdout", "line": "..."}
  ]
}
```

## Endpoints

### Health

`GET /api/v1/health`

200:

```json
{ "status": "ok" }
```

### Sources

`GET /api/v1/sources`

200:

```json
{
  "sources": [
    {
      "source": "apt",
      "available": true,
      "version": "string",
      "details": {}
    }
  ]
}
```

`details` — диагностическая информация (например, найденные бинарники, ошибка подключения к snapd).

### Global Search

`GET /api/v1/search`

Query params:

* `q` (string, required)
* `sources` (string, optional) — CSV: `apt,snap,flatpak`
* `installedOnly` (bool, optional)
* `availableOnly` (bool, optional)
* `sort` (string, optional) — `relevance|name` (default `relevance`)
* `limit` (int, optional) — default 50, max 200
* `offset` (int, optional) — default 0

200: `SearchResult`

Ошибки:

* 400 — пустой `q` или некорректные параметры.

### Package Details

`GET /api/v1/package/{source}/{ref}`

Path params:

* `source`: `apt|snap|flatpak`
* `ref`: string (URL-encoded)

200: `Package` (полные поля; `description` должен быть заполнен best-effort).

### Installed

`GET /api/v1/installed`

Query params:

* `sources` (string, optional) — CSV
* `q` (string, optional) — текстовый фильтр по name/summary
* `limit` (int, optional)
* `offset` (int, optional)

200:

```json
{ "items": [], "totalApprox": 123, "sourcesUsed": [] }
```

### Catalog

`GET /api/v1/catalog/{source}`

Query params (общие):

* `q` (string, optional) — поиск внутри каталога
* `limit` (int, optional)
* `offset` (int, optional)

#### APT catalog

`GET /api/v1/catalog/apt`

Доп. params:

* `prefix` (string, optional) — например `a` для имён на `a...`

Ответ: список **кратких** карточек (в MVP может содержать только `name/ref/source/installed/versionInstalled`, а детали через details endpoint).

#### Flatpak catalog

`GET /api/v1/catalog/flatpak`

Доп. params:

* `remote` (string, optional) — например `flathub` или `all`

`metadata` в элементах должен включать минимум `remote`, `branch` и `ref` (если есть).

#### Snap catalog

`GET /api/v1/catalog/snap`

Доп. params:

* `section` (string, optional)
* `prefix` (string, optional) — например `a` (backend конвертирует в `name=a*`)
* `scope` (string, optional) — например `wide`

Примечание: обычный поисковый `q` работает одновременно с `section`.

### Jobs

`GET /api/v1/jobs/{jobId}`

200: `Job`

`GET /api/v1/jobs?limit=&offset=`

200:

```json
{ "items": [/* Job */], "totalApprox": 10 }
```

`POST /api/v1/jobs/{jobId}/cancel`

200:

```json
{ "ok": true }
```

### Actions

`POST /api/v1/actions/install`

Body:

```json
{
  "source": "apt",
  "ref": "curl",
  "options": {}
}
```

200:

```json
{ "jobId": "string" }
```

`POST /api/v1/actions/remove` — аналогично.

`POST /api/v1/actions/update` — аналогично.

Опции по источникам (MVP):

* apt: `{"purge": false}` (optional)
* flatpak: `{"remote": "flathub"}` (install), `{"branch": "stable"}` (optional)
* snap: `{"channel": "stable"}` (optional)

## SSE

`GET /api/v1/events`

* Content-Type: `text/event-stream`
* UI открывает одно соединение и получает события по всем jobs.

События (event name → data JSON):

* `job.created` → `{ job: Job }`
* `job.updated` → `{ job: Job }`
* `job.log` → `{ jobId: string, ts: string, stream: "stdout"|"stderr", line: string }`
* `job.finished` → `{ job: Job }`

Рекомендация: `job.updated` может приходить батчами (не чаще N раз/сек) для снижения нагрузки.

