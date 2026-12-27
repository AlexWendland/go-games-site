import { describe, expect, it } from "vitest";
import { turnSecondsLeft, type UltimateState } from "./utils";

describe("turnSecondsLeft", () => {
  const xToMove: UltimateState = {
    moves: Array(81).fill(null),
    sector_to_play: null,
    sectors_owned: Array(9).fill(null),
    winner: null,
    winning_line: [],
    move_number: 0,
    status: "open",
    turn_deadline_unix: 1030,
    remaining_time: [200, 150],
  };

  const cases: { name: string; state: UltimateState; isChessClock: boolean; want: [number, number] }[] = [
    { name: "per move: only the player to move has time", state: xToMove, isChessClock: false, want: [30, 0] },
    { name: "per move: O to move", state: { ...xToMove, move_number: 1 }, isChessClock: false, want: [0, 30] },
    { name: "chess clock: the waiting player shows their budget", state: xToMove, isChessClock: true, want: [30, 150] },
    { name: "chess clock before the clock starts", state: { ...xToMove, turn_deadline_unix: 0 }, isChessClock: true, want: [200, 150] },
    { name: "finished game has no timers", state: { ...xToMove, status: "finished" }, isChessClock: true, want: [0, 0] },
  ];

  it.each(cases)("$name", ({ state, isChessClock, want }) => {
    const got = turnSecondsLeft(state, 1000, isChessClock);

    expect(got).toEqual(want);
  });
});
