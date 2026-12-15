import type { SettingsPanelProps } from "../types";
import { Dial } from "../../components/Dial";
import { Toggle } from "../../components/Toggle";

type UltimateSettings = {
  time_control?: "per_move" | "chess_clock";
  time_per_move?: number;
  total_time?: number;
};

const TIME_PER_MOVE_OPTIONS = [5, 10, 15, 30, 60, 90] as const;
const TOTAL_TIME_OPTIONS = [60, 120, 180, 300, 600] as const;

function formatTotalTime(v: number): string {
  return `${v / 60}m`;
}

export function UltimateSettingsPanel({ settings, isHost, onUpdate }: SettingsPanelProps) {
  const typed = settings as UltimateSettings;
  const timeControl = typed.time_control ?? "per_move";
  const timePerMove = typed.time_per_move ?? 30;
  const totalTime = typed.total_time ?? 300;

  return (
    <div className="text-sm">
      <div className="flex items-center justify-between py-2.5 border-b border-[#585858]">
        <span className="text-xs uppercase tracking-wider text-gray-500">Time control</span>
        <Toggle
          options={["per_move", "chess_clock"] as const}
          value={timeControl}
          format={(v) => (v === "chess_clock" ? "Chess Clock" : "Per Move")}
          onChange={isHost ? (v) => onUpdate({ ...settings, time_control: v }) : undefined}
        />
      </div>
      {timeControl === "per_move" && (
        <Dial
          label="Time per move"
          options={TIME_PER_MOVE_OPTIONS}
          value={timePerMove}
          format={(v) => `${v}s`}
          onChange={isHost ? (v) => onUpdate({ ...settings, time_per_move: v }) : undefined}
        />
      )}
      {timeControl === "chess_clock" && (
        <Dial
          label="Time per player"
          options={TOTAL_TIME_OPTIONS}
          value={totalTime}
          format={formatTotalTime}
          onChange={isHost ? (v) => onUpdate({ ...settings, total_time: v }) : undefined}
        />
      )}
    </div>
  );
}
