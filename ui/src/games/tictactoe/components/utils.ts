export type TicTacToeState = {
  board: string[];
  current_player: "x" | "o";
  status: "open" | "finished";
  winner: "x" | "o" | "draw" | "";
  turn_deadline_unix: number;
  server_now_unix?: number;
};

const WIN_LINES = [
  [0, 1, 2],
  [3, 4, 5],
  [6, 7, 8],
  [0, 3, 6],
  [1, 4, 7],
  [2, 5, 8],
  [0, 4, 8],
  [2, 4, 6],
];

export function findWinningLine(board: string[], winner: string): number[] {
  if (!winner || winner === "draw") return [];
  for (const line of WIN_LINES) {
    if (line.every((i) => board[i] === winner)) return line;
  }
  return [];
}

export function statusText(
  state: TicTacToeState,
  positionNames: Record<number, string>,
): string {
  if (state.status === "finished") {
    if (state.winner === "draw") return "Draw!";
    const winnerPosition = state.winner === "x" ? 0 : 1;
    const winnerName = positionNames[winnerPosition] ?? state.winner.toUpperCase();
    return `${winnerName} wins!`;
  }
  const activePosition = state.current_player === "x" ? 0 : 1;
  const activeName = positionNames[activePosition] ?? state.current_player.toUpperCase();
  return `${activeName}'s turn`;
}
