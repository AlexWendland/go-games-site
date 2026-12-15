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

export type GameHistoryEvent = {
  sequence_number: number;
  position: number | null;
  payload: unknown;
  new_state: unknown;
  game_status: string;
  created_at: string;
};

export type PlayerInfo = {
  user_id: string;
  display_name: string;
};

export type HistoryComponentProps = {
  gameId: string;
  events: GameHistoryEvent[];
  players: Record<string, PlayerInfo>;
};
