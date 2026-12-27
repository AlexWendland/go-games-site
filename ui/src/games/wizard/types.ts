export type RoundResult = {
  bid: number;
  tricks_won: number;
  score: number;
};

/** One player's results, keyed by round number. */
export type ScoreSheet = Record<number, Record<number, RoundResult>>;

/** The state the server sends to a player or spectator during a match. */
export type WizardState = {
  score_sheet: ScoreSheet;
  winners: number[];
  scores: Record<number, number>;
  round_number: number;
  max_round_number: number;
  round_state: "bidding" | "trick" | "round_over";
  round_bids: Record<number, number>;
  trick_count: Record<number, number>;
  trump_card: number;
  trump_suit: number;
  trump_to_be_set: boolean;
  current_player: number;
  current_trick: Record<number, number>;
  current_trick_number: number;
  current_leading_player: number;
  // Only filled in for the player the state was sent to:
  visible_cards: Record<number, number[]>;
  playable_cards: number[];
  valid_bids: number[];
  turn_deadline_unix: number;
  time_per_move: number;
  server_now_unix?: number;
};

/** The saved state stored with each history event; it differs from what players see during a match. */
export type WizardSaveState = {
  num_players: number;
  current_round: number;
  score_sheet: ScoreSheet;
};
