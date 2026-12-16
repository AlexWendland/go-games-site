import { useCallback, useEffect, useRef, useState } from "react";
import type { MatchComponentProps } from "../types";
import { Card } from "./components/Card";
import { PlayerCard } from "../../components/match/PlayerCard";
import { getWsUrl } from "../../api/client";

type RoundResult = {
  bid: number;
  tricks_won: number;
  score: number;
};

type WizardState = {
  score_sheet: Record<number, Record<number, RoundResult>>;
  winners: number[];
  scores: Record<number, number>;
  round_number: number;
  max_round_number: number;
  round_state: string; // "bidding" | "trick" | "round_over"
  round_bids: Record<number, number>;
  trick_count: Record<number, number>;
  trump_card: number;
  trump_suit: number;
  trump_to_be_set: boolean;
  current_player: number;
  current_trick: Record<number, number>;
  current_trick_number: number;
  current_leading_player: number;
  trick_records: Array<{
    cards_played: Record<number, number>;
    leading_player: number;
    leading_suit: number;
    winner: number;
  }>;
  // Per-player only:
  visible_cards: Record<number, number[]>;
  playable_cards: number[];
  valid_bids: number[];
};

type ServerMessage = {
  type: string;
  sequence_number: number;
  payload: unknown;
  connected_positions?: number[];
  player_position?: number | null;
};

function useWizardWebSocket(matchId: string) {
  const [gameState, setGameState] = useState<WizardState | null>(null);
  const [wsError, setWsError] = useState<string | null>(null);
  const [connected, setConnected] = useState(false);
  const [connectedPositions, setConnectedPositions] = useState<number[]>([]);
  const [serverPosition, setServerPosition] = useState<number | null>(null);
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    let cancelled = false;
    let reconnectTimer: ReturnType<typeof setTimeout>;

    function connect() {
      const ws = new WebSocket(getWsUrl(`/api/match/${matchId}/ws`));
      wsRef.current = ws;
      ws.onopen = () => { if (!cancelled) { setConnected(true); setWsError(null); } };
      ws.onclose = () => {
        if (!cancelled) {
          setConnected(false);
          reconnectTimer = setTimeout(connect, 2000);
        }
      };
      ws.onerror = () => { if (!cancelled) setWsError("Connection lost — reconnecting…"); };
      ws.onmessage = (event: MessageEvent<string>) => {
        if (cancelled) return;
        let message: ServerMessage;
        try { message = JSON.parse(event.data) as ServerMessage; } catch { return; }
        if (message.connected_positions !== undefined) setConnectedPositions(message.connected_positions);
        if (message.type === "state") {
          setGameState(message.payload as WizardState);
          setWsError(null);
          if (message.player_position != null) setServerPosition(message.player_position);
        } else if (message.type === "error") {
          const payload = message.payload as { message: string };
          setWsError(payload.message);
        }
      };
    }

    connect();
    return () => {
      cancelled = true;
      clearTimeout(reconnectTimer);
      wsRef.current?.close();
    };
  }, [matchId]);

  const sendMove = useCallback((data: object) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(data));
    }
  }, []);

  return { gameState, wsError, connected, connectedPositions, serverPosition, sendMove };
}

const SUIT_NAMES: Record<number, string> = { 0: "Red", 1: "Purple", 2: "Green", 3: "Yellow", "-1": "No trump" };

function trumpLabel(trumpSuit: number, trumpToBeSet: boolean): string {
  if (trumpToBeSet) return "Trump: to be set";
  if (trumpSuit === -1) return "No trump";
  return `Trump: ${SUIT_NAMES[trumpSuit] ?? "?"}`;
}

type SuitSelectorProps = {
  onSelect: (suit: number) => void;
};

function SuitSelector({ onSelect }: SuitSelectorProps) {
  const suits = [0, 1, 2, 3];
  const suitColors = ["text-red-400", "text-purple-400", "text-green-400", "text-gold-300"];
  return (
    <div className="metal-panel border border-[#585858] p-4">
      <p className="text-gray-300 text-sm mb-3">Choose trump suit:</p>
      <div className="flex gap-2">
        {suits.map((suit) => (
          <button
            key={suit}
            className={`metal-panel border border-[#585858] px-4 py-2 ${suitColors[suit]} hover:border-purple-600`}
            onClick={() => onSelect(suit)}
            type="button"
          >
            {SUIT_NAMES[suit]}
          </button>
        ))}
      </div>
    </div>
  );
}

