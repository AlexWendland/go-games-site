import { useState } from "react";
import type { HistoryComponentProps } from "../types";
import { UltimateBoard } from "./components/Board";
import { statusText } from "./components/utils";
import type { UltimateState } from "./components/utils";
import { PlayerCard } from "../../components/match/PlayerCard";
import { HistoryControls } from "../../components/HistoryControls";

const EMPTY_STATE: UltimateState = {
  moves: Array(81).fill(null) as (number | null)[],
  sector_to_play: null,
  sectors_owned: Array(9).fill(null) as (number | null)[],
  winner: null,
  winning_line: [],
  move_number: 0,
  status: "open",
  turn_deadline_unix: 0,
  remaining_time: [0, 0],
};

function parseUltimateState(raw: unknown): UltimateState {
  const state = raw as UltimateState;
  if (!Array.isArray(state?.moves)) return EMPTY_STATE;
  return state;
}

export function UltimateHistory({ events, players }: HistoryComponentProps) {
  const [step, setStep] = useState(events.length);

  const positionNames: Record<number, string> = {
    0: players["0"]?.display_name ?? "X",
    1: players["1"]?.display_name ?? "O",
  };

  const currentState =
    step > 0 ? parseUltimateState(events[step - 1].new_state) : EMPTY_STATE;

  const finalState =
    events.length > 0 ? parseUltimateState(events[events.length - 1].new_state) : null;

  return (
    <div className="max-w-2xl mx-auto px-4 py-8">
      <div className="mb-6">
        <h1 className="text-5xl font-display text-carved">Ultimate Tic Tac Toe</h1>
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

      <UltimateBoard state={currentState} />

      <HistoryControls step={step} maxStep={events.length} onStep={setStep} />
    </div>
  );
}
