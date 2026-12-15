import type { ComponentType } from "react";
import type { SettingsPanelProps, MatchComponentProps } from "./games/types";

export type { SettingsPanelProps, MatchComponentProps };

export type GameConfig = {
  id: string;
  displayName: string;
  description: string;
  maxPlayers: number;
  positionLabels: string[];
  SettingsPanel: ComponentType<SettingsPanelProps> | null;
  MatchComponent: ComponentType<MatchComponentProps> | null;
};

// Imported here so the registry is the single place to add new games.
import { TicTacToeSettingsPanel } from "./games/tictactoe/SettingsPanel";
import { TicTacToeMatch } from "./games/tictactoe/Match";
import { UltimateMatch } from "./games/ultimate/Match";
import { UltimateSettingsPanel } from "./games/ultimate/SettingsPanel";

export const GAMES: GameConfig[] = [
  {
    id: "tictactoe",
    displayName: "Tic Tac Toe",
    description: "Classic 3×3 strategy game. First to get three in a row wins.",
    maxPlayers: 2,
    positionLabels: ["X", "O"],
    SettingsPanel: TicTacToeSettingsPanel,
    MatchComponent: TicTacToeMatch,
  },
  {
    id: "ultimate",
    displayName: "Ultimate Tic Tac Toe",
    description: "Nine boards in one. Win sectors to claim the meta-board.",
    maxPlayers: 2,
    positionLabels: ["X", "O"],
    SettingsPanel: UltimateSettingsPanel,
    MatchComponent: UltimateMatch,
  },
];

export function getGame(id: string): GameConfig | undefined {
  return GAMES.find((game) => game.id === id);
}
