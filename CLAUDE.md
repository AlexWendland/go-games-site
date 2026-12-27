# go-games-site

Go backend (`internal/`, `cmd/server`) serving a React + Tailwind UI (`ui/`). UI design, mobile-first and frontend testing rules are in `.claude/rules/ui.md` and load when you touch files under `ui/`.

## Commands

| Task | Command |
|---|---|
| Go tests (one package, fast) | `go test -race ./internal/game/tictactoe/...` |
| Go tests (all, with race detector) | `go test -race ./...` |
| Go lint (rewrites imports, runs `go mod tidy`) | `make lint` |
| Known vulnerabilities in called code (needs network) | `govulncheck ./...` |
| UI tests (one file, fast) | `cd ui && npx vitest run src/games/topconnectfour/matchView.test.ts` |
| UI tests (all) | `make ui-test` |
| UI type check and lint | `make ui-check` |
| Regenerate code | `make generate` |
| Run for manual testing | `make run-ui-backend` and `make run-ui-frontend` (UI on :5173) |

## Generated code

Never edit these by hand. Change the source, then run `make generate`.

| Generated | Source |
|---|---|
| `internal/api/models.gen.go`, `ui/src/api/types.ts` | `internal/api/openapi.yaml` |
| `internal/db/*.sql.go`, `internal/db/models.go`, `internal/db/db.go` | `internal/db/queries/*.sql`, `internal/db/migrations/*.sql` |

When you change an HTTP endpoint or its payload, update `internal/api/openapi.yaml` in the same change.

## Adding or changing a game

Read `internal/game/README.md` first.

## Before saying a task is done

Run the `verify` skill (`.claude/skills/verify/SKILL.md`).

## Coverage

The `pre-push` hook and CI fail if Go coverage drops below `.coverage-baseline`. After intentionally improving coverage, update that file with the new total from `make coverage-check` in the same PR.
