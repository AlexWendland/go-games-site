import { act, fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { TopConnectFourMatch } from "./Match";

describe("TopConnectFourMatch", () => {
  const cases: { name: string; buttonsToClick: string[]; wantWinning: number; wantConnectionIcons: number }[] = [
    {
      name: "final move of a won game highlights the winning line and shows connection status",
      buttonsToClick: [],
      wantWinning: 4,
      wantConnectionIcons: 2,
    },
    {
      name: "one move back from a won game hides the winning line and connection status",
      buttonsToClick: ["Previous move"],
      wantWinning: 0,
      wantConnectionIcons: 0,
    },
  ];

  it.each(cases)("$name", ({ buttonsToClick, wantWinning, wantConnectionIcons }) => {
    const sockets: FakeWebSocket[] = [];
    class FakeWebSocket {
      static OPEN = 1;
      readyState = 1;
      onopen: (() => void) | null = null;
      onclose: (() => void) | null = null;
      onerror: (() => void) | null = null;
      onmessage: ((event: { data: string }) => void) | null = null;
      constructor() { sockets.push(this); }
      send() {}
      close() {}
    }
    vi.stubGlobal("WebSocket", FakeWebSocket);
    // Player 0 won by filling column 0 with moves 0, 2, 4 and 6.
    const stateMessage = {
      type: "state",
      sequence_number: 7,
      connected_positions: [0],
      payload: {
        board: [
          [0, 1, -1, -1],
          [2, 3, -1, -1],
          [4, 5, -1, -1],
          [6, -1, -1, -1],
        ],
        winner: 0,
        winning_line: [[0, 0], [1, 0], [2, 0], [3, 0]],
        available_moves: [],
        current_move: 7,
        status: "finished",
        board_size: 4,
        num_players: 2,
        geometry: "no_geometry",
        gravity: "none",
      },
    };
    render(
      <TopConnectFourMatch matchId="match-1" myPosition={0} positionNames={{ 0: "Ann", 1: "Bob" }} settings={{}} />,
    );
    act(() => {
      sockets[0].onopen?.();
      sockets[0].onmessage?.({ data: JSON.stringify(stateMessage) });
    });

    for (const label of buttonsToClick) {
      fireEvent.click(screen.getByRole("button", { name: label }));
    }

    expect(screen.queryAllByRole("button", { name: /winning/ })).toHaveLength(wantWinning);
    expect(screen.queryAllByLabelText(/^(Connected|Disconnected)$/)).toHaveLength(wantConnectionIcons);
  });

  const yourMoveCases: { name: string; buttonsToClick: string[]; wantYourMove: boolean }[] = [
    { name: "live move of an open game tells the player to move", buttonsToClick: [], wantYourMove: true },
    { name: "one move back in an open game does not tell the player to move", buttonsToClick: ["Previous move"], wantYourMove: false },
  ];

  it.each(yourMoveCases)("$name", ({ buttonsToClick, wantYourMove }) => {
    const sockets: FakeWebSocket[] = [];
    class FakeWebSocket {
      static OPEN = 1;
      readyState = 1;
      onopen: (() => void) | null = null;
      onclose: (() => void) | null = null;
      onerror: (() => void) | null = null;
      onmessage: ((event: { data: string }) => void) | null = null;
      constructor() { sockets.push(this); }
      send() {}
      close() {}
    }
    vi.stubGlobal("WebSocket", FakeWebSocket);
    // Two moves played, so it is player 0's turn.
    const stateMessage = {
      type: "state",
      sequence_number: 2,
      connected_positions: [0, 1],
      payload: {
        board: [
          [0, 1, -1, -1],
          [-1, -1, -1, -1],
          [-1, -1, -1, -1],
          [-1, -1, -1, -1],
        ],
        winner: -1,
        winning_line: [],
        available_moves: [[1, 0], [1, 1]],
        current_move: 2,
        status: "open",
        board_size: 4,
        num_players: 2,
        geometry: "no_geometry",
        gravity: "none",
      },
    };
    render(
      <TopConnectFourMatch matchId="match-1" myPosition={0} positionNames={{ 0: "Ann", 1: "Bob" }} settings={{}} />,
    );
    act(() => {
      sockets[0].onopen?.();
      sockets[0].onmessage?.({ data: JSON.stringify(stateMessage) });
    });

    for (const label of buttonsToClick) {
      fireEvent.click(screen.getByRole("button", { name: label }));
    }

    expect(screen.queryByText(/your move/) !== null).toBe(wantYourMove);
  });
});
