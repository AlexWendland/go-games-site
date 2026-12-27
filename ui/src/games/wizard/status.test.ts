import { describe, expect, it } from "vitest";
import { formatRoundResult, historySummary, statusText, type HistorySummary, type StatusFields } from "./status";
import type { WizardSaveState } from "./types";

describe("statusText", () => {
  const bidding: StatusFields = {
    winners: [],
    current_player: 1,
    round_state: "bidding",
    trump_to_be_set: false,
    round_number: 2,
    max_round_number: 15,
    current_trick_number: 1,
  };
  const names = { 0: "Ann", 1: "Bob", 2: "Cat" };

  const cases: { name: string; state: StatusFields; want: string }[] = [
    { name: "bidding", state: bidding, want: "Round 2/15 — Bob bids" },
    { name: "dealer choosing trump", state: { ...bidding, trump_to_be_set: true }, want: "Round 2/15 — Bob chooses trump" },
    { name: "playing a trick", state: { ...bidding, round_state: "trick", current_trick_number: 2 }, want: "Round 2, trick 2 — Bob plays" },
    { name: "round over", state: { ...bidding, round_state: "round_over" }, want: "Round 2 over" },
    { name: "single winner", state: { ...bidding, winners: [2] }, want: "Cat wins!" },
    { name: "tie", state: { ...bidding, winners: [0, 2] }, want: "Tie: Ann, Cat" },
    { name: "unnamed current player", state: { ...bidding, current_player: 3 }, want: "Round 2/15 — Player 4 bids" },
  ];

  it.each(cases)("$name", ({ state, want }) => {
    const got = statusText(state, names);

    expect(got).toBe(want);
  });
});

describe("formatRoundResult", () => {
  const cases: { name: string; result: { bid: number; tricks_won: number; score: number }; want: { score: string; bidWon: string } }[] = [
    { name: "exact bid", result: { bid: 1, tricks_won: 1, score: 30 }, want: { score: "+30", bidWon: "1/1" } },
    { name: "missed bid", result: { bid: 2, tricks_won: 0, score: -20 }, want: { score: "-20", bidWon: "2/0" } },
  ];

  it.each(cases)("$name", ({ result, want }) => {
    const got = formatRoundResult(result);

    expect(got).toEqual(want);
  });
});

describe("historySummary", () => {
  const cases: { name: string; save: WizardSaveState; want: HistorySummary }[] = [
    {
      name: "game in progress has totals but no winner",
      save: {
        num_players: 3,
        current_round: 3,
        score_sheet: {
          0: { 1: { bid: 0, tricks_won: 0, score: 20 }, 2: { bid: 1, tricks_won: 0, score: -10 } },
          1: { 1: { bid: 1, tricks_won: 1, score: 30 }, 2: { bid: 0, tricks_won: 0, score: 20 } },
          2: { 1: { bid: 1, tricks_won: 0, score: -10 }, 2: { bid: 0, tricks_won: 1, score: -10 } },
        },
      },
      want: { numPlayers: 3, roundsPlayed: 2, scores: { 0: 10, 1: 50, 2: -20 }, winners: [] },
    },
    {
      name: "finished game names the winners, including a tie",
      save: {
        num_players: 6,
        current_round: 11,
        score_sheet: { 0: { 1: { bid: 0, tricks_won: 0, score: 20 } }, 1: {}, 2: { 1: { bid: 0, tricks_won: 0, score: 20 } }, 3: {}, 4: {}, 5: {} },
      },
      want: { numPlayers: 6, roundsPlayed: 1, scores: { 0: 20, 1: 0, 2: 20, 3: 0, 4: 0, 5: 0 }, winners: [0, 2] },
    },
  ];

  it.each(cases)("$name", ({ save, want }) => {
    const got = historySummary(save);

    expect(got).toEqual(want);
  });
});
