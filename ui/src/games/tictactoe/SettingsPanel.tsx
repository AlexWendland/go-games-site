import type { SettingsPanelProps } from "../types";

type TicTacToeSettings = {
  time_per_move?: number;
  starting_player?: "x" | "o";
};

const TIME_OPTIONS = [10, 15, 30, 60, 120] as const;

export function TicTacToeSettingsPanel({ settings, isHost, onUpdate }: SettingsPanelProps) {
  const typed = settings as TicTacToeSettings;
  const timePerMove = typed.time_per_move ?? 30;
  const startingPlayer = typed.starting_player ?? "x";

  if (!isHost) {
    return (
      <div className="flex gap-6 text-sm text-gray-300">
        <span>
          Time per move: <strong>{timePerMove}s</strong>
        </span>
        <span>
          Starting player: <strong>{startingPlayer.toUpperCase()}</strong>
        </span>
      </div>
    );
  }

  return (
    <div className="flex flex-wrap gap-4 text-sm">
      <label className="flex items-center gap-2 text-gray-300">
        Time per move:
        <select
          value={timePerMove}
          onChange={(e) => onUpdate({ ...settings, time_per_move: Number(e.target.value) })}
          className="bg-gray-700 text-gray-100 rounded px-2 py-1"
        >
          {TIME_OPTIONS.map((t) => (
            <option key={t} value={t}>
              {t}s
            </option>
          ))}
        </select>
      </label>
      <label className="flex items-center gap-2 text-gray-300">
        Starting player:
        <select
          value={startingPlayer}
          onChange={(e) => onUpdate({ ...settings, starting_player: e.target.value as "x" | "o" })}
          className="bg-gray-700 text-gray-100 rounded px-2 py-1"
        >
          <option value="x">X</option>
          <option value="o">O</option>
        </select>
      </label>
    </div>
  );
}
