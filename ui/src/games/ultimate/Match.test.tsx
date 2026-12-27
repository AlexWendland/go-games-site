import { act, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { UltimateMatch } from "./Match";

describe("UltimateMatch turn countdown", () => {
  const cases: { name: string; serverNowUnix: number | undefined; wantSeconds: string }[] = [
    { name: "device clock 10s behind the server", serverNowUnix: 1_000_010, wantSeconds: "20s" },
    { name: "device clock 10s ahead of the server", serverNowUnix: 999_990, wantSeconds: "40s" },
    { name: "server time missing uses the device clock", serverNowUnix: undefined, wantSeconds: "30s" },
  ];

  it.each(cases)("$name", ({ serverNowUnix, wantSeconds }) => {
    vi.useFakeTimers({ now: new Date(1_000_000 * 1000), toFake: ["Date"] });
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
    // X to move with a deadline 30s after this device's clock.
    const stateMessage = {
      type: "state",
      sequence_number: 0,
      connected_positions: [0, 1],
      payload: {
        moves: Array(81).fill(null),
        sector_to_play: null,
        sectors_owned: Array(9).fill(null),
        winner: null,
        winning_line: [],
        move_number: 0,
        status: "open",
        turn_deadline_unix: 1_000_030,
        remaining_time: [300, 300],
        server_now_unix: serverNowUnix,
      },
    };
    render(
      <UltimateMatch
        matchId="match-1"
        myPosition={null}
        positionNames={{ 0: "Ann", 1: "Bob" }}
        settings={{ time_control: "per_move", time_per_move: 30 }}
      />,
    );

    act(() => {
      sockets[0].onopen?.();
      sockets[0].onmessage?.({ data: JSON.stringify(stateMessage) });
    });

    expect(screen.getByText(wantSeconds)).toBeInTheDocument();
  });
});
