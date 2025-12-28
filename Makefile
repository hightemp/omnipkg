.PHONY: dev-backend dev-frontend build-backend build-helper build-frontend build test

OMNIPKGD_ADDR ?= 127.0.0.1:9761

dev-backend:
	cd backend && OMNIPKGD_ADDR=$(OMNIPKGD_ADDR) OMNIPKGD_DEV_CORS=1 go run ./cmd/omnipkgd

dev-frontend:
	cd frontend && npm run dev

build-backend:
	cd backend && go build -o ../dist/omnipkgd ./cmd/omnipkgd

build-helper:
	cd backend && go build -o ../dist/omnipkg-helper ./cmd/omnipkg-helper

build-frontend:
	cd frontend && npm run build

build: build-backend build-helper build-frontend

test:
	cd backend && go test ./...
	cd frontend && npm run typecheck