type ScoreTableProps = {
  scoreSheet: Record<number, Record<number, RoundResult>>;
  numPlayers: number;
  currentRound: number;
  positionNames: Record<number, string>;
  scores: Record<number, number>;
};

function ScoreTable({ scoreSheet, numPlayers, currentRound, positionNames, scores }: ScoreTableProps) {
  const roundCount = currentRound;
  return (
    <div className="metal-panel border border-[#585858] overflow-x-auto">
      <table className="text-xs text-gray-300 w-full">
        <thead>
          <tr>
            <th className="px-2 py-1 text-left border-b border-[#585858] text-gray-400">Rnd</th>
            {Array.from({ length: numPlayers }, (_, i) => (
              <th key={i} className="px-2 py-1 text-center border-b border-[#585858] text-gray-300">
                {positionNames[i] ?? `P${i + 1}`}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {Array.from({ length: roundCount }, (_, idx) => {
            const round = idx + 1;
            return (
              <tr key={round} className="border-b border-[#585858] last:border-0">
                <td className="px-2 py-1 text-gray-400">{round}</td>
                {Array.from({ length: numPlayers }, (_, p) => {
                  const result = scoreSheet[p]?.[round];
                  return (
                    <td key={p} className="px-2 py-1 text-center">
                      {result
                        ? <span title={`bid ${result.bid}, won ${result.tricks_won}`}>{result.score > 0 ? `+${result.score}` : result.score}</span>
                        : "—"
                      }
                    </td>
                  );
                })}
              </tr>
            );
          })}
          <tr>
            <td className="px-2 py-1 font-bold text-gold-300">Total</td>
            {Array.from({ length: numPlayers }, (_, p) => (
              <td key={p} className="px-2 py-1 text-center font-bold text-gold-300">
                {scores[p] ?? 0}
              </td>
            ))}
          </tr>
        </tbody>
      </table>
    </div>
  );
}

export function WizardMatch({ matchId, myPosition: propPosition, positionNames }: MatchComponentProps) {
  const { gameState, wsError, connected, connectedPositions, serverPosition, sendMove } = useWizardWebSocket(matchId);
  const myPosition = propPosition ?? serverPosition;
  const [showScores, setShowScores] = useState(false);

  if (!connected && !gameState) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-8">
        <p className="text-center text-carved">Connecting…</p>
      </div>
    );
  }

  const state = gameState;
  if (!state) return <div className="max-w-2xl mx-auto px-4 py-8"><p className="text-carved text-center">Loading…</p></div>;

  const numPlayers = Object.keys(positionNames).length || 4;
  const isMyTurn = myPosition !== null && state.current_player === myPosition;
  const gameOver = state.winners.length > 0;

  const myHand: number[] = myPosition !== null ? (state.visible_cards?.[myPosition] ?? []) : [];
  const myPlayable: number[] = state.playable_cards ?? [];
  const myValidBids: number[] = state.valid_bids ?? [];

  function handlePlayCard(card: number) {
    sendMove({ action: "play_card", card });
  }

  function handleBid(bid: number, setSuit?: number) {
    const payload: { action: string; bid: number; set_suit?: number } = { action: "bid", bid };
    if (setSuit !== undefined) payload.set_suit = setSuit;
    sendMove(payload);
  }

  function statusText(s: WizardState): string {
    if (s.winners.length > 0) {
      if (s.winners.length === 1) {
        return `${positionNames[s.winners[0]] ?? `Player ${s.winners[0] + 1}`} wins!`;
      }
      return `Tie: ${s.winners.map((w) => positionNames[w] ?? `P${w + 1}`).join(", ")}`;
    }
    const currentName = positionNames[s.current_player] ?? `Player ${s.current_player + 1}`;
    if (s.round_state === "bidding") return `Round ${s.round_number}/${s.max_round_number} — ${currentName} bids`;
    if (s.round_state === "trick") return `Round ${s.round_number}, trick ${s.current_trick_number} — ${currentName} plays`;
    return `Round ${s.round_number} over`;
  }

  const trumpDisplay = trumpLabel(state.trump_suit, state.trump_to_be_set);

  return (
    <div className="max-w-2xl mx-auto px-4 py-8 space-y-4">
      <div>
        <h1 className="text-5xl font-display text-carved">Wizard</h1>
        <p className="text-carved text-sm mt-1">Round {state.round_number} of {state.max_round_number}</p>
      </div>

      {/* Player cards */}
      <div className="flex flex-wrap gap-2">
        {Array.from({ length: numPlayers }, (_, i) => (
          <PlayerCard
            key={i}
            label={`P${i + 1}`}
            name={positionNames[i] ?? `Player ${i + 1}`}
            isActive={!gameOver && state.current_player === i}
            isCurrentUser={myPosition === i}
            connected={connectedPositions.includes(i)}
            secondsLeft={0}
            maxSeconds={0}
          />
        ))}
      </div>

      {/* Status + trump */}
      <div className="metal-panel border border-[#585858] px-4 py-3 flex items-center justify-between">
        <span className="text-white font-semibold">{statusText(state)}</span>
        <span className="text-gray-300 text-sm">{trumpDisplay}</span>
      </div>

      {wsError && (
        <div className="metal-panel border border-red-500 px-4 py-2 text-red-400 text-sm">{wsError}</div>
      )}

      {/* Trump card preview (non-wizard) */}
      {state.trump_card >= 0 && (
        <div className="flex items-center gap-3">
          <span className="text-gray-400 text-xs uppercase tracking-wider">Trump card:</span>
          <Card card={state.trump_card} trumpSuit={state.trump_suit} isPlayable={false} />
        </div>
      )}

      {/* Current trick */}
      <div>
        <p className="text-gray-400 text-xs uppercase tracking-wider mb-2">Current trick</p>
        <div className="flex gap-2 flex-wrap">
          {Array.from({ length: numPlayers }, (_, i) => {
            const card = state.current_trick?.[i] ?? -1;
            return (
              <div key={i} className="flex flex-col items-center gap-1">
                <span className="text-[10px] text-gray-500">{positionNames[i] ?? `P${i + 1}`}</span>
                <Card
                  card={card}
                  trumpSuit={state.trump_suit}
                  isPlayable={false}
                  isPlayed={card >= 0}
                  isLeader={state.current_leading_player === i}
                />
                {state.round_bids?.[i] !== undefined && (
                  <span className="text-[10px] text-gray-400">
                    {state.round_bids[i]}/{state.trick_count?.[i] ?? 0}
                  </span>
                )}
              </div>
            );
          })}
        </div>
      </div>

      {/* Suit selector — shown only when current player must set trump (wizard trump card) */}
      {state.trump_to_be_set && isMyTurn && state.round_state === "bidding" && (
        <SuitSelector onSelect={(suit) => handleBid(0, suit)} />
      )}

      {/* Bidding controls */}
      {isMyTurn && state.round_state === "bidding" && !state.trump_to_be_set && (
        <div className="metal-panel border border-[#585858] p-4">
          <p className="text-gray-300 text-sm mb-3">Your bid:</p>
          <div className="flex gap-2 flex-wrap">
            {myValidBids.map((bid) => (
              <button
                key={bid}
                className="metal-panel border border-[#585858] px-4 py-2 text-white hover:border-purple-600"
                onClick={() => handleBid(bid)}
                type="button"
              >
                {bid}
              </button>
            ))}
          </div>
        </div>
      )}

      {/* Hand */}
      {myHand.length > 0 && (
        <div>
          <p className="text-gray-400 text-xs uppercase tracking-wider mb-2">Your hand</p>
          <div className="flex gap-2 flex-wrap">
            {myHand.map((card) => {
              const playable = isMyTurn && state.round_state === "trick" && myPlayable.includes(card);
              return (
                <Card
                  key={card}
                  card={card}
                  trumpSuit={state.trump_suit}
                  isPlayable={playable}
                  onClick={playable ? () => handlePlayCard(card) : undefined}
                />
              );
            })}
          </div>
        </div>
      )}

      {/* Score toggle */}
      <button
        className="metal-panel border border-[#585858] px-4 py-2 text-gray-300 text-sm hover:text-white w-full"
        onClick={() => setShowScores((v) => !v)}
        type="button"
      >
        {showScores ? "Hide scores" : "Show scores"}
      </button>

      {showScores && (
        <ScoreTable
          scoreSheet={state.score_sheet ?? {}}
          numPlayers={numPlayers}
          currentRound={state.round_number}
          positionNames={positionNames}
          scores={state.scores ?? {}}
        />
      )}
    </div>
  );
}
