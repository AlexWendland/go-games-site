import type { SettingsPanelProps } from "../types";
import { Toggle } from "../../components/Toggle";
import { Dial } from "../../components/Dial";

type TopConnectFourSettings = {
  max_players?: number;
  board_size?: number;
  gravity?: "none" | "bottom" | "edge";
  geometry?: "no_geometry" | "torus" | "band" | "mobius" | "klein" | "rp2" | "sphere";
};

const PLAYER_OPTIONS = [2, 3, 4, 5, 6, 7, 8] as const;
const BOARD_OPTIONS = [6, 7, 8, 9, 10] as const;
const GRAVITY_OPTIONS = ["none", "bottom", "edge"] as const;
const GEOMETRY_OPTIONS = ["no_geometry", "torus", "band", "mobius", "klein", "rp2", "sphere"] as const;

const GRAVITY_LABELS: Record<string, string> = {
  none: "Free",
  bottom: "Down",
  edge: "Edge",
};

const GEOMETRY_LABELS: Record<string, string> = {
  no_geometry: "Flat",
  torus: "Torus",
  band: "Band",
  mobius: "Möbius",
  klein: "Klein",
  rp2: "RP²",
  sphere: "Sphere",
};

export function TopConnectFourSettingsPanel({ settings, isHost, onUpdate }: SettingsPanelProps) {
  const typed = settings as TopConnectFourSettings;
  const maxPlayers = typed.max_players ?? 2;
  const boardSize = typed.board_size ?? 8;
  const gravity = typed.gravity ?? "edge";
  const geometry = typed.geometry ?? "torus";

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
        label="Board size"
        options={BOARD_OPTIONS}
        value={boardSize}
        format={(v) => `${v}×${v}`}
        onChange={isHost ? (v) => onUpdate({ ...settings, board_size: v }) : undefined}
      />
      <div className="flex items-center justify-between py-2.5 border-b border-[#585858] last:border-0">
        <span className="text-xs uppercase tracking-wider text-gray-300">Gravity</span>
        <Toggle
          options={GRAVITY_OPTIONS}
          value={gravity}
          format={(v) => GRAVITY_LABELS[v] ?? v}
          onChange={isHost ? (v) => onUpdate({ ...settings, gravity: v }) : undefined}
        />
      </div>
      <div className="flex items-center justify-between py-2.5 border-b border-[#585858] last:border-0">
        <span className="text-xs uppercase tracking-wider text-gray-300">Geometry</span>
        <Toggle
          options={GEOMETRY_OPTIONS}
          value={geometry}
          format={(v) => GEOMETRY_LABELS[v] ?? v}
          onChange={isHost ? (v) => onUpdate({ ...settings, geometry: v }) : undefined}
        />
      </div>
    </div>
  );
}
