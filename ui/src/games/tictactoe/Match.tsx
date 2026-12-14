import { useCallback, useEffect, useRef, useState } from "react";
import type { MatchComponentProps } from "../types";
import { PlayerCard } from "../../components/match/PlayerCard";
import { getWsUrl } from "../../api/client";

type TicTacToeState = {
  board: string[];
  current_player: "x" | "o";
  status: "open" | "finished";
  winner: "x" | "o" | "draw" | "";
  turn_deadline_unix: number;
};

type ServerMessage = {
  type: string;
  sequence_number: number;
  payload: unknown;
  connected_positions?: number[];
  player_position?: number | null;
};

const winLines = [
  [0, 1, 2],
  [3, 4, 5],
  [6, 7, 8],
  [0, 3, 6],
  [1, 4, 7],
  [2, 5, 8],
  [0, 4, 8],
  [2, 4, 6],
];

function findWinningLine(board: string[], winner: string): number[] {
  if (!winner || winner === "draw") return [];
  for (const line of winLines) {
    if (line.every((i) => board[i] === winner)) return line;
  }
  return [];
}

function useMatchWebSocket(matchId: string) {
  const [gameState, setGameState] = useState<TicTacToeState | null>(null);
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
          setGameState(message.payload as TicTacToeState);
          setWsError(null);
          if (message.player_position != null) {
            setServerPosition(message.player_position);
          }
        } else if (message.type === "connection") {
          // connection_positions already handled above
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

  const makeMove = useCallback(
    (position: number) => {
      if (wsRef.current?.readyState === WebSocket.OPEN) {
        wsRef.current.send(JSON.stringify({ position }));
      }
    },
    [],
  );

  return { gameState, wsError, connected, connectedPositions, serverPosition, makeMove };
}

function statusText(
  gameState: TicTacToeState,
  positionNames: Record<number, string>,
): string {
  if (gameState.status === "finished") {
    if (gameState.winner === "draw") return "Draw!";
    const winnerPosition = gameState.winner === "x" ? 0 : 1;
    const winnerName = positionNames[winnerPosition] ?? gameState.winner.toUpperCase();
    return `${winnerName} wins!`;
  }
  const activePosition = gameState.current_player === "x" ? 0 : 1;
  const activeName = positionNames[activePosition] ?? gameState.current_player.toUpperCase();
  return `${activeName}'s turn`;
}

export function TicTacToeMatch({ matchId, myPosition: propPosition, positionNames, settings }: MatchComponentProps) {
  const { gameState, wsError, connected, connectedPositions, serverPosition, makeMove } = useMatchWebSocket(matchId);
  const myPosition = propPosition ?? serverPosition;
  const timePerMove = (settings.time_per_move as number | undefined) ?? 30;

  const [secondsLeft, setSecondsLeft] = useState(0);
  useEffect(() => {
    if (!gameState || gameState.status !== "open" || !gameState.turn_deadline_unix) {
      setSecondsLeft(0);
      return;
    }
    const updateTimer = () => {
      setSecondsLeft(Math.max(0, gameState.turn_deadline_unix - Math.floor(Date.now() / 1000)));
    };
    updateTimer();
    const interval = setInterval(updateTimer, 1000);
    return () => clearInterval(interval);
  }, [gameState]);

  if (!connected && !gameState) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-8">
        <p className="text-center text-carved">Connecting…</p>
      </div>
    );
  }

  const board = gameState?.board ?? Array(9).fill("");
  const currentMark = gameState?.current_player ?? "x";
  const currentPosition = currentMark === "x" ? 0 : 1;
  const isMyTurn = myPosition !== null && myPosition === currentPosition && gameState?.status === "open";
  const winLine = gameState ? findWinningLine(gameState.board, gameState.winner) : [];

  return (
    <div className="max-w-2xl mx-auto px-4 py-8">
      {/* Header */}
      <div className="mb-6">
        <h1 className="text-5xl font-display text-carved">Tic Tac Toe</h1>
      </div>

      {/* Player cards */}
      <div className="flex gap-3 mb-6">
        {([0, 1] as const).map((position) => (
          <PlayerCard
            key={position}
            label={position === 0 ? "X" : "O"}
            name={positionNames[position] ?? (position === 0 ? "X" : "O")}
            isActive={gameState?.status === "open" && currentPosition === position}
            isCurrentUser={myPosition === position}
            connected={connectedPositions.includes(position)}
            secondsLeft={currentPosition === position ? secondsLeft : 0}
            maxSeconds={timePerMove}
          />
        ))}
      </div>

      {/* Status */}
      {gameState && (
        <div
          className={`text-center text-xl font-semibold mb-6 text-carved`}
        >
          {statusText(gameState, positionNames)}
          {isMyTurn && " — your move"}
        </div>
      )}

      {/* Board */}
      <div className="grid grid-cols-3 gap-2 max-w-xs mx-auto mb-6">
        {board.map((cell, index) => {
          const isEmpty = cell === "";
          const isWinCell = winLine.includes(index);
          const canClick = isMyTurn && isEmpty;
          return (
            <button
              key={index}
              onClick={() => canClick && makeMove(index)}
              disabled={!canClick}
              className={[
                "aspect-square flex items-center justify-center border border-[#585858] text-4xl font-bold transition-colors select-none",
                isWinCell
                  ? "bg-purple-800 border-purple-500"
                  : "metal-panel",
                canClick ? "hover:brightness-125 cursor-pointer" : "cursor-default",
              ].join(" ")}
            >
              <span
                className={
                  cell === "x"
                    ? "text-purple-400"
                    : cell === "o"
                      ? "text-gold-400"
                      : ""
                }
              >
                {cell === "x" ? "X" : cell === "o" ? "O" : ""}
              </span>
            </button>
          );
        })}
      </div>

      {/* Error */}
      {wsError && (
        <div className="mb-4 bg-red-900 border border-red-700 px-4 py-3 text-red-200 text-sm">
          {wsError}
        </div>
      )}
    </div>
  );
}
