export type SettingsPanelProps = {
  settings: Record<string, unknown>;
  isHost: boolean;
  onUpdate: (settings: Record<string, unknown>) => void;
};
