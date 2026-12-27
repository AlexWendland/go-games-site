import { useCallback, useEffect, useRef, useState } from "react";
import type { MatchComponentProps } from "../types";
import { UltimateBoard } from "./components/Board";
import { statusText, turnSecondsLeft } from "./components/utils";
import type { UltimateState } from "./components/utils";
import { PlayerCard } from "../../components/match/PlayerCard";
import { getWsUrl } from "../../api/client";
import { serverClockOffset } from "../../components/match/serverClock";
import { useServerNow } from "../../components/match/useServerNow";

type ServerMessage = {
  type: string;
  sequence_number: number;
  payload: unknown;
  connected_positions?: number[];
  player_position?: number | null;
};

function useMatchWebSocket(matchId: string) {
  const [gameState, setGameState] = useState<UltimateState | null>(null);
  const [wsError, setWsError] = useState<string | null>(null);
  const [connected, setConnected] = useState(false);
  const [connectedPositions, setConnectedPositions] = useState<number[]>([]);
  const [serverPosition, setServerPosition] = useState<number | null>(null);
  const [clockOffset, setClockOffset] = useState(0);
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    let cancelled = false;
    let reconnectTimer: ReturnType<typeof setTimeout>;

    function connect() {
      const ws = new WebSocket(getWsUrl(`/api/match/${matchId}/ws`));
      wsRef.current = ws;
      ws.onopen = () => {
        if (cancelled) return;
        setConnected(true);
        setWsError(null);
      };
      ws.onclose = () => {
        if (cancelled) return;
        setConnected(false);
        reconnectTimer = setTimeout(connect, 2000);
      };
      ws.onerror = () => {
        if (cancelled) return;
        setWsError("Connection lost — reconnecting…");
      };
      ws.onmessage = (event: MessageEvent<string>) => {
        if (cancelled) return;
        let message: ServerMessage;
        try {
          message = JSON.parse(event.data) as ServerMessage;
        } catch {
          return;
        }
        if (message.connected_positions !== undefined) {
          setConnectedPositions(message.connected_positions);
        }
        if (message.type === "state") {
          const payload = message.payload as UltimateState;
          setGameState(payload);
          setClockOffset(serverClockOffset(payload.server_now_unix, Math.floor(Date.now() / 1000)));
          setWsError(null);
          if (message.player_position != null) {
            setServerPosition(message.player_position);
          }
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

  const makeMove = useCallback((position: number) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ position }));
    }
  }, []);

  return { gameState, wsError, connected, connectedPositions, serverPosition, clockOffset, makeMove };
}

// ── Match page ─────────────────────────────────────────────────────────────

export function UltimateMatch({
  matchId,
  myPosition: propPosition,
  positionNames,
  settings,
}: MatchComponentProps) {
  const { gameState, wsError, connected, connectedPositions, serverPosition, clockOffset, makeMove } =
    useMatchWebSocket(matchId);
  const myPosition = propPosition ?? serverPosition;

  const timeControl = (settings.time_control as string | undefined) ?? "per_move";
  const timePerMove = (settings.time_per_move as number | undefined) ?? 30;
  const totalTime = (settings.total_time as number | undefined) ?? 300;
  const isChessClock = timeControl === "chess_clock";

  const serverNowUnix = useServerNow(clockOffset, gameState?.status === "open");
  const secondsLeft = gameState ? turnSecondsLeft(gameState, serverNowUnix, isChessClock) : [0, 0];

  if (!connected && !gameState) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-8">
        <p className="text-center text-carved">Connecting…</p>
      </div>
    );
  }

  const currentPosition = gameState ? gameState.move_number % 2 : 0;
  const isMyTurn =
    myPosition !== null &&
    myPosition === currentPosition &&
    gameState?.status === "open";

  return (
    <div className="max-w-2xl mx-auto px-4 py-8">
      <div className="mb-6">
        <h1 className="text-5xl font-display text-carved">Ultimate Tic Tac Toe</h1>
      </div>

      <div className="flex gap-3 mb-6">
        {([0, 1] as const).map((position) => (
          <PlayerCard
            key={position}
            label={position === 0 ? "X" : "O"}
            name={positionNames[position] ?? (position === 0 ? "X" : "O")}
            isActive={gameState?.status === "open" && currentPosition === position}
            isCurrentUser={myPosition === position}
            connected={connectedPositions.includes(position)}
            secondsLeft={secondsLeft[position]}
            maxSeconds={
              isChessClock
                ? totalTime
                : currentPosition === position
                  ? timePerMove
                  : 0
            }
            showTimer={isChessClock ? true : undefined}
          />
        ))}
      </div>

      {gameState && (
        <div className="text-center text-xl font-semibold mb-6 text-carved">
          {statusText(gameState, positionNames)}
          {isMyTurn && " — your move"}
        </div>
      )}

      {gameState && (
        <UltimateBoard
          state={gameState}
          onMove={isMyTurn ? makeMove : undefined}
        />
      )}

      {wsError && (
        <div className="mb-4 bg-red-900 border border-red-700 px-4 py-3 text-red-200 text-sm">
          {wsError}
        </div>
      )}
    </div>
  );
}
