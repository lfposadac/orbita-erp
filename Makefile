# Atajos de desarrollo. Requiere Go 1.26+, Node 22+ y Docker.
SHELL := /bin/bash
DB_URL ?= postgres://orbita:orbita@localhost:5432/orbita?sslmode=disable
TEST_DB_URL ?= postgres://orbita:orbita@localhost:5432/orbita_test?sslmode=disable

.PHONY: help db api web mobile seed test test-unit lint security build up down api-types test-web e2e fuzz

help: ## Muestra esta ayuda
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

db: ## Levanta solo PostgreSQL para desarrollo (puerto 5432)
	docker run -d --name orbita-dev-db -p 5432:5432 -e POSTGRES_USER=orbita -e POSTGRES_PASSWORD=orbita -e POSTGRES_DB=orbita postgres:16.6-alpine
	@sleep 3 && docker exec orbita-dev-db createdb -U orbita orbita_test || true

api: ## Corre la API en modo desarrollo
	cd backend && DATABASE_URL=$(DB_URL) JWT_SECRET=$${JWT_SECRET:-dev-secret-cambiar-en-produccion-0123456789} go run ./cmd/api

web: ## Corre el frontend con recarga en caliente (http://localhost:5173)
	npm install && cd frontend && npm run dev

mobile: ## App Expo contra la API local (Expo Go en el teléfono o "w" para web)
	npm install && cd mobile && EXPO_PUBLIC_API_URL=$${EXPO_PUBLIC_API_URL:-http://localhost:8080} npx expo start

seed: ## Crea la empresa demo (demo@orbita.dev / demo-orbita-2026)
	cd backend && DATABASE_URL=$(DB_URL) JWT_SECRET=$${JWT_SECRET:-dev-secret-cambiar-en-produccion-0123456789} go run ./cmd/seed -reset

test: ## Pruebas unitarias + integración contra PostgreSQL
	cd backend && TEST_DATABASE_URL=$(TEST_DB_URL) go test -race -count=1 -timeout 20m ./...

test-unit: ## Solo pruebas que no requieren base de datos
	cd backend && go test -race -timeout 20m ./...

api-types: ## Regenera los tipos de la web y la app desde docs/openapi.yaml
	npm install && npm run api:generate

test-web: ## Pruebas unitarias de la web, la app y el cliente de la API (Vitest)
	npm test -w @orbita/api-client -w orbita-web -w orbita-mobile

e2e: ## Flujo de venta en el navegador contra docker compose (requiere make up y los datos demo)
	cd frontend && npx playwright install chromium && npm run e2e

fuzz: ## Fuzzing de Go (FUZZTIME=20s por prueba)
	./scripts/fuzz.sh

lint: ## go vet + eslint + typecheck + contrato OpenAPI al día
	npm run api:check && npm run typecheck -w @orbita/api-client
	cd backend && go vet ./... && test -z "$$(gofmt -l .)"
	cd frontend && npm run lint && npm run typecheck
	cd mobile && npm run lint && npm run typecheck

security: ## gosec (SAST) + govulncheck (CVE en dependencias)
	cd backend && go run github.com/securego/gosec/v2/cmd/gosec@latest -quiet ./... && go run golang.org/x/vuln/cmd/govulncheck@latest ./...
	cd frontend && node ../scripts/npm-audit.mjs
	cd mobile && node ../scripts/npm-audit.mjs

build: ## Compila backend y frontend
	cd backend && go build -o bin/orbita ./cmd/api
	cd frontend && npm run build

up: ## Levanta todo con Docker (requiere .env)
	docker compose up -d --build

down: ## Detiene los contenedores
	docker compose down
