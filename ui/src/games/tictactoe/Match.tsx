import { useCallback, useEffect, useRef, useState } from "react";
import type { MatchComponentProps } from "../types";
import { PlayerCard } from "../../components/match/PlayerCard";

function getWsUrl(path: string): string {
  return window.location.origin.replace(/^http/, "ws") + path;
}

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
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    const ws = new WebSocket(getWsUrl(`/api/match/${matchId}/ws`));
    wsRef.current = ws;
    ws.onopen = () => {
      setConnected(true);
      setWsError(null);
    };
    ws.onclose = () => setConnected(false);
    ws.onerror = () => setWsError("Connection failed — check the match ID and try again.");
    ws.onmessage = (event: MessageEvent<string>) => {
      let message: ServerMessage;
      try {
        message = JSON.parse(event.data) as ServerMessage;
      } catch {
        return;
      }
      if (message.type === "state") {
        setGameState(message.payload as TicTacToeState);
        setWsError(null);
      } else if (message.type === "error") {
        const payload = message.payload as { message: string };
        setWsError(payload.message);
      }
    };
    return () => ws.close();
  }, [matchId]);

  const makeMove = useCallback(
    (position: number) => {
      if (wsRef.current?.readyState === WebSocket.OPEN) {
        wsRef.current.send(JSON.stringify({ position }));
      }
    },
    [],
  );

  return { gameState, wsError, connected, makeMove };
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

export function TicTacToeMatch({ matchId, myPosition, positionNames, settings }: MatchComponentProps) {
  const { gameState, wsError, connected, makeMove } = useMatchWebSocket(matchId);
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
        <p className="text-gray-400 text-center">Connecting…</p>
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
      <div className="flex items-center justify-between mb-6">
        <h1 className="text-3xl font-bold text-orange-200">Tic Tac Toe</h1>
        <span
          className={`text-xs px-2 py-1 rounded-full font-medium ${
            connected ? "bg-green-900 text-green-300" : "bg-gray-700 text-gray-400"
          }`}
        >
          {connected ? "Connected" : "Connecting…"}
        </span>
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
            secondsLeft={currentPosition === position ? secondsLeft : 0}
            maxSeconds={timePerMove}
          />
        ))}
      </div>

      {/* Status */}
      {gameState && (
        <div
          className={`text-center text-xl font-semibold mb-6 ${
            gameState.status === "finished"
              ? gameState.winner === "draw"
                ? "text-gray-300"
                : "text-orange-300"
              : isMyTurn
                ? "text-green-400"
                : "text-gray-400"
          }`}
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
                "aspect-square flex items-center justify-center rounded-lg border text-4xl font-bold transition-colors select-none",
                isWinCell
                  ? "bg-orange-900/50 border-orange-500"
                  : "bg-gray-800 border-gray-700",
                canClick ? "hover:bg-gray-700 hover:border-gray-500 cursor-pointer" : "cursor-default",
              ].join(" ")}
            >
              <span
                className={
                  cell === "x"
                    ? "text-orange-400"
                    : cell === "o"
                      ? "text-blue-400"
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
        <div className="bg-red-900/40 border border-red-700 rounded-md px-4 py-3 text-red-300 text-sm">
          {wsError}
        </div>
      )}
    </div>
  );
}
