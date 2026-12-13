import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { useNavigate, useParams } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { apiFetch } from "../api/client";
import { getGame } from "../games";
import type { GameConfig } from "../games";

function getWsUrl(path: string): string {
  return window.location.origin.replace(/^http/, "ws") + path;
}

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
): { lobbyData: LobbyData; wsError: string | null; connected: boolean; actions: LobbyActions } {
  const [lobbyData, setLobbyData] = useState<LobbyData>(emptyLobby);
  const [connected, setConnected] = useState(false);
  const [wsError, setWsError] = useState<string | null>(null);
  const wsRef = useRef<WebSocket | null>(null);
  // Ref so the WS effect does not need to reconnect when the callback changes.
  const onMatchStartRef = useRef(onMatchStart);
  useEffect(() => {
    onMatchStartRef.current = onMatchStart;
  });

  useEffect(() => {
    const ws = new WebSocket(getWsUrl(`/api/lobby/${lobbyId}/ws`));
    wsRef.current = ws;

    ws.onopen = () => {
      setConnected(true);
      setWsError(null);
    };
    ws.onclose = () => setConnected(false);
    ws.onerror = () => setWsError("Connection failed — check the lobby ID and try again.");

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

    return () => ws.close();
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

  return { lobbyData, wsError, connected, actions };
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

type PlayerActions = {
  onJoin: (position: number) => void;
  onLeave: (position: number) => void;
};

type PlayerRowProps = {
  player: PlayerDetails;
  game: GameConfig;
  actions: PlayerActions;
};

function PlayerRow({ player, game, actions }: PlayerRowProps) {
  const { userId, displayName, isCurrentUser, isHost, currentPosition } = player;
  const { onJoin, onLeave } = actions;
  return (
    <div className="flex items-center gap-3 py-2.5 px-4 rounded-lg bg-gray-800 border border-gray-700">
      <div className="flex-1 min-w-0">
        <div className="flex items-center gap-1.5">
          <span className="text-sm font-semibold text-gray-100 truncate">{displayName}</span>
          {isHost && <span className="text-orange-400 text-xs">👑</span>}
        </div>
        <span className="text-xs text-gray-500 font-mono truncate block">{userId}</span>
      </div>
      <span className="text-xs text-gray-500 w-28 text-right shrink-0">
        {currentPosition !== null
          ? `Playing as ${game.positionLabels[currentPosition] ?? currentPosition}`
          : "Spectating"}
      </span>
      {isCurrentUser && (
        <div className="flex gap-2 shrink-0">
          {currentPosition !== null ? (
            <button
              onClick={() => onLeave(currentPosition)}
              className="text-xs bg-gray-600 hover:bg-gray-500 text-gray-200 px-2 py-1 rounded transition-colors"
            >
              Leave
            </button>
          ) : (
            game.positionLabels.map((label, index) => (
              <button
                key={index}
                onClick={() => onJoin(index)}
                className="text-xs bg-orange-700 hover:bg-orange-600 text-white px-2 py-1 rounded transition-colors"
              >
                Join as {label}
              </button>
            ))
          )}
        </div>
      )}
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
      navigate(`/match/${gameType ?? ""}/${matchId}`, {
        state: { myPosition, positionNames, settings: data.settings },
      });
    },
    [navigate, gameType, auth],
  );

  const { lobbyData, wsError, connected, actions } = useLobbyWebSocket(lobbyId ?? "", onMatchStart);

  // Keep refs in sync so onMatchStart always sees the latest values.
  latestLobbyDataRef.current = lobbyData;

  // Fetch display names for connected users. The ref prevents duplicate requests;
  // the effect re-runs whenever the connected list changes (join/leave/connect/disconnect).
  const [displayNames, setDisplayNames] = useState<Map<string, string>>(new Map());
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
    return (
      <div className="max-w-2xl mx-auto px-4 py-8">
        <p className="text-red-400">Unknown game type: {gameType}</p>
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
      <div className="flex items-center justify-between mb-1">
        <h1 className="text-3xl font-bold text-orange-200">{game.displayName} Lobby</h1>
        <span
          className={`text-xs px-2 py-1 rounded-full font-medium ${
            connected ? "bg-green-900 text-green-300" : "bg-gray-700 text-gray-400"
          }`}
        >
          {connected ? "Connected" : "Connecting…"}
        </span>
      </div>
      <div className="flex items-center gap-3 mb-6">
        <span className="text-gray-500 text-sm font-mono">{lobbyId}</span>
        <button
          onClick={copyLink}
          className="text-xs text-orange-400 hover:text-orange-300 transition-colors"
        >
          {copySuccess ? "Copied!" : "Copy invite link"}
        </button>
      </div>

      {/* Settings banner */}
      {game.SettingsPanel && (
        <div className="mb-6 bg-gray-800 border border-gray-700 rounded-lg px-4 py-3">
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
          return (
            <div
              key={index}
              className={`flex-1 rounded-md px-3 py-2 text-sm border ${
                occupant
                  ? "bg-orange-900/30 border-orange-700 text-orange-200"
                  : "bg-gray-800 border-gray-700 text-gray-500"
              }`}
            >
              <span className="font-bold mr-2">{game.positionLabels[index] ?? index}</span>
              <span className="truncate">
                {occupant ? resolveDisplayName(occupant.player.user_id) : "Empty"}
              </span>
            </div>
          );
        })}
      </div>

      {/* Connected players */}
      <div className="mb-6">
        <div className="text-xs font-medium text-gray-500 uppercase tracking-wide mb-2">
          Players ({lobbyData.connected_users.length} connected)
        </div>
        <div className="flex flex-col gap-1.5">
          {sortedConnectedUsers.length === 0 ? (
            <p className="text-gray-600 text-sm py-2 text-center">No players connected yet</p>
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
                  actions={{ onJoin: actions.joinPosition, onLeave: actions.leavePosition }}
                />
              );
            })
          )}
        </div>
      </div>

      {wsError && (
        <div className="mb-4 bg-red-900/40 border border-red-700 rounded-md px-4 py-3 text-red-300 text-sm">
          {wsError}
        </div>
      )}

      {/* Start button / status */}
      <div className="flex flex-col gap-3">
        {isHost && allPositionsFilled && (
          <button
            onClick={actions.startGame}
            className="w-full bg-green-700 hover:bg-green-600 text-white font-semibold py-3 px-6 rounded-lg transition-colors text-lg"
          >
            Start Game
          </button>
        )}
        {myPosition === null && connected && (
          <p className="text-center text-gray-400 text-sm">
            Click <strong>Join as X/O</strong> next to your name to take a position.
          </p>
        )}
        {isHost && !allPositionsFilled && (
          <p className="text-center text-gray-500 text-sm">
            Waiting for {game.maxPlayers - lobbyData.players.length} more player
            {game.maxPlayers - lobbyData.players.length !== 1 ? "s" : ""}…
          </p>
        )}
      </div>
    </div>
  );
}
