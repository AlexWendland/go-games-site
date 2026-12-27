import type { SettingsPanelProps } from "../types";
import { Dial } from "../../components/Dial";
import { Toggle } from "../../components/Toggle";

const PLAYER_OPTIONS = [3, 4, 5, 6] as const;
const TIME_OPTIONS = [15, 30, 60, 90, 120] as const;
const ON_OFF_OPTIONS = ["on", "off"] as const;

const HOUSE_RULES = [
  { key: "last_winner_leads", label: "Last winner leads next round" },
  { key: "bid_total_restricted", label: "Bids can't equal tricks (round 4+)" },
  { key: "hidden_first_round", label: "Hidden first round" },
] as const;

export function WizardSettingsPanel({ settings, isHost, onUpdate }: SettingsPanelProps) {
  const maxPlayers = typeof settings.max_players === "number" ? settings.max_players : 4;
  const timePerMove = typeof settings.time_per_move === "number" ? settings.time_per_move : 60;

  return (
    <div className="text-sm">
      <Dial
        label="Players"
        options={PLAYER_OPTIONS}
        value={maxPlayers}
        format={(v) => `${v}`}
        onChange={isHost ? (v) => onUpdate({ ...settings, max_players: v }) : undefined}
      />
      <Dial
        label="Time per move"
        options={TIME_OPTIONS}
        value={timePerMove}
        format={(v) => `${v}s`}
        onChange={isHost ? (v) => onUpdate({ ...settings, time_per_move: v }) : undefined}
      />
      {HOUSE_RULES.map(({ key, label }) => (
        <div
          key={key}
          role="group"
          aria-label={label}
          className="flex items-center justify-between gap-3 py-2.5 border-b border-[#585858] last:border-0"
        >
          <span className="text-xs uppercase tracking-wider text-gray-300 min-w-0 break-words">{label}</span>
          <div className="shrink-0">
            <Toggle
              options={ON_OFF_OPTIONS}
              value={settings[key] === false ? "off" : "on"}
              format={(v) => (v === "on" ? "On" : "Off")}
              onChange={isHost ? (v) => onUpdate({ ...settings, [key]: v === "on" }) : undefined}
            />
          </div>
        </div>
      ))}
    </div>
  );
}
