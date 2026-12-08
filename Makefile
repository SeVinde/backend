# SeVinde – comenzi de la rădăcina repo-ului backend. Țintele *-admin au nevoie de github.com/SeVinde/admin
# clonat în admin/. Ținte detaliate: backend/Makefile, admin/package.json. Aplicația mobilă: github.com/SeVinde/mobile.

export GOTOOLCHAIN ?= local
GO      ?= go
NPM     ?= npm

.PHONY: help test test-backend test-admin lint build build-backend build-admin \
        dev-backend dev-admin seed docker-up docker-down ci

help: ## Listează țintele disponibile
	@grep -hE '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*## "}{printf "  %-14s %s\n", $$1, $$2}'

test: test-backend test-admin ## Rulează testele (backend + admin)

test-backend: ## go test -race ./... (backend)
	cd backend && $(GO) test -race ./...

test-admin: admin/node_modules ## vitest (admin)
	cd admin && $(NPM) test

lint: admin/node_modules ## gofmt + go vet, eslint (ca în CI)
	$(MAKE) -C backend lint
	cd admin && $(NPM) run lint

build: build-backend build-admin ## Construiește API-ul și admin-ul

build-backend: ## Binarele server + seed în backend/bin
	$(MAKE) -C backend build

build-admin: admin/node_modules ## admin/dist
	cd admin && $(NPM) run build

dev-backend: ## API pe :8080 (SQLite), cu backend/.env
	@test -f backend/.env || cp backend/.env.example backend/.env
	$(MAKE) -C backend run

dev-admin: admin/node_modules ## Vite dev server pe :5173/admin (proxy către :8080)
	cd admin && $(NPM) run dev

seed: ## Populează baza de date locală cu datele demo
	@test -f backend/.env || cp backend/.env.example backend/.env
	$(MAKE) -C backend seed

docker-up: ## PostgreSQL + API + admin în Docker (http://localhost:8080)
	docker compose up --build

docker-down: ## Oprește containerele Docker
	docker compose down

ci: lint test build ## Aproximează local pipeline-ul CI (fără Docker)

admin/node_modules: admin/package-lock.json
	cd admin && $(NPM) ci --no-audit --no-fund
	@touch admin/node_modules
