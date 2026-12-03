# gamemanager

Maintains the in-memory registry of active lobbies and matches. This is the wiring layer between the game factory (`internal/game`), the lobby lifecycle (`internal/lobby`), and the match lifecycle (`internal/match`).

Start here when tracing how an HTTP request to create or join a game reaches the actual game logic.
