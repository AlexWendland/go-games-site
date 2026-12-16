import type { ComponentType } from "react";
import type { SettingsPanelProps, MatchComponentProps, HistoryComponentProps } from "./games/types";

export type { SettingsPanelProps, MatchComponentProps, HistoryComponentProps };

export type GameConfig = {
  id: string;
  displayName: string;
  description: string;
  maxPlayers: number;
  positionLabels: string[];
  SettingsPanel: ComponentType<SettingsPanelProps> | null;
  MatchComponent: ComponentType<MatchComponentProps> | null;
  HistoryComponent: ComponentType<HistoryComponentProps> | null;
};

// Imported here so the registry is the single place to add new games.
import { TicTacToeSettingsPanel } from "./games/tictactoe/SettingsPanel";
import { TicTacToeMatch } from "./games/tictactoe/Match";
import { TicTacToeHistory } from "./games/tictactoe/History";
import { UltimateMatch } from "./games/ultimate/Match";
import { UltimateHistory } from "./games/ultimate/History";
import { UltimateSettingsPanel } from "./games/ultimate/SettingsPanel";
import { TopConnectFourSettingsPanel } from "./games/topconnectfour/SettingsPanel";
import { TopConnectFourMatch } from "./games/topconnectfour/Match";
import { TopConnectFourHistory } from "./games/topconnectfour/History";
import { WizardSettingsPanel } from "./games/wizard/SettingsPanel";
import { WizardMatch } from "./games/wizard/Match";
import { WizardHistory } from "./games/wizard/History";
import { QuantumSettingsPanel } from "./games/quantum/SettingsPanel";
import { QuantumMatch } from "./games/quantum/Match";
import { QuantumHistory } from "./games/quantum/History";

export const GAMES: GameConfig[] = [
  {
    id: "tictactoe",
    displayName: "Tic Tac Toe",
    description: "Classic 3×3 strategy game. First to get three in a row wins.",
    maxPlayers: 2,
    positionLabels: ["X", "O"],
    SettingsPanel: TicTacToeSettingsPanel,
    MatchComponent: TicTacToeMatch,
    HistoryComponent: TicTacToeHistory,
  },
  {
    id: "ultimate",
    displayName: "Ultimate Tic Tac Toe",
    description: "Nine boards in one. Win sectors to claim the meta-board.",
    maxPlayers: 2,
    positionLabels: ["X", "O"],
    SettingsPanel: UltimateSettingsPanel,
    MatchComponent: UltimateMatch,
    HistoryComponent: UltimateHistory,
  },
  {
    id: "topconnectfour",
    displayName: "Topological Connect Four",
    description: "Connect four in a row on a board with exotic topology — torus, Möbius strip, Klein bottle, and more.",
    maxPlayers: 4,
    positionLabels: ["P1", "P2", "P3", "P4"],
    SettingsPanel: TopConnectFourSettingsPanel,
    MatchComponent: TopConnectFourMatch,
    HistoryComponent: TopConnectFourHistory,
  },
  {
    id: "wizard",
    displayName: "Wizard",
    description: "Trick-taking card game. Bid the exact number of tricks you'll win each round.",
    maxPlayers: 6,
    positionLabels: ["P1", "P2", "P3", "P4", "P5", "P6"],
    SettingsPanel: WizardSettingsPanel,
    MatchComponent: WizardMatch,
    HistoryComponent: WizardHistory,
  },
  {
    id: "quantum",
    displayName: "Quantum Go Fish",
    description: "Logic deduction card game. Cards exist in superposition — collapse the quantum states to win all 4 of a suit.",
    maxPlayers: 6,
    positionLabels: ["P1", "P2", "P3", "P4", "P5", "P6"],
    SettingsPanel: QuantumSettingsPanel,
    MatchComponent: QuantumMatch,
    HistoryComponent: QuantumHistory,
  },
];

export function getGame(id: string): GameConfig | undefined {
  return GAMES.find((game) => game.id === id);
}
