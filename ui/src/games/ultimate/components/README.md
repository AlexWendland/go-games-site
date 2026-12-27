Shared pieces for the Ultimate Tic Tac Toe game, used by both `Match.tsx` (live play) and `History.tsx` (replay).

`Board.tsx` exports the board grid (`UltimateBoard`); its `Sector` and `WonSector` sub-components are defined there too.
`utils.ts` holds the game state type (`UltimateState`) and the pure display logic: `statusText` and `turnSecondsLeft` for the player timers.
