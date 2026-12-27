# game

Each subdirectory is one game's rules, independent of networking and storage. The lobby (`internal/lobby`) and match (`internal/match`) packages drive a game only through two interfaces, so a game never touches HTTP, WebSockets or the database.

Start with `registry.go`, then read `tictactoe/` as the smallest complete example.

## Adding a game

A new game touches these places:

1. `internal/game/<name>/` — a `Settings` type implementing `lobby.GameSettings` (`internal/lobby/room.go`) and a `Game` type implementing `match.Game` (`internal/match/match.go`), with `NewSettings()` and `NewGame(settings json.RawMessage)` constructors.
2. `internal/game/registry.go` — add the game under its type name. This name is the game's id everywhere else.
3. `ui/src/games/<name>/` — `SettingsPanel.tsx`, `Match.tsx` and `History.tsx`, using the props types in `ui/src/games/types.ts`.
4. `ui/src/games.ts` — add a `GameConfig` entry whose `id` matches the registry name.

The OpenAPI spec does not list games: settings and moves are opaque JSON, so it needs no change.

## Timers

Games are timer driven. A game schedules its own events through the `domain.EventScheduler` passed to `Initialize`, and must resolve a player's turn when its timer fires (`HandleTimedEvent`).
