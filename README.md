# omnipkg

Локальный UI (Vue 3) + Go daemon для APT/Snap/Flatpak.

Документация:

* Архитектура: [`docs/architecture.md`](docs/architecture.md)
* API контракт: [`docs/api.md`](docs/api.md)
* План реализации: [`plans/implementation-plan.md`](plans/implementation-plan.md)

## Dev setup

Требования:

* Go 1.23+
* Node 20+ (у вас Node 22 ок)

### Backend

```bash
make dev-backend
```

Проверка:

```bash
curl -s http://127.0.0.1:9761/api/v1/health
curl -s http://127.0.0.1:9761/api/v1/sources | jq
```

### Frontend

```bash
cd frontend && npm install
make dev-frontend
```

Открыть: `http://localhost:5173`

