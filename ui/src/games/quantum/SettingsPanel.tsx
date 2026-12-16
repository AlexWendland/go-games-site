import type { SettingsPanelProps } from "../types";
import { Dial } from "../../components/Dial";

const PLAYER_OPTIONS = [3, 4, 5, 6] as const;

const HINT_LABELS = ["Off", "Track", "Full"];

export function QuantumSettingsPanel({ settings, isHost, onUpdate }: SettingsPanelProps) {
  const maxPlayers = typeof settings.max_players === "number" ? settings.max_players : 4;
  const maxHintLevel = typeof settings.max_hint_level === "number" ? settings.max_hint_level : 2;

  return (
    <div className="flex flex-col gap-6 items-center">
      <Dial
        label="Players"
        options={PLAYER_OPTIONS}
        value={maxPlayers}
        format={(v) => `${v}`}
        onChange={isHost ? (v) => onUpdate({ ...settings, max_players: v }) : undefined}
      />
      {isHost && (
        <div className="flex flex-col items-center gap-2">
          <span className="text-carved text-sm uppercase tracking-widest">Max Hints</span>
          <div className="flex gap-2">
            {HINT_LABELS.map((label, i) => (
              <button
                key={i}
                onClick={() => onUpdate({ ...settings, max_hint_level: i })}
                className={`metal-panel border-2 px-3 py-2 text-sm text-white ${
                  maxHintLevel === i
                    ? "border-purple-600 bg-purple-900"
                    : "border-[#707070] hover:border-purple-600"
                }`}
              >
                {label}
              </button>
            ))}
          </div>
          <span className="text-carved text-xs">
            {maxHintLevel === 0 && "Players see only card counts"}
            {maxHintLevel === 1 && "Players see their declared cards"}
            {maxHintLevel === 2 && "Players see all deduced cards"}
          </span>
        </div>
      )}
    </div>
  );
}
