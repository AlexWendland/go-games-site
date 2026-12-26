import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { Board } from "./Board";

describe("Board", () => {
  const cases: { name: string; winningLine: [number, number][]; currentViewedMove: number; wantWinning: number }[] = [
    {
      name: "marks each square in the winning line",
      winningLine: [[0, 0], [1, 0], [2, 0], [3, 0]],
      currentViewedMove: 7,
      wantWinning: 4,
    },
    {
      name: "marks nothing without a winning line",
      winningLine: [],
      currentViewedMove: 7,
      wantWinning: 0,
    },
    {
      name: "does not mark winning squares whose piece is not yet placed",
      winningLine: [[0, 0], [1, 0], [2, 0], [3, 0]],
      currentViewedMove: 6,
      wantWinning: 3,
    },
  ];

  it.each(cases)("$name", ({ winningLine, currentViewedMove, wantWinning }) => {
    // Player 0 plays column 0 (moves 0, 2, 4, 6) and player 1 plays column 1 (moves 1, 3, 5).
    const board = [
      [0, 1, -1, -1],
      [2, 3, -1, -1],
      [4, 5, -1, -1],
      [6, -1, -1, -1],
    ];

    render(
      <Board
        board={board}
        boardSize={4}
        numPlayers={2}
        geometry="no_geometry"
        winningLine={winningLine}
        availableMoves={[]}
        currentViewedMove={currentViewedMove}
        currentPlayer={null}
        myPosition={null}
        gameOver={true}
        onMove={() => {}}
      />,
    );

    expect(screen.queryAllByRole("button", { name: /winning/ })).toHaveLength(wantWinning);
  });
});
