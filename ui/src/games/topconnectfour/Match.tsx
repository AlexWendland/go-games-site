import { useCallback, useEffect, useRef, useState } from "react";
import type { MatchComponentProps } from "../types";
import { Board } from "./components/Board";
import { PlayerCard } from "../../components/match/PlayerCard";
import { getWsUrl } from "../../api/client";

type TopConnectFourState = {
  board: number[][];
  winner: number;      // -1 = no winner
  winning_line: [number, number][];
  available_moves: [number, number][];
  current_move: number;
  status: string;
  board_size: number;
  num_players: number;
  geometry: string;
  gravity: string;
};

type ServerMessage = {
  type: string;
  sequence_number: number;
  payload: unknown;
  connected_positions?: number[];
  player_position?: number | null;
};

function useMatchWebSocket(matchId: string) {
  const [gameState, setGameState] = useState<TopConnectFourState | null>(null);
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
          setGameState(message.payload as TopConnectFourState);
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

  const makeMove = useCallback((row: number, col: number) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ row, col }));
    }
  }, []);

  return { gameState, wsError, connected, connectedPositions, serverPosition, makeMove };
}

const GEOMETRY_NAMES: Record<string, string> = {
  no_geometry: "No Geometry",
  torus: "Torus",
  band: "Band",
  mobius: "Möbius Strip",
  klein: "Klein Bottle",
  rp2: "Real Projective Plane",
  sphere: "Sphere",
};

const GRAVITY_NAMES: Record<string, string> = {
  none: "Free placement",
  bottom: "Gravity down",
  edge: "Edge gravity",
};

export function TopConnectFourMatch({ matchId, myPosition: propPosition, positionNames }: MatchComponentProps) {
  const { gameState, wsError, connected, connectedPositions, serverPosition, makeMove } = useMatchWebSocket(matchId);
  const myPosition = propPosition ?? serverPosition;

  // manualViewedMove is only used when pinnedToLive is false (user is scrubbing history).
  const [manualViewedMove, setManualViewedMove] = useState<number | null>(null);
  const [pinnedToLive, setPinnedToLive] = useState(true);

  if (!connected && !gameState) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-8">
        <p className="text-center text-carved">Connecting…</p>
      </div>
    );
  }

  const state = gameState;
  const boardSize = state?.board_size ?? 8;
  const numPlayers = state?.num_players ?? 2;
  const geometry = state?.geometry ?? "torus";
  const currentMove = state?.current_move ?? 0;
  const currentPlayer = state?.winner !== undefined && state.winner >= 0
    ? null
    : currentMove % numPlayers;
  // Derive displayedMove at render time: live tracking or manual scrub position.
  const displayedMove = pinnedToLive ? currentMove : (manualViewedMove ?? currentMove);
  const isHistoryMode = displayedMove < currentMove;

  function statusText() {
    if (!state) return "Loading…";
    if (state.winner >= 0) {
      const name = positionNames[state.winner] ?? `Player ${state.winner + 1}`;
      return `${name} wins!`;
    }
    if (state.available_moves.length === 0) return "Draw!";
    if (isHistoryMode) return `Viewing move ${displayedMove} of ${currentMove}`;
    const name = positionNames[currentMove % numPlayers] ?? `Player ${(currentMove % numPlayers) + 1}`;
    return `${name}'s turn`;
  }

  return (
    <div className="max-w-2xl mx-auto px-4 py-8">
      <div className="mb-4">
        <h1 className="text-5xl font-display text-carved">Topological Connect Four</h1>
        <p className="text-carved text-sm mt-1">
          {GEOMETRY_NAMES[geometry] ?? geometry} · {GRAVITY_NAMES[state?.gravity ?? "none"] ?? state?.gravity}
        </p>
      </div>

      {/* Player cards */}
      <div className="flex flex-wrap gap-2 mb-4">
        {Array.from({ length: numPlayers }, (_, i) => (
          <PlayerCard
            key={i}
            label={`P${i + 1}`}
            name={positionNames[i] ?? `Player ${i + 1}`}
            isActive={!isHistoryMode && state?.status === "open" && currentPlayer === i}
            isCurrentUser={myPosition === i}
            connected={connectedPositions.includes(i)}
            showConnected={!isHistoryMode}
            secondsLeft={0}
            maxSeconds={0}
          />
        ))}
      </div>

      {/* Status */}
      <div className="text-center text-lg font-semibold mb-4 text-carved">
        {statusText()}
        {!isHistoryMode && myPosition !== null && myPosition === currentPlayer && state?.status === "open"
          ? " — your move"
          : ""}
      </div>

      {/* Board */}
      {state && (
        <Board
          board={state.board}
          boardSize={boardSize}
          numPlayers={numPlayers}
          geometry={geometry}
          winningLine={state.winner >= 0 && !isHistoryMode ? state.winning_line : []}
          availableMoves={isHistoryMode ? [] : state.available_moves}
          currentViewedMove={displayedMove}
          currentPlayer={isHistoryMode ? null : currentPlayer}
          myPosition={myPosition}
          gameOver={state.status !== "open"}
          onMove={makeMove}
        />
      )}

      {/* History scrubber */}
      {state && currentMove > 0 && (
        <div className="mt-4 metal-panel border border-[#585858] px-4 py-3 flex items-center gap-3">
          <button
            onClick={() => { setPinnedToLive(false); setManualViewedMove(0); }}
            disabled={displayedMove === 0}
            className="w-8 h-8 flex items-center justify-center metal-panel border border-[#585858] text-gray-300 hover:text-white disabled:opacity-30"
            aria-label="First move"
          >⏮</button>
          <button
            onClick={() => { setPinnedToLive(false); setManualViewedMove(Math.max(0, displayedMove - 1)); }}
            disabled={displayedMove === 0}
            className="w-8 h-8 flex items-center justify-center metal-panel border border-[#585858] text-gray-300 hover:text-white disabled:opacity-30"
            aria-label="Previous move"
          >◀</button>
          <span className="flex-1 text-center text-sm text-gray-300">
            {displayedMove === 0 ? "Start" : `Move ${displayedMove} of ${currentMove}`}
          </span>
          <button
            onClick={() => { setPinnedToLive(false); setManualViewedMove(Math.min(currentMove, displayedMove + 1)); }}
            disabled={displayedMove === currentMove}
            className="w-8 h-8 flex items-center justify-center metal-panel border border-[#585858] text-gray-300 hover:text-white disabled:opacity-30"
            aria-label="Next move"
          >▶</button>
          <button
            onClick={() => setPinnedToLive(true)}
            disabled={pinnedToLive}
            className="w-8 h-8 flex items-center justify-center metal-panel border border-[#585858] text-gray-300 hover:text-white disabled:opacity-30"
            aria-label="Last move (live)"
          >⏭</button>
        </div>
      )}

      {wsError && (
        <div className="mt-4 metal-panel border border-[#585858] px-4 py-3 text-red-300 text-sm">
          {wsError}
        </div>
      )}
    </div>
  );
}
