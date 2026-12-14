import { useState, useEffect } from "react";
import { useParams, useLocation } from "react-router-dom";
import { getGame } from "../games";

type MatchLocationState = {
  myPosition?: number | null;
  positionNames?: Record<number, string>;
  settings?: Record<string, unknown>;
};

export default function Match() {
  const { gameType, id: matchId } = useParams<{ gameType: string; id: string }>();
  const location = useLocation();
  const navigationState = (location.state ?? {}) as MatchLocationState;

  // Restore from sessionStorage on mount if navigation state is missing (e.g. page refresh).
  const [storedState] = useState<MatchLocationState>(() => {
    if (navigationState.myPosition !== undefined || !matchId) return {};
    try {
      const saved = sessionStorage.getItem(`match:${matchId}`);
      return saved ? (JSON.parse(saved) as MatchLocationState) : {};
    } catch {
      return {};
    }
  });

  // Persist navigation state to sessionStorage so a refresh can recover it.
  useEffect(() => {
    if (!matchId || navigationState.myPosition === undefined) return;
    try {
      sessionStorage.setItem(`match:${matchId}`, JSON.stringify(navigationState));
    } catch {}
  }, [matchId, navigationState]);

  const myPosition = navigationState.myPosition ?? storedState.myPosition ?? null;
  const positionNames = navigationState.positionNames ?? storedState.positionNames ?? {};
  const settings = navigationState.settings ?? storedState.settings ?? {};

  const game = getGame(gameType ?? "");

  if (!game) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-8">
        <p className="text-red-400">Unknown game type: {gameType}</p>
      </div>
    );
  }

  if (!game.MatchComponent) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-8">
        <p className="text-red-400">No match UI for game type: {gameType}</p>
      </div>
    );
  }

  return (
    <game.MatchComponent
      matchId={matchId ?? ""}
      myPosition={myPosition}
      positionNames={positionNames}
      settings={settings}
    />
  );
}
