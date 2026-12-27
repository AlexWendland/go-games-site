import type { WizardSaveState } from "./types";

/** The parts of the Wizard game state that the status line depends on. */
export type StatusFields = {
  winners: number[];
  current_player: number;
  round_state: string;
  trump_to_be_set: boolean;
  round_number: number;
  max_round_number: number;
  current_trick_number: number;
};

/**
 * Returns the one-line status shown above the Wizard table: who won, or what
 * the current player has to do next.
 */
export function statusText(state: StatusFields, positionNames: Record<number, string>): string {
  if (state.winners.length === 1) {
    return `${positionNames[state.winners[0]] ?? `Player ${state.winners[0] + 1}`} wins!`;
  }
  if (state.winners.length > 1) {
    return `Tie: ${state.winners.map((winner) => positionNames[winner] ?? `P${winner + 1}`).join(", ")}`;
  }
  const currentName = positionNames[state.current_player] ?? `Player ${state.current_player + 1}`;
  if (state.round_state === "bidding") {
    const action = state.trump_to_be_set ? "chooses trump" : "bids";
    return `Round ${state.round_number}/${state.max_round_number} — ${currentName} ${action}`;
  }
  if (state.round_state === "trick") {
    return `Round ${state.round_number}, trick ${state.current_trick_number} — ${currentName} plays`;
  }
  return `Round ${state.round_number} over`;
}

/** Formats one player's round on the score sheet: the score, e.g. "+30", and bid/won, e.g. "1/1". */
export function formatRoundResult(result: { bid: number; tricks_won: number; score: number }): { score: string; bidWon: string } {
  return {
    score: result.score > 0 ? `+${result.score}` : `${result.score}`,
    bidWon: `${result.bid}/${result.tricks_won}`,
  };
}

const TOTAL_CARDS = 60;

export type HistorySummary = {
  numPlayers: number;
  roundsPlayed: number;
  scores: Record<number, number>;
  winners: number[];
};

/** Works out what the history page shows from a saved game: totals, rounds played and, once finished, the winners. */
export function historySummary(save: WizardSaveState): HistorySummary {
  const players = Array.from({ length: save.num_players }, (_, player) => player);
  const roundsOf = (player: number) => Object.values(save.score_sheet?.[player] ?? {});
  const scores = Object.fromEntries(
    players.map((player) => [player, roundsOf(player).reduce((total, result) => total + result.score, 0)]),
  );
  const isFinished = save.current_round > TOTAL_CARDS / save.num_players;
  const best = Math.max(...players.map((player) => scores[player]));
  return {
    numPlayers: save.num_players,
    roundsPlayed: roundsOf(0).length,
    scores,
    winners: isFinished ? players.filter((player) => scores[player] === best) : [],
  };
}
