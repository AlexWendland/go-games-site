import { useState } from "react";
import type { HistoryComponentProps } from "../types";
import { Board } from "./components/Board";
import { HistoryControls } from "../../components/HistoryControls";
import { PlayerCard } from "../../components/match/PlayerCard";

type TopConnectFourState = {
  board: number[][];
  winner: number;
  winning_line: [number, number][];
  available_moves: [number, number][];
  current_move: number;
  status: string;
  board_size: number;
  num_players: number;
  geometry: string;
  gravity: string;
};

const GEOMETRY_NAMES: Record<string, string> = {
  no_geometry: "No Geometry",
  torus: "Torus",
  band: "Band",
  mobius: "Möbius Strip",
  klein: "Klein Bottle",
  rp2: "Real Projective Plane",
  sphere: "Sphere",
};

export function TopConnectFourHistory({ events, players }: HistoryComponentProps) {
  const [step, setStep] = useState(events.length);

  const finalState = events.length > 0
    ? (events[events.length - 1].new_state as TopConnectFourState)
    : null;

  const currentState = step > 0
    ? (events[step - 1].new_state as TopConnectFourState)
    : null;

  const boardSize = finalState?.board_size ?? 8;
  const numPlayers = finalState?.num_players ?? 2;
  const geometry = finalState?.geometry ?? "torus";

  const positionNames: Record<number, string> = {};
  for (let i = 0; i < numPlayers; i++) {
    positionNames[i] = players[String(i)]?.display_name ?? `Player ${i + 1}`;
  }

  function statusText() {
    if (!finalState) return "";
    if (finalState.winner >= 0) {
      const name = positionNames[finalState.winner] ?? `Player ${finalState.winner + 1}`;
      return `${name} wins`;
    }
    return "Draw";
  }

  // Reconstruct board up to the viewed step.
  // The state at step N is the state after the Nth event.
  const viewedBoard = currentState?.board ?? Array.from({ length: boardSize }, () =>
    Array(boardSize).fill(-1)
  );
  const winningLine = step === events.length && finalState
    ? (finalState.winner >= 0 ? finalState.winning_line : [])
    : [];
  const displayedMove = currentState?.current_move ?? 0;

  return (
    <div className="max-w-2xl mx-auto px-4 py-8">
      <div className="mb-6">
        <h1 className="text-5xl font-display text-carved">Topological Connect Four</h1>
        <p className="text-carved text-sm mt-1">
          {GEOMETRY_NAMES[geometry] ?? geometry}
        </p>
        {finalState && (
          <p className="text-carved mt-1 text-lg">{statusText()}</p>
        )}
      </div>

      <div className="flex flex-wrap gap-2 mb-6">
        {Array.from({ length: numPlayers }, (_, i) => (
          <PlayerCard
            key={i}
            label={`P${i + 1}`}
            name={positionNames[i]}
            isActive={false}
            isCurrentUser={false}
            connected={false}
            showConnected={false}
            secondsLeft={0}
            maxSeconds={0}
          />
        ))}
      </div>

      <Board
        board={viewedBoard}
        boardSize={boardSize}
        numPlayers={numPlayers}
        geometry={geometry}
        winningLine={winningLine}
        availableMoves={[]}
        currentViewedMove={displayedMove}
        currentPlayer={null}
        myPosition={null}
        gameOver={true}
        onMove={() => {}}
      />

      <div className="mt-4">
        <HistoryControls step={step} maxStep={events.length} onStep={setStep} />
      </div>
    </div>
  );
}
