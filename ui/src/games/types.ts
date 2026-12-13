export type SettingsPanelProps = {
  settings: Record<string, unknown>;
  isHost: boolean;
  onUpdate: (settings: Record<string, unknown>) => void;
};

export type MatchComponentProps = {
  matchId: string;
  myPosition: number | null;
  positionNames: Record<number, string>;
  settings: Record<string, unknown>;
};
