import type { SettingsPanelProps } from "../types";
import { Dial } from "../../components/Dial";
import { Toggle } from "../../components/Toggle";

type TicTacToeSettings = {
  time_per_move?: number;
  starting_player?: "x" | "o";
};

const TIME_OPTIONS = [5, 10, 15, 30, 60, 90] as const;
const STARTING_OPTIONS = ["x", "o"] as const;


export function TicTacToeSettingsPanel({
  settings,
  isHost,
  onUpdate,
}: SettingsPanelProps) {
  const typed = settings as TicTacToeSettings;
  const timePerMove = typed.time_per_move ?? 30;
  const startingPlayer = typed.starting_player ?? "x";

  return (
    <div className="text-sm">
      <Dial
        label="Time per move"
        options={TIME_OPTIONS}
        value={timePerMove}
        format={(v) => `${v}s`}
        onChange={
          isHost
            ? (v) => onUpdate({ ...settings, time_per_move: v })
            : undefined
        }
      />
      <div className="flex items-center justify-between py-2.5 border-b border-[#585858] last:border-0">
        <span className="text-xs uppercase tracking-wider text-gray-500">Starting player</span>
        <Toggle
          options={STARTING_OPTIONS}
          value={startingPlayer}
          format={(v) => v.toUpperCase()}
          onChange={isHost ? (v) => onUpdate({ ...settings, starting_player: v }) : undefined}
        />
      </div>
    </div>
  );
}
