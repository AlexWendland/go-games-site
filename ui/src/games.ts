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
];

export function getGame(id: string): GameConfig | undefined {
  return GAMES.find((game) => game.id === id);
}
