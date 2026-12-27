import { useEffect, useRef, useState } from "react";
import { getWsUrl } from "../../api/client";
import { serverClockOffset } from "../../components/match/serverClock";
import type { WizardState } from "./types";

/** A move a player can send in a Wizard match. */
export type WizardMove =
  | { action: "set_trump"; set_suit: number }
  | { action: "bid"; bid: number }
  | { action: "play_card"; card: number };

type ServerMessage = {
  type: string;
  sequence_number: number;
  payload: unknown;
  connected_positions?: number[];
  player_position?: number | null;
};

/** Connects to a Wizard match, keeping its latest state and reconnecting when the connection drops. */
export function useWizardWebSocket(matchId: string) {
  const [gameState, setGameState] = useState<WizardState | null>(null);
  const [wsError, setWsError] = useState<string | null>(null);
  const [connected, setConnected] = useState(false);
  const [connectedPositions, setConnectedPositions] = useState<number[]>([]);
  const [serverPosition, setServerPosition] = useState<number | null>(null);
  const [clockOffset, setClockOffset] = useState(0);
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    let cancelled = false;
    let reconnectTimer: ReturnType<typeof setTimeout>;

    function connect() {
      const ws = new WebSocket(getWsUrl(`/api/match/${matchId}/ws`));
      wsRef.current = ws;
      ws.onopen = () => { if (!cancelled) { setConnected(true); setWsError(null); } };
      ws.onclose = () => {
        if (!cancelled) {
          setConnected(false);
          reconnectTimer = setTimeout(connect, 2000);
        }
      };
      ws.onerror = () => { if (!cancelled) setWsError("Connection lost — reconnecting…"); };
      ws.onmessage = (event: MessageEvent<string>) => {
        if (cancelled) return;
        let message: ServerMessage;
        try { message = JSON.parse(event.data) as ServerMessage; } catch { return; }
        if (message.connected_positions !== undefined) setConnectedPositions(message.connected_positions);
        if (message.type === "state") {
          const payload = message.payload as WizardState;
          setGameState(payload);
          setClockOffset(serverClockOffset(payload.server_now_unix, Math.floor(Date.now() / 1000)));
          setWsError(null);
          if (message.player_position != null) setServerPosition(message.player_position);
        } else if (message.type === "error") {
          const payload = message.payload as { message: string };
          setWsError(payload.message);
        }
      };
    }

    connect();
    return () => {
      cancelled = true;
      clearTimeout(reconnectTimer);
      wsRef.current?.close();
    };
  }, [matchId]);

  function sendMove(data: WizardMove) {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify(data));
    }
  }

  return { gameState, wsError, connected, connectedPositions, serverPosition, clockOffset, sendMove };
}
