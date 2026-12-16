import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useAuth } from "../context/AuthContext";
import { apiFetch } from "../api/client";
import type { GameConfig } from "../games";
import { FloppyDisk, JoinIcon, LeaveIcon } from "./icons";
import { FullPageMessage } from "./FullPageMessage";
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

export type MatchStartState = {
  myPosition: number | null;
  positionNames: Record<number, string>;
  settings: Record<string, unknown>;
};

function useLobbyWebSocket(
  lobbyId: string,
  onMatchStart: (state: MatchStartState) => void,
  resolveDisplayName: (userId: string) => string,
): { lobbyData: LobbyData; wsError: string | null; connected: boolean; hasConnected: boolean; connectionFailed: boolean; actions: LobbyActions } {
  const [lobbyData, setLobbyData] = useState<LobbyData>(emptyLobby);
  const [connected, setConnected] = useState(false);
  const [hasConnected, setHasConnected] = useState(false);
  const [connectionFailed, setConnectionFailed] = useState(false);
  const [wsError, setWsError] = useState<string | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  const onMatchStartRef = useRef(onMatchStart);
  const resolveDisplayNameRef = useRef(resolveDisplayName);
  useEffect(() => {
    onMatchStartRef.current = onMatchStart;
    resolveDisplayNameRef.current = resolveDisplayName;
  });

  const latestLobbyDataRef = useRef<LobbyData>(emptyLobby);
  // eslint-disable-next-line react/refs -- "latest ref" pattern: written during render so the WS callback always reads fresh state
  latestLobbyDataRef.current = lobbyData;

  const { auth } = useAuth();
  const authRef = useRef(auth);
  useEffect(() => {
    authRef.current = auth;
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
          const data = latestLobbyDataRef.current;
          const currentAuth = authRef.current;
          const userId = currentAuth.status === "authenticated" ? currentAuth.user.user_id : null;
          const positionNames: Record<number, string> = {};
          for (const p of data.players) {
            positionNames[p.position] = resolveDisplayNameRef.current(p.player.user_id);
          }
          const myPosition =
            userId !== null
              ? (data.players.find((p) => p.player.user_id === userId)?.position ?? null)
              : null;
          onMatchStartRef.current({ myPosition, positionNames, settings: data.settings });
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
        <span className="text-xs text-gray-300 font-mono truncate block">{userId}</span>
      </div>
      <span className="text-xs text-gray-300 w-28 text-right shrink-0">
        {currentPosition !== null
          ? `Playing as ${game.positionLabels[currentPosition] ?? currentPosition}`
          : "Spectating"}
      </span>
    </div>
  );
}

// ---------------------------------------------------------------------------
// LobbyView component
// ---------------------------------------------------------------------------

type LobbyViewProps = {
  gameId: string;
  game: GameConfig;
  onGameStarted: (state: MatchStartState) => void;
};

export function LobbyView({ gameId, game, onGameStarted }: LobbyViewProps) {
  const { auth } = useAuth();
  const [copySuccess, setCopySuccess] = useState(false);
  const copyTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);
  useEffect(() => () => { if (copyTimerRef.current) clearTimeout(copyTimerRef.current); }, []);

  const [displayNames, setDisplayNames] = useState<Map<string, string>>(new Map());
  const fetchedIds = useRef<Set<string>>(new Set());

  const currentUserId = auth.status === "authenticated" ? auth.user.user_id : null;

  const resolveDisplayName = useCallback(
    (userId: string): string => {
      if (userId === currentUserId && auth.status === "authenticated") {
        return auth.user.display_name;
      }
      return displayNames.get(userId) ?? userId;
    },
    [currentUserId, auth, displayNames],
  );

  const { lobbyData, wsError, connected, hasConnected, connectionFailed, actions } =
    useLobbyWebSocket(gameId, onGameStarted, resolveDisplayName);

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

  const isHost = lobbyData.host_id?.user_id === currentUserId;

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
  const activePlayerCount = game.getActivePlayerCount?.(lobbyData.settings) ?? game.maxPlayers;
  const allPositionsFilled = lobbyData.players.length === activePlayerCount;

  function copyLink() {
    navigator.clipboard.writeText(window.location.href).then(() => {
      setCopySuccess(true);
      copyTimerRef.current = setTimeout(() => setCopySuccess(false), 2000);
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
          {gameId}
        </span>
      </button>

      {/* Settings banner */}
      {game.SettingsPanel && (
        <div className="mb-6 metal-panel border border-[#585858] px-4 py-3">
          <div className="flex items-center gap-2 mb-2">
            <span className="text-xs font-medium text-gray-300 uppercase tracking-wide">
              Game settings
            </span>
            {!isHost && <span className="text-xs text-gray-300">— host only</span>}
          </div>
          <game.SettingsPanel
            settings={lobbyData.settings}
            isHost={isHost}
            onUpdate={actions.updateSettings}
          />
        </div>
      )}

      {/* Position summary */}
      <div className="mb-4 grid grid-cols-2 gap-3">
        {Array.from({ length: activePlayerCount }, (_, index) => {
          const occupant = lobbyData.players.find((p) => p.position === index);
          const isMyPosition = occupant?.player.user_id === currentUserId;
          const canJoin = !occupant && currentUserId !== null && myPosition === null;
          return (
            <div
              key={index}
              className="px-3 py-2 text-sm border metal-panel border-[#585858] flex items-center justify-between gap-2 min-w-0"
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
                  aria-label="Leave position"
                >
                  <LeaveIcon size={18} />
                </button>
              )}
              {canJoin && (
                <button
                  onClick={() => actions.joinPosition(index)}
                  className="shrink-0 text-green-500 hover:text-green-300 transition-colors"
                  aria-label={`Join as ${game.positionLabels[index] ?? index}`}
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
        <div className="mb-4 metal-panel border border-[#585858] px-4 py-3 text-red-300 text-sm">
          {wsError}
        </div>
      )}

      {/* Start button / status */}
      <div className="flex flex-col gap-3">
        {isHost && allPositionsFilled && (
          <button
            onClick={actions.startGame}
            className="w-full bg-purple-600 hover:bg-purple-500 text-white font-semibold py-3 px-6 transition-colors text-lg"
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
            {(() => {
              const remaining = Math.max(0, activePlayerCount - lobbyData.players.length);
              return `Waiting for ${remaining} more player${remaining !== 1 ? "s" : ""}…`;
            })()}
          </p>
        )}
      </div>
    </div>
  );
}
