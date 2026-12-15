import { useState, useEffect, useRef } from "react";
import { useParams, useLocation } from "react-router-dom";
import { apiFetch } from "../api/client";
import { getGame } from "../games";
import type { GameHistoryEvent, PlayerInfo } from "../games/types";
import { FullPageMessage } from "../components/FullPageMessage";
import { LobbyView } from "../components/LobbyView";
import type { MatchStartState } from "../components/LobbyView";

type GameMetadata = {
  game_id: string;
  game_type: string;
  status: "lobby" | "open" | "finished";
  players: Record<string, PlayerInfo>;
};

type HistoryData = {
  events: GameHistoryEvent[];
};

type MatchNavigationState = {
  myPosition?: number | null;
  positionNames?: Record<number, string>;
  settings?: Record<string, unknown>;
};

export default function Game() {
  const { id: gameId } = useParams<{ id: string }>();
  const location = useLocation();
  const navigationState = (location.state ?? {}) as MatchNavigationState;

  // Restore from sessionStorage on mount if navigation state is missing (e.g. page refresh).
  const [storedState] = useState<MatchNavigationState>(() => {
    if (navigationState.myPosition !== undefined || !gameId) return {};
    try {
      const saved = sessionStorage.getItem(`match:${gameId}`);
      return saved ? (JSON.parse(saved) as MatchNavigationState) : {};
    } catch {
      return {};
    }
  });

  // Captured once so the persist effect below does not re-run on every render.
  const navigationStateRef = useRef(navigationState);

  // Persist navigation state to sessionStorage so a refresh can recover it.
  useEffect(() => {
    const state = navigationStateRef.current;
    if (!gameId || state.myPosition === undefined) return;
    try {
      sessionStorage.setItem(`match:${gameId}`, JSON.stringify(state));
    } catch {}
  }, [gameId]);

  const [gameMetadata, setGameMetadata] = useState<GameMetadata | null>(null);
  const [loading, setLoading] = useState(true);
  const [notFound, setNotFound] = useState(false);
  const [serverError, setServerError] = useState(false);

  useEffect(() => {
    if (!gameId) return;
    const controller = new AbortController();
    const { signal } = controller;

    apiFetch(`/api/game/${gameId}`, { signal })
      .then((res) => {
        if (signal.aborted) return;
        if (res.status === 404) { setNotFound(true); setLoading(false); return; }
        if (!res.ok) { setServerError(true); setLoading(false); return; }
        return res.json() as Promise<GameMetadata>;
      })
      .then((data) => {
        if (signal.aborted || !data) return;
        setGameMetadata(data);
        setLoading(false);
      })
      .catch(() => {
        if (signal.aborted) return;
        setServerError(true);
        setLoading(false);
      });

    return () => controller.abort();
  }, [gameId]);

  // Set when transitioning from lobby to match within this page session.
  // Bypasses the API status so the match renders without waiting for a re-fetch.
  const [matchNavState, setMatchNavState] = useState<MatchStartState | null>(null);

  // Persist matchNavState to sessionStorage so a refresh after lobby→match transition
  // doesn't drop the player back to spectator.
  useEffect(() => {
    if (!gameId || !matchNavState) return;
    try {
      sessionStorage.setItem(`match:${gameId}`, JSON.stringify(matchNavState));
    } catch {}
  }, [gameId, matchNavState]);

  const [historyData, setHistoryData] = useState<HistoryData | null>(null);
  const [historyError, setHistoryError] = useState(false);

  useEffect(() => {
    if (!gameId || !gameMetadata || gameMetadata.status !== "finished") return;
    const controller = new AbortController();
    const { signal } = controller;

    apiFetch(`/api/game/${gameId}/history`, { signal })
      .then((res) => {
        if (signal.aborted) return;
        if (!res.ok) { setHistoryError(true); return; }
        return res.json() as Promise<HistoryData>;
      })
      .then((data) => {
        if (signal.aborted || !data) return;
        setHistoryData(data);
      })
      .catch(() => {
        if (signal.aborted) return;
        setHistoryError(true);
      });

    return () => controller.abort();
  }, [gameId, gameMetadata]);

  if (loading) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-24 text-center">
        <p className="text-carved">Loading…</p>
      </div>
    );
  }

  if (notFound) {
    return (
      <FullPageMessage
        heading="Game Not Found"
        body="That game doesn't exist or has been removed."
        linkHref="/"
        linkLabel="Back to games"
      />
    );
  }

  if (serverError || !gameMetadata) {
    return (
      <FullPageMessage
        heading="Something Went Wrong"
        body="Could not load the game. Try again later."
        linkHref="/"
        linkLabel="Back to games"
      />
    );
  }

  const game = getGame(gameMetadata.game_type);

  if (!game) {
    return (
      <FullPageMessage
        heading="Unknown Game"
        body={`No UI for game type "${gameMetadata.game_type}".`}
        linkHref="/"
        linkLabel="Back to games"
      />
    );
  }

  // Show lobby UI when the game hasn't started yet, unless we just transitioned
  // from the lobby (matchNavState or existing navigation/session state indicates a match).
  const hasMatchState =
    matchNavState !== null ||
    navigationState.myPosition !== undefined ||
    storedState.myPosition !== undefined;

  if (gameMetadata.status === "lobby" && !hasMatchState) {
    return (
      <LobbyView
        gameId={gameId ?? ""}
        game={game}
        onGameStarted={setMatchNavState}
      />
    );
  }

  // History is loading when the game is finished but neither data nor an error has arrived yet.
  const historyLoading = gameMetadata.status === "finished" && historyData === null && !historyError;

  if (gameMetadata.status === "finished") {
    if (historyLoading) {
      return (
        <div className="max-w-2xl mx-auto px-4 py-24 text-center">
          <p className="text-carved">Loading history…</p>
        </div>
      );
    }

    if (historyError || !historyData) {
      return (
        <FullPageMessage
          heading="Could Not Load History"
          body="Game history is unavailable. Try again later."
          linkHref="/"
          linkLabel="Back to games"
        />
      );
    }

    if (!game.HistoryComponent) {
      return (
        <FullPageMessage
          heading="History Unavailable"
          body={`No history viewer for game type "${gameMetadata.game_type}".`}
          linkHref="/"
          linkLabel="Back to games"
        />
      );
    }

    return (
      <game.HistoryComponent
        gameId={gameId ?? ""}
        events={historyData.events}
        players={gameMetadata.players}
      />
    );
  }

  if (!game.MatchComponent) {
    return (
      <FullPageMessage
        heading="Unknown Game"
        body={`No UI for game type "${gameMetadata.game_type}".`}
        linkHref="/"
        linkLabel="Back to games"
      />
    );
  }

  const myPosition = matchNavState?.myPosition ?? navigationState.myPosition ?? storedState.myPosition ?? null;
  const settings = matchNavState?.settings ?? navigationState.settings ?? storedState.settings ?? {};

  // Fall back to player names from the API when navigating directly to a live game URL.
  const positionNames: Record<number, string> =
    matchNavState?.positionNames ??
    navigationState.positionNames ??
    storedState.positionNames ??
    Object.fromEntries(
      Object.entries(gameMetadata.players).map(([pos, info]) => [parseInt(pos, 10), info.display_name]),
    );

  return (
    <game.MatchComponent
      matchId={gameId ?? ""}
      myPosition={myPosition}
      positionNames={positionNames}
      settings={settings}
    />
  );
}
