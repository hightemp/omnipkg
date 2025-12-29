.PHONY: dev-backend dev-frontend build-backend build-helper build-frontend build test install-helper install-polkit install-privileged

OMNIPKGD_ADDR ?= 127.0.0.1:9761

dev-backend:
	cd backend && OMNIPKGD_HELPER_PATH=/usr/local/bin/omnipkg-helper OMNIPKGD_USE_PKEXEC=1 OMNIPKGD_ADDR=$(OMNIPKGD_ADDR) OMNIPKGD_DEV_CORS=1 go run ./cmd/omnipkgd

dev-frontend:
	cd frontend && npm run dev

build-backend: build-frontend
	cd backend && go build -o ../dist/omnipkgd ./cmd/omnipkgd

build-helper:
	cd backend && go build -o ../dist/omnipkg-helper ./cmd/omnipkg-helper

build-frontend:
	cd frontend && npm run build

build: build-backend build-helper build-frontend

test:
	cd backend && go test ./...
	cd frontend && npm run typecheck

install-helper: build-helper
	sudo install -m 0755 dist/omnipkg-helper /usr/local/bin/omnipkg-helper

install-polkit:
	sudo install -m 0644 packaging/polkit/com.omnipkg.helper.policy /usr/share/polkit-1/actions/com.omnipkg.helper.policy

install-privileged: install-helper install-polkit
