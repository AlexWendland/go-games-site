import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { apiFetch } from "../api/client";
import { getGame } from "../games";
import type { GameConfig } from "../games";
import { FloppyDisk, JoinIcon, LeaveIcon } from "../components/icons";
import { FullPageMessage } from "../components/FullPageMessage";
import { getWsUrl } from "../api/client";

// ---------------------------------------------------------------------------
// Types for lobby WebSocket messages
// ---------------------------------------------------------------------------

type PlayerId = { user_id: string };

type PositionedPlayer = {
  position: number;
  player: PlayerId;
};

type LobbyData = {
  host_id: PlayerId | null;
  players: PositionedPlayer[];
  connected_users: PlayerId[];
  settings: Record<string, unknown>;
};

type ServerMessage = {
  type: string;
  sequence_number: number;
  payload: unknown;
};

const emptyLobby: LobbyData = {
  host_id: null,
  players: [],
  connected_users: [],
  settings: {},
};

// ---------------------------------------------------------------------------
// Custom hook
// ---------------------------------------------------------------------------

type LobbyActions = {
  joinPosition: (position: number) => void;
  leavePosition: (position: number) => void;
  startGame: () => void;
  updateSettings: (settings: Record<string, unknown>) => void;
};

function useLobbyWebSocket(
  lobbyId: string,
  onMatchStart: (matchId: string) => void,
): { lobbyData: LobbyData; wsError: string | null; connected: boolean; hasConnected: boolean; connectionFailed: boolean; actions: LobbyActions } {
  const [lobbyData, setLobbyData] = useState<LobbyData>(emptyLobby);
  const [connected, setConnected] = useState(false);
  const [hasConnected, setHasConnected] = useState(false);
  const [connectionFailed, setConnectionFailed] = useState(false);
  const [wsError, setWsError] = useState<string | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  // Ref so the WS effect does not need to reconnect when the callback changes.
  const onMatchStartRef = useRef(onMatchStart);
  useEffect(() => {
    onMatchStartRef.current = onMatchStart;
  });

  useEffect(() => {
    let cancelled = false;
    const ws = new WebSocket(getWsUrl(`/api/lobby/${lobbyId}/ws`));
    wsRef.current = ws;

    ws.onopen = () => {
      if (cancelled) return;
      setConnected(true);
      setHasConnected(true);
      setWsError(null);
    };
    ws.onclose = () => {
      if (cancelled) return;
      setConnected(false);
    };
    ws.onerror = () => {
      if (cancelled) return;
      setConnectionFailed(true);
    };

    ws.onmessage = (event: MessageEvent<string>) => {
      let message: ServerMessage;
      try {
        message = JSON.parse(event.data) as ServerMessage;
      } catch {
        return;
      }

      switch (message.type) {
        case "lobby": {
          const payload = message.payload as Partial<LobbyData>;
          setLobbyData({
            host_id: payload.host_id ?? null,
            players: payload.players ?? [],
            connected_users: payload.connected_users ?? [],
            settings: (payload.settings as Record<string, unknown>) ?? {},
          });
          break;
        }
        case "settings": {
          const payload = message.payload as { settings: Record<string, unknown> };
          setLobbyData((prev) => ({ ...prev, settings: payload.settings ?? {} }));
          break;
        }
        case "game_started": {
          const payload = message.payload as { match_id: string };
          onMatchStartRef.current(payload.match_id);
          break;
        }
        case "error": {
          const payload = message.payload as { message: string };
          setWsError(payload.message);
          break;
        }
      }
    };

    return () => {
      cancelled = true;
      ws.close();
    };
  }, [lobbyId]);

  function send(data: unknown) {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(data));
    }
  }

  const actions: LobbyActions = {
    joinPosition: (position: number) => send({ action: "join", data: { position } }),
    leavePosition: (position: number) => send({ action: "leave", data: { position } }),
    startGame: () => send({ action: "start" }),
    updateSettings: (settings: Record<string, unknown>) =>
      send({ action: "settings", data: settings }),
  };

  return { lobbyData, wsError, connected, hasConnected, connectionFailed, actions };
}

// ---------------------------------------------------------------------------
// Player row
// ---------------------------------------------------------------------------

type PlayerDetails = {
  userId: string;
  displayName: string;
  isCurrentUser: boolean;
  isHost: boolean;
  currentPosition: number | null;
};

type PlayerRowProps = {
  player: PlayerDetails;
  game: GameConfig;
};

function PlayerRow({ player, game }: PlayerRowProps) {
  const { userId, displayName, isCurrentUser, isHost, currentPosition } = player;
  return (
    <div className="flex items-center gap-3 py-2.5 px-4 metal-panel border border-[#585858]">
      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-1.5">
          <span className={`text-sm truncate ${isCurrentUser ? "font-bold text-purple-200" : "font-semibold text-gray-100"}`}>
            {displayName}
          </span>
          {isHost && <span className="text-yellow-400 text-xs">👑</span>}
        </div>
        <span className="text-xs text-gray-500 font-mono truncate block">{userId}</span>
      </div>
      <span className="text-xs text-gray-500 w-28 text-right shrink-0">
        {currentPosition !== null
          ? `Playing as ${game.positionLabels[currentPosition] ?? currentPosition}`
          : "Spectating"}
      </span>
    </div>
  );
}

