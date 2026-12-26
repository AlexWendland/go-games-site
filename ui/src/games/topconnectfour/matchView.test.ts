import { describe, expect, it } from "vitest";
import { matchView, statusText, type MatchView } from "./matchView";
import type { TopConnectFourState } from "./types";

describe("matchView", () => {
  const finishedGame: TopConnectFourState = {
    board: [],
    winner: 0,
    winning_line: [[0, 0], [0, 1], [0, 2], [0, 3]],
    available_moves: [],
    current_move: 7,
    status: "finished",
    board_size: 6,
    num_players: 2,
    geometry: "torus",
    gravity: "none",
  };
  const openGame: TopConnectFourState = {
    ...finishedGame,
    winner: -1,
    winning_line: [],
    available_moves: [[1, 1], [2, 2]],
    current_move: 3,
    status: "open",
  };

  const cases: { name: string; state: TopConnectFourState | null; displayedMove: number; want: MatchView }[] = [
    {
      name: "no state yet shows an empty live view",
      state: null,
      displayedMove: 0,
      want: { isHistoryMode: false, winningLine: [], availableMoves: [], showConnected: true, playerToMove: null },
    },
    {
      name: "open game on live move shows available moves",
      state: openGame,
      displayedMove: 3,
      want: { isHistoryMode: false, winningLine: [], availableMoves: [[1, 1], [2, 2]], showConnected: true, playerToMove: 1 },
    },
    {
      name: "open game viewing earlier move hides moves and connection status",
      state: openGame,
      displayedMove: 2,
      want: { isHistoryMode: true, winningLine: [], availableMoves: [], showConnected: false, playerToMove: null },
    },
    {
      name: "won game on final move shows winning line",
      state: finishedGame,
      displayedMove: 7,
      want: { isHistoryMode: false, winningLine: [[0, 0], [0, 1], [0, 2], [0, 3]], availableMoves: [], showConnected: true, playerToMove: null },
    },
    {
      name: "won game one move back hides winning line",
      state: finishedGame,
      displayedMove: 6,
      want: { isHistoryMode: true, winningLine: [], availableMoves: [], showConnected: false, playerToMove: null },
    },
    {
      name: "drawn game on final move shows no winning line",
      state: { ...finishedGame, winner: -1, winning_line: [] },
      displayedMove: 7,
      want: { isHistoryMode: false, winningLine: [], availableMoves: [], showConnected: true, playerToMove: null },
    },
  ];

  it.each(cases)("$name", ({ state, displayedMove, want }) => {
    const got = matchView(state, displayedMove);

    expect(got).toEqual(want);
  });
});

describe("statusText", () => {
  const openGame: TopConnectFourState = {
    board: [],
    winner: -1,
    winning_line: [],
    available_moves: [[1, 1]],
    current_move: 3,
    status: "open",
    board_size: 6,
    num_players: 2,
    geometry: "torus",
    gravity: "none",
  };
  const wonGame: TopConnectFourState = {
    ...openGame,
    winner: 0,
    winning_line: [[0, 0], [0, 1], [0, 2], [0, 3]],
    available_moves: [],
    current_move: 7,
    status: "finished",
  };
  const drawnGame: TopConnectFourState = { ...openGame, available_moves: [], current_move: 36, status: "finished" };

  const names = { 0: "Ann", 1: "Bob" };
  const cases: {
    name: string;
    state: TopConnectFourState | null;
    displayedMove: number;
    positionNames: Record<number, string>;
    want: string;
  }[] = [
    { name: "no state yet", state: null, displayedMove: 0, positionNames: names, want: "Loading…" },
    { name: "open game names the player to move", state: openGame, displayedMove: 3, positionNames: names, want: "Bob's turn" },
    { name: "won game names the winner", state: wonGame, displayedMove: 7, positionNames: names, want: "Ann wins!" },
    { name: "drawn game", state: drawnGame, displayedMove: 36, positionNames: names, want: "Draw!" },
    { name: "earlier move of an open game", state: openGame, displayedMove: 1, positionNames: names, want: "Viewing move 1 of 3" },
    { name: "earlier move of a won game", state: wonGame, displayedMove: 6, positionNames: names, want: "Viewing move 6 of 7" },
    { name: "missing name falls back to position", state: openGame, displayedMove: 3, positionNames: {}, want: "Player 2's turn" },
  ];

  it.each(cases)("$name", ({ state, displayedMove, positionNames, want }) => {
    const got = statusText(state, displayedMove, positionNames);

    expect(got).toBe(want);
  });
});
