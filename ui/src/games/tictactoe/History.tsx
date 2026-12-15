import { useState } from "react";
import type { HistoryComponentProps } from "../types";
import { TicTacToeBoard } from "./components/Board";
import { findWinningLine, statusText } from "./components/utils";
import type { TicTacToeState } from "./components/utils";
import { PlayerCard } from "../../components/match/PlayerCard";
import { HistoryControls } from "../../components/HistoryControls";

const EMPTY_STATE: TicTacToeState = {
  board: Array(9).fill("") as string[],
  current_player: "x",
  status: "open",
  winner: "",
  turn_deadline_unix: 0,
};

function parseTicTacToeState(raw: unknown): TicTacToeState {
  const state = raw as TicTacToeState;
  if (!Array.isArray(state?.board)) return EMPTY_STATE;
  return state;
}

export function TicTacToeHistory({ events, players }: HistoryComponentProps) {
  const [step, setStep] = useState(events.length);

  const positionNames: Record<number, string> = {
    0: players["0"]?.display_name ?? "X",
    1: players["1"]?.display_name ?? "O",
  };

  const currentState =
    step > 0 ? parseTicTacToeState(events[step - 1].new_state) : EMPTY_STATE;

  const winLine = findWinningLine(currentState.board, currentState.winner);

  const finalState =
    events.length > 0 ? parseTicTacToeState(events[events.length - 1].new_state) : null;

  return (
    <div className="max-w-2xl mx-auto px-4 py-8">
      <div className="mb-6">
        <h1 className="text-5xl font-display text-carved">Tic Tac Toe</h1>
        {finalState && (
          <p className="text-carved mt-1 text-lg">
            {statusText(finalState, positionNames)}
          </p>
        )}
      </div>

      <div className="flex gap-3 mb-6">
        {([0, 1] as const).map((position) => (
          <PlayerCard
            key={position}
            label={position === 0 ? "X" : "O"}
            name={positionNames[position]}
            isActive={false}
            isCurrentUser={false}
            connected={false}
            showConnected={false}
            secondsLeft={0}
            maxSeconds={0}
          />
        ))}
      </div>

      <TicTacToeBoard board={currentState.board} winLine={winLine} />

      <HistoryControls step={step} maxStep={events.length} onStep={setStep} />
    </div>
  );
}