// ---------------------------------------------------------------------------
// Main lobby page
// ---------------------------------------------------------------------------

export default function Lobby() {
  const { gameType, id: lobbyId } = useParams<{ gameType: string; id: string }>();
  const navigate = useNavigate();
  const { auth } = useAuth();
  const [copySuccess, setCopySuccess] = useState(false);

  const game: GameConfig | undefined = getGame(gameType ?? "");

  // These refs let onMatchStart read the latest lobby state and display names
  // without becoming a stale closure dependency that would reconnect the WS.
  const latestLobbyDataRef = useRef<LobbyData>(emptyLobby);
  const latestDisplayNamesRef = useRef<Map<string, string>>(new Map());

  const onMatchStart = useCallback(
    (matchId: string) => {
      const data = latestLobbyDataRef.current;
      const names = latestDisplayNamesRef.current;
      const userId = auth.status === "authenticated" ? auth.user.user_id : null;
      const resolveLocal = (uid: string): string => {
        if (uid === userId && auth.status === "authenticated") return auth.user.display_name;
        return names.get(uid) ?? uid;
      };
      const positionNames: Record<number, string> = {};
      for (const p of data.players) {
        positionNames[p.position] = resolveLocal(p.player.user_id);
      }
      const myPosition =
        userId !== null
          ? (data.players.find((p) => p.player.user_id === userId)?.position ?? null)
          : null;
      navigate(`/game/${matchId}`, {
        state: { myPosition, positionNames, settings: data.settings },
      });
    },
    [navigate, auth],
  );

  const { lobbyData, wsError, connected, hasConnected, connectionFailed, actions } = useLobbyWebSocket(lobbyId ?? "", onMatchStart);

  // eslint-disable-next-line react/refs -- "latest ref" pattern: written during render so the WS callback always reads fresh state without being a stale closure
  latestLobbyDataRef.current = lobbyData;

  // Fetch display names for connected users. The ref prevents duplicate requests;
  // the effect re-runs whenever the connected list changes (join/leave/connect/disconnect).
  const [displayNames, setDisplayNames] = useState<Map<string, string>>(new Map());
  // eslint-disable-next-line react/refs -- same "latest ref" pattern as above
  latestDisplayNamesRef.current = displayNames;
  const fetchedIds = useRef<Set<string>>(new Set());

  useEffect(() => {
    const unknownIds = lobbyData.connected_users
      .map((u) => u.user_id)
      .filter((id) => !fetchedIds.current.has(id));
    if (unknownIds.length === 0) return;

    unknownIds.forEach((id) => fetchedIds.current.add(id));

    void Promise.all(
      unknownIds.map((id) =>
        apiFetch(`/api/user?user_id=${encodeURIComponent(id)}`)
          .then((r) => (r.ok ? (r.json() as Promise<{ user_id: string; display_name: string }>) : null))
          .catch(() => null),
      ),
    ).then((results) => {
      setDisplayNames((prev) => {
        const next = new Map(prev);
        for (const result of results) {
          if (result) next.set(result.user_id, result.display_name);
        }
        return next;
      });
    });
  }, [lobbyData.connected_users]);

  const currentUserId = auth.status === "authenticated" ? auth.user.user_id : null;
  const isHost = lobbyData.host_id?.user_id === currentUserId;

  // Own name: always live from auth state so it updates immediately after editing.
  // Others: from the fetch cache, falling back to user_id while loading.
  const resolveDisplayName = useCallback(
    (userId: string): string => {
      if (userId === currentUserId && auth.status === "authenticated") {
        return auth.user.display_name;
      }
      return displayNames.get(userId) ?? userId;
    },
    [currentUserId, auth, displayNames],
  );

  // Host first, then alphabetical by user_id.
  const sortedConnectedUsers = useMemo(
    () =>
      [...lobbyData.connected_users].sort((a, b) => {
        const aIsHost = a.user_id === lobbyData.host_id?.user_id;
        const bIsHost = b.user_id === lobbyData.host_id?.user_id;
        if (aIsHost !== bIsHost) return aIsHost ? -1 : 1;
        return a.user_id.localeCompare(b.user_id);
      }),
    [lobbyData.connected_users, lobbyData.host_id],
  );

  if (!game) {
    return <FullPageMessage heading="Game Not Found" body={`There is no game called "${gameType}".`} linkHref="/" linkLabel="Back to games" />;
  }

  if (auth.status === "unauthenticated") {
    return <FullPageMessage heading="Login to Join" body="You need to be logged in to join a game." linkHref="/account" linkLabel="Log In" />;
  }

  if (connectionFailed) {
    return <FullPageMessage heading="Lobby Not Found" body="That lobby doesn't exist or has already closed." linkHref="/" linkLabel="Back to games" />;
  }

  if (!hasConnected) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-24 text-center">
        <p className="text-carved">Connecting…</p>
      </div>
    );
  }

  const myPosition =
    currentUserId !== null
      ? (lobbyData.players.find((p) => p.player.user_id === currentUserId)?.position ?? null)
      : null;
  const allPositionsFilled = lobbyData.players.length === game.maxPlayers;

  function copyLink() {
    navigator.clipboard.writeText(window.location.href).then(() => {
      setCopySuccess(true);
      setTimeout(() => setCopySuccess(false), 2000);
    });
  }

  return (
    <div className="max-w-2xl mx-auto px-4 py-8">
      {/* Header */}
      <div className="mb-4">
        <h1 className="text-5xl font-display text-carved">{game.displayName} Lobby</h1>
      </div>
      <button
        onClick={copyLink}
        aria-label="Copy invite link"
        className="group flex items-center gap-2 mb-6"
      >
        <span className={`transition-colors ${copySuccess ? "text-green-700" : "text-gray-500 group-hover:text-gray-200"}`}>
          <FloppyDisk size={42} />
        </span>
        <span className="text-sm font-mono text-carved">
          {lobbyId}
        </span>
      </button>

      {/* Settings banner */}
      {game.SettingsPanel && (
        <div className="mb-6 metal-panel border border-[#585858] px-4 py-3">
          <div className="flex items-center gap-2 mb-2">
            <span className="text-xs font-medium text-gray-500 uppercase tracking-wide">
              Game settings
            </span>
            {!isHost && <span className="text-xs text-gray-600">— host only</span>}
          </div>
          <game.SettingsPanel
            settings={lobbyData.settings}
            isHost={isHost}
            onUpdate={actions.updateSettings}
          />
        </div>
      )}

      {/* Position summary */}
      <div className="mb-4 flex gap-3">
        {Array.from({ length: game.maxPlayers }, (_, index) => {
          const occupant = lobbyData.players.find((p) => p.position === index);
          const isMyPosition = occupant?.player.user_id === currentUserId;
          const canJoin = !occupant && currentUserId !== null && myPosition === null;
          return (
            <div
              key={index}
              className="flex-1 px-3 py-2 text-sm border metal-panel border-[#585858] flex items-center justify-between gap-2"
            >
              <div className="flex items-center gap-2 min-w-0">
                <span className="font-bold shrink-0 text-gray-100">{game.positionLabels[index] ?? index}</span>
                <span className={`truncate ${
                  !occupant ? "text-gray-500" :
                  occupant.player.user_id === currentUserId ? "text-purple-300 font-semibold" :
                  "text-gray-100"
                }`}>
                  {occupant ? resolveDisplayName(occupant.player.user_id) : "Empty"}
                </span>
              </div>
              {isMyPosition && (
                <button
                  onClick={() => actions.leavePosition(index)}
                  className="shrink-0 text-red-500 hover:text-red-300 transition-colors"
                  title="Leave position"
                >
                  <LeaveIcon size={18} />
                </button>
              )}
              {canJoin && (
                <button
                  onClick={() => actions.joinPosition(index)}
                  className="shrink-0 text-green-500 hover:text-green-300 transition-colors"
                  title={`Join as ${game.positionLabels[index] ?? index}`}
                >
                  <JoinIcon size={18} />
                </button>
              )}
            </div>
          );
        })}
      </div>

      {/* Connected players */}
      <div className="mb-6">
        <div className="text-xs font-medium uppercase tracking-wide mb-2 text-carved">
          Players ({lobbyData.connected_users.length} connected)
        </div>
        <div className="flex flex-col gap-1.5">
          {sortedConnectedUsers.length === 0 ? (
            <p className="text-sm py-2 text-center text-carved">No players connected yet</p>
          ) : (
            sortedConnectedUsers.map((user) => {
              const position =
                lobbyData.players.find((p) => p.player.user_id === user.user_id)?.position ?? null;
              return (
                <PlayerRow
                  key={user.user_id}
                  player={{
                    userId: user.user_id,
                    displayName: resolveDisplayName(user.user_id),
                    isCurrentUser: user.user_id === currentUserId,
                    isHost: user.user_id === lobbyData.host_id?.user_id,
                    currentPosition: position,
                  }}
                  game={game}
                />
              );
            })
          )}
        </div>
      </div>

      {wsError && (
        <div className="mb-4 bg-red-900 border border-red-700 px-4 py-3 text-red-200 text-sm">
          {wsError}
        </div>
      )}

      {/* Start button / status */}
      <div className="flex flex-col gap-3">
        {isHost && allPositionsFilled && (
          <button
            onClick={actions.startGame}
            className="w-full bg-green-700 hover:bg-green-600 text-white font-semibold py-3 px-6 transition-colors text-lg"
          >
            Start Game
          </button>
        )}
        {myPosition === null && connected && (
          <p className="text-center text-sm text-carved">
            Click a position above to join the game.
          </p>
        )}
        {isHost && !allPositionsFilled && (
          <p className="text-center text-sm text-carved">
            Waiting for {game.maxPlayers - lobbyData.players.length} more player
            {game.maxPlayers - lobbyData.players.length !== 1 ? "s" : ""}…
          </p>
        )}
      </div>
    </div>
  );
}
