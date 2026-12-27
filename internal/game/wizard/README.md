# wizard

Backend for the Wizard trick-taking card game. It follows the official Amigo rules (version 3.0, <https://blog.amigo-spiele.de/content/ap/rule/06900-GB-AmigoRule.pdf>), with three optional house rules chosen in the lobby settings (`houseRules` in `settings.go`).

- `game.go` adapts the game to the `match.Game` interface: moves, the per-player views, save/restore and the move timer (via `internal/game/turnclock`).
- `logic.go` holds the rules: `wizardLogic` runs the game, `gameRound` one round, `biddingRound` the bids and `trick` a single trick.
- `cards.go` explains how cards are encoded as integers.

When a player runs out of time a random legal move is made for them (`makeAutomaticMove`).

The saved state (`saveState`) differs from what players see (`publicState`), so the history page works from the saved form.
