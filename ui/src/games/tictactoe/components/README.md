Shared presentational components for the Tic Tac Toe game.

`Board.tsx` exports the board grid (`TicTacToeBoard`), the game state type (`TicTacToeState`), and two pure utilities (`findWinningLine`, `statusText`). Both `Match.tsx` (live play) and `History.tsx` (replay) import from here so the board rendering stays consistent.
