import { act, fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { WizardMatch } from "./Match";
import { RoundResultCell } from "./components/ScoreTable";

describe("WizardMatch trump choice", () => {
  const cases: { name: string; myPosition: number; clickRed: boolean; wantSent: object[] }[] = [
    { name: "dealer choosing Red sends set_trump", myPosition: 2, clickRed: true, wantSent: [{ action: "set_trump", set_suit: 0 }] },
    { name: "other players are not offered the trump suits", myPosition: 0, clickRed: false, wantSent: [] },
  ];

  it.each(cases)("$name", ({ myPosition, clickRed, wantSent }) => {
    const sockets: FakeWebSocket[] = [];
    class FakeWebSocket {
      static OPEN = 1;
      readyState = 1;
      sent: string[] = [];
      onopen: (() => void) | null = null;
      onclose: (() => void) | null = null;
      onerror: (() => void) | null = null;
      onmessage: ((event: { data: string }) => void) | null = null;
      constructor() { sockets.push(this); }
      send(data: string) { this.sent.push(data); }
      close() {}
    }
    vi.stubGlobal("WebSocket", FakeWebSocket);
    // Round 2: a Wizard was turned up, so the dealer (player 2) must choose trump before bidding.
    const stateMessage = {
      type: "state",
      sequence_number: 1,
      connected_positions: [0, 1, 2],
      payload: {
        score_sheet: {},
        winners: [],
        scores: { 0: 0, 1: 0, 2: 0 },
        round_number: 2,
        max_round_number: 20,
        round_state: "bidding",
        round_bids: { 0: -1, 1: -1, 2: -1 },
        trick_count: { 0: 0, 1: 0, 2: 0 },
        trick_records: [],
        trump_card: 56,
        trump_suit: -1,
        trump_to_be_set: true,
        current_player: 2,
        current_trick: { 0: -1, 1: -1, 2: -1 },
        current_trick_number: 1,
        current_leading_player: 0,
        visible_cards: { [myPosition]: [0, 1] },
        playable_cards: [],
        valid_bids: [],
      },
    };
    render(
      <WizardMatch matchId="match-1" myPosition={myPosition} positionNames={{ 0: "Ann", 1: "Bob", 2: "Cat" }} settings={{}} />,
    );
    act(() => {
      sockets[0].onopen?.();
      sockets[0].onmessage?.({ data: JSON.stringify(stateMessage) });
    });

    if (clickRed) fireEvent.click(screen.getByRole("button", { name: "Red" }));

    expect(screen.getByText(/Cat chooses trump/)).toBeInTheDocument();
    expect(screen.queryAllByRole("button", { name: "Red" })).toHaveLength(clickRed ? 1 : 0);
    expect(sockets[0].sent.map((data) => JSON.parse(data))).toEqual(wantSent);
  });
});

describe("WizardMatch players and timer", () => {
  it("shows every seat and counts down by the server's clock without position names", () => {
    vi.useFakeTimers({ now: new Date(1_000_000 * 1000), toFake: ["Date", "setInterval", "clearInterval"] });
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
    // Three seats; player 1 is bidding against a deadline 45s after this device's clock.
    const stateMessage = {
      type: "state",
      sequence_number: 1,
      connected_positions: [0, 1, 2],
      payload: {
        score_sheet: {},
        winners: [],
        scores: { 0: 0, 1: 0, 2: 0 },
        round_number: 2,
        max_round_number: 20,
        round_state: "bidding",
        round_bids: { 0: 1, 1: -1, 2: -1 },
        trick_count: { 0: 0, 1: 0, 2: 0 },
        trick_records: [],
        trump_card: 3,
        trump_suit: 0,
        trump_to_be_set: false,
        current_player: 1,
        current_trick: { 0: -1, 1: -1, 2: -1 },
        current_trick_number: 1,
        current_leading_player: 0,
        visible_cards: {},
        playable_cards: [],
        valid_bids: [],
        turn_deadline_unix: 1_000_045,
        time_per_move: 60,
        // The server is 10s ahead of this device, so 35 of the 45 seconds are really left.
        server_now_unix: 1_000_010,
      },
    };
    render(<WizardMatch matchId="match-1" myPosition={null} positionNames={{}} settings={{}} />);

    act(() => {
      sockets[0].onopen?.();
      sockets[0].onmessage?.({ data: JSON.stringify(stateMessage) });
    });

    expect(screen.getAllByText("P3").length).toBeGreaterThan(0);
    expect(screen.queryByText("P4")).toBeNull();
    expect(screen.getAllByText("Time remaining")).toHaveLength(1);
    expect(screen.getByText("35s")).toBeInTheDocument();
    act(() => vi.advanceTimersByTime(1000));
    expect(screen.getByText("34s")).toBeInTheDocument();
  });
});

describe("RoundResultCell", () => {
  const cases: { name: string; result: { bid: number; tricks_won: number; score: number }; wantLines: string[] }[] = [
    { name: "shows the score above bid/won", result: { bid: 1, tricks_won: 1, score: 30 }, wantLines: ["+30", "1/1"] },
    { name: "shows a negative score", result: { bid: 2, tricks_won: 0, score: -20 }, wantLines: ["-20", "2/0"] },
  ];

  it.each(cases)("$name", ({ result, wantLines }) => {
    const { container } = render(<RoundResultCell result={result} />);

    const lines = Array.from(container.querySelectorAll("span")).map((line) => line.textContent);

    expect(lines).toEqual(wantLines);
  });
});

describe("WizardMatch moves", () => {
  const cases: { name: string; roundState: string; button: string; wantSent: object[] }[] = [
    { name: "bidding sends the chosen bid", roundState: "bidding", button: "1", wantSent: [{ action: "bid", bid: 1 }] },
    { name: "a playable card is played when tapped", roundState: "trick", button: "Red 1", wantSent: [{ action: "play_card", card: 0 }] },
    { name: "a card that cannot be played is disabled", roundState: "trick", button: "Purple 2", wantSent: [] },
  ];

  it.each(cases)("$name", ({ roundState, button, wantSent }) => {
    const sockets: FakeWebSocket[] = [];
    class FakeWebSocket {
      static OPEN = 1;
      readyState = 1;
      sent: string[] = [];
      onopen: (() => void) | null = null;
      onclose: (() => void) | null = null;
      onerror: (() => void) | null = null;
      onmessage: ((event: { data: string }) => void) | null = null;
      constructor() { sockets.push(this); }
      send(data: string) { this.sent.push(data); }
      close() {}
    }
    vi.stubGlobal("WebSocket", FakeWebSocket);
    // Player 0 holds Red 1 and Purple 2; only Red 1 may be played (Red was led).
    const stateMessage = {
      type: "state",
      sequence_number: 1,
      connected_positions: [0, 1, 2],
      payload: {
        score_sheet: {},
        winners: [],
        scores: { 0: 0, 1: 0, 2: 0 },
        round_number: 2,
        max_round_number: 20,
        round_state: roundState,
        round_bids: { 0: -1, 1: -1, 2: -1 },
        trick_count: { 0: 0, 1: 0, 2: 0 },
        trick_records: [],
        trump_card: 30,
        trump_suit: 2,
        trump_to_be_set: false,
        current_player: 0,
        current_trick: { 0: -1, 1: -1, 2: -1 },
        current_trick_number: 1,
        current_leading_player: 2,
        visible_cards: { 0: [0, 14] },
        playable_cards: [0],
        valid_bids: [0, 1, 2],
        turn_deadline_unix: 0,
        time_per_move: 60,
      },
    };
    render(<WizardMatch matchId="match-1" myPosition={0} positionNames={{ 0: "Ann", 1: "Bob", 2: "Cat" }} settings={{}} />);
    act(() => {
      sockets[0].onopen?.();
      sockets[0].onmessage?.({ data: JSON.stringify(stateMessage) });
    });

    fireEvent.click(screen.getByRole("button", { name: button }));

    expect(sockets[0].sent.map((data) => JSON.parse(data))).toEqual(wantSent);
  });
});
