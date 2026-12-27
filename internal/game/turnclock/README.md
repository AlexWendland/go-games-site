# turnclock

Shared move timer for games where a player has a fixed time to act.

Each game owns a `turnclock.Clock`. In `Initialize` it calls `Attach` with the match's scheduler, then
`StartTurn` whenever a new turn begins (and `Stop` when the game ends). When a turn runs out the match
calls the game's `HandleTimedEvent` with the turn's event ID; the game checks `IsCurrentTurn` and then
decides what happens to the player (a random legal move, losing the game, and so on). That decision
stays in each game, because it is different for every game.

`DeadlineUnix` is sent to clients so they can show a countdown; clients correct for their own clock
using the `server_now_unix` field each game sends with its state.

Event IDs count turns rather than naming players, so a timer that fires after its turn has ended is
always recognised as stale, even when the same player acts twice in a row.
