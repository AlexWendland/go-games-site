import type { TopConnectFourState } from "./types";

export type MatchView = {
  isHistoryMode: boolean;
  winningLine: [number, number][];
  availableMoves: [number, number][];
  showConnected: boolean;
  playerToMove: number | null; // null when no one can move: game over, viewing history, or no state yet
};

/**
 * Decides what the match page shows for the move being viewed, so the page
 * looks different when scrubbing back through history than when on the live move.
 * Pass null before the first state arrives from the server; it is shown as the live move of an empty game.
 */
export function matchView(state: TopConnectFourState | null, displayedMove: number): MatchView {
  if (state === null) {
    return { isHistoryMode: false, winningLine: [], availableMoves: [], showConnected: true, playerToMove: null };
  }
  const isHistoryMode = displayedMove < state.current_move;
  const isLive = !isHistoryMode && state.status === "open" && state.winner < 0;
  return {
    isHistoryMode,
    winningLine: state.winner >= 0 && !isHistoryMode ? state.winning_line : [],
    availableMoves: isHistoryMode ? [] : state.available_moves,
    showConnected: !isHistoryMode,
    playerToMove: isLive ? state.current_move % state.num_players : null,
  };
}

/**
 * Returns the one-line status shown above the board, e.g. whose turn it is,
 * who won, or which earlier move is being viewed.
 */
export function statusText(
  state: TopConnectFourState | null,
  displayedMove: number,
  positionNames: Record<number, string>,
): string {
  if (state === null) return "Loading…";
  if (displayedMove < state.current_move) return `Viewing move ${displayedMove} of ${state.current_move}`;
  const nameOf = (position: number) => positionNames[position] ?? `Player ${position + 1}`;
  if (state.winner >= 0) return `${nameOf(state.winner)} wins!`;
  if (state.available_moves.length === 0) return "Draw!";
  return `${nameOf(state.current_move % state.num_players)}'s turn`;
}
