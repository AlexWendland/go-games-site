.DEFAULT_GOAL := build

# One-off developer setup: install code generators at the versions used for the committed generated code
setup:
	go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.8.0
	git update-index --assume-unchanged ui/dist/.gitkeep

.PHONY: setup fmt vet lint test coverage coverage-check build run clean ui-build ui-dev ui-check ui-test generate run-ui-backend run-ui-frontend docker-build

# Frontend
ui-build:
	cd ui && npm run build

# Type-check and lint the frontend without a full build
ui-check:
	cd ui && npx tsc --noEmit
	cd ui && npm run lint

# Run the frontend unit and component tests
ui-test:
	cd ui && npm test

#   Run backend only, expecting frontend on :5173 (ui-dev mode)
run-ui-backend: build
	GAMES_PRODUCTION=false \
	GAMES_BASE_URL=http://localhost:8080 \
	GAMES_ALLOWED_ORIGINS=http://localhost:5173 \
	./bin/server

#   Run frontend dev server; Vite proxies /api to BACKEND_URL (default :8080)
run-ui-frontend:
	cd ui && BACKEND_URL=$${BACKEND_URL:-http://localhost:8080} npm run dev

# Code generation
generate: ui-build
	sqlc generate
	oapi-codegen --config oapi-codegen.yaml internal/api/openapi.yaml
	cd ui && npx openapi-typescript ../internal/api/openapi.yaml -o src/api/types.ts

# Go formatting
fmt:
	fd -e go --exec goimports -w
	go fmt ./...

# Go linting
lint: fmt
	go vet ./...
	go mod tidy
	golangci-lint run ./...

# Tests
test:
	go test ./...

# Generate coverage.out and print total coverage
coverage:
	go test -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | grep total

# Fail if total coverage is below the value in .coverage-baseline
coverage-check:
	go test -coverprofile=coverage.out ./...
	@COVERAGE=$$(go tool cover -func=coverage.out | grep total | awk '{gsub(/%/, "", $$3); print $$3}'); \
	BASELINE=$$(cat .coverage-baseline); \
	echo "Coverage: $${COVERAGE}%  Baseline: $${BASELINE}%"; \
	awk "BEGIN { exit ($${COVERAGE} + 0.05 < $${BASELINE}) ? 1 : 0 }" || \
	  { echo "Coverage dropped below baseline — run 'make coverage' to investigate"; exit 1; }

# Build (requires ui/dist to exist)
build: ui-build generate
	go build -o bin/server ./cmd/server


# Run everything off the same server (production-like)
run: build
	GAMES_PRODUCTION=false \
	GAMES_BASE_URL=http://localhost:8080 \
	GAMES_ALLOWED_ORIGINS=http://localhost:8080 \
	./bin/server

# Build and test the docker image locally
docker-build:
	docker build -t go-games-site:local .

# Clean build artifacts
clean:
	go clean
	rm -rf bin/ ui/dist/
	mkdir ui/dist
	touch ui/dist/.gitkeep
	rm -f games.db*
