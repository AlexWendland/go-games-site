import { describe, expect, it } from "vitest";
import { getGame } from "./games";

describe("getActivePlayerCount", () => {
  const cases: { name: string; gameId: string; settings: Record<string, unknown>; want: number }[] = [
    { name: "wizard uses the player setting", gameId: "wizard", settings: { max_players: 5 }, want: 5 },
    { name: "wizard defaults to 4 players", gameId: "wizard", settings: {}, want: 4 },
    { name: "wizard ignores a non-number player setting", gameId: "wizard", settings: { max_players: "5" }, want: 4 },
  ];

  it.each(cases)("$name", ({ gameId, settings, want }) => {
    const game = getGame(gameId);

    const got = game?.getActivePlayerCount?.(settings);

    expect(got).toBe(want);
  });
});
