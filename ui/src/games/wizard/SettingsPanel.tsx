import type { SettingsPanelProps } from "../types";
import { Dial } from "../../components/Dial";

const PLAYER_OPTIONS = [3, 4, 5, 6] as const;

export function WizardSettingsPanel({ settings, isHost, onUpdate }: SettingsPanelProps) {
  const maxPlayers = typeof settings.max_players === "number" ? settings.max_players : 4;

  return (
    <div className="text-sm">
      <Dial
        label="Players"
        options={PLAYER_OPTIONS}
        value={maxPlayers}
        format={(v) => `${v}`}
        onChange={isHost ? (v) => onUpdate({ ...settings, max_players: v }) : undefined}
      />
    </div>
  );
}
