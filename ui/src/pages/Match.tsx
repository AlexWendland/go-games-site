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
  const state = (location.state ?? {}) as MatchLocationState;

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
      myPosition={state.myPosition ?? null}
      positionNames={state.positionNames ?? {}}
      settings={state.settings ?? {}}
    />
  );
}
