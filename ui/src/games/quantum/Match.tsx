import { useCallback, useEffect, useRef, useState } from "react";
import type { MatchComponentProps } from "../types";
import { getWsUrl } from "../../api/client";

// ── types ──────────────────────────────────────────────────────────────────

type HandState = {
  total_cards: number;
  suits: Record<number, number>;
  does_not_have_suit: number[];
};

type LogEntry = {
  player: number;
  function_call: string;
  parameters: Record<string, unknown>;
  outcome: string;
  move_number: number;
};

type QuantumState = {
  game_log: LogEntry[];
  suit_names: Record<number, string | null>;
  hint_levels: Record<number, number>;
  contradiction_count: Record<number, number>;
  winner: number | null;
  game_state: "target_player" | "response" | "claim_win" | "finished";
  current_player: number;
  move_number: number;
  current_target_player: number | null;
  current_target_suit: number | null;
  current_hands: Record<number, HandState>;
  available_moves: (boolean | number)[];
  players_are_out: number[];
  max_hint_level: number;
};

const UNKNOWN = -1;

// ── helpers ────────────────────────────────────────────────────────────────

function suitLabel(state: QuantumState, suit: number): string {
  return state.suit_names[suit] ?? `Suit ${suit}`;
}

function logText(
  entry: LogEntry,
  positionNames: Record<number, string>,
  suitNames: Record<number, string | null>,
): string {
  const me = positionNames[entry.player] ?? `Player ${entry.player}`;
  const p = entry.parameters;
  switch (entry.function_call) {
    case "set_suit_name":
      return `${me} chose suit "${p.suit_name}"`;
    case "target_player": {
      const target = positionNames[p.targeted_player as number] ?? `Player ${p.targeted_player}`;
      const suit = suitNames[p.suit as number] ?? `Suit ${p.suit}`;
      return `${me} asked ${target} for ${suit}`;
    }
    case "respond_to_target":
      return p.response ? `${me} gave a card` : `${me} said go fish`;
    case "claim_no_win":
      return `${me} did not claim a win`;
    case "claim_own_suit":
      return `${me} claimed all ${suitNames[p.suit as number] ?? `Suit ${p.suit}`}`;
    case "claim_all_suits_determined":
      return `${me} claimed all suits are determined`;
    default:
      return `${me}: ${entry.function_call}`;
  }
}

function logOutcomeColor(outcome: string): string {
  switch (outcome) {
    case "won": return "text-gold-300";
    case "contradiction_reverted":
    case "contradiction_continue": return "text-red-400";
    default: return "text-gray-300";
  }
}

// ── PlayerCard component ───────────────────────────────────────────────────

type PlayerCardProps = {
  playerNumber: number;
  name: string;
  state: QuantumState;
  isCurrentUser: boolean;
  isActive: boolean;
  canBeTargeted: boolean;
  onTarget: () => void;
  hintLevel: number;
};

function PlayerCard({
  playerNumber,
  name,
  state,
  isCurrentUser,
  isActive,
  canBeTargeted,
  onTarget,
  hintLevel,
}: PlayerCardProps) {
  const hand = state.current_hands[playerNumber];
  const isOut = state.players_are_out.includes(playerNumber);
  const contradictions = state.contradiction_count[playerNumber] ?? 0;

  const borderClass = isActive
    ? "border-2 border-purple-600 bg-purple-900"
    : "border-2 border-[#707070]";

  return (
    <button
      className={`metal-panel ${borderClass} p-3 w-full text-left transition-colors ${
        canBeTargeted ? "hover:border-purple-600 cursor-pointer" : "cursor-default"
      } ${isOut ? "opacity-50" : ""}`}
      onClick={canBeTargeted ? onTarget : undefined}
      disabled={!canBeTargeted}
      aria-label={`${name}${canBeTargeted ? " — click to target" : ""}`}
    >
      <div className="flex justify-between items-start mb-1">
        <span className={`text-sm font-bold ${isCurrentUser ? "text-purple-200" : "text-white"} truncate`}>
          {name}
        </span>
        {isOut && <span className="text-xs text-gray-400 ml-1">out</span>}
      </div>
      <div className="text-xs text-gray-400 mb-1">
        {state.suit_names[playerNumber] ?? "(no suit)"}
        {contradictions > 0 && (
          <span className="ml-2 text-red-400">{contradictions} err</span>
        )}
      </div>
      {hand && (
        <div className="text-xs space-y-0.5">
          <div className="text-gray-300">{hand.total_cards} cards</div>
          {hintLevel > 0 &&
            Object.entries(hand.suits)
              .filter(([k]) => k !== String(UNKNOWN))
              .map(([suit, count]) =>
                count > 0 ? (
                  <div key={suit} className="text-purple-300">
                    {suitLabel(state, Number(suit))}: {count}
                  </div>
                ) : null,
              )}
          {hand.does_not_have_suit.map((s) => (
            <div key={s} className="text-red-400 line-through">
              {suitLabel(state, s)}
            </div>
          ))}
        </div>
      )}
      {canBeTargeted && (
        <div className="text-xs text-purple-300 mt-1">click to target</div>
      )}
    </button>
  );
}

// ── Board layout ───────────────────────────────────────────────────────────

// Index 0 = you (slot 10, bottom-center), rest clockwise.
// Slots: 0-2=top row, 3=mid-left, 5=mid-right, 6=lower-left, 8=lower-right, 10=bottom-center.
const POSITION_MAP: Record<number, number[]> = {
  3: [10, 3, 5],
  4: [10, 3, 1, 5],
  5: [10, 6, 3, 5, 8],
  6: [10, 6, 3, 1, 5, 8],
};

function slotToPlayer(
  slot: number,
  numPlayers: number,
  viewingPlayer: number,
): number | null {
  const positions = POSITION_MAP[numPlayers];
  if (!positions) return null;
  const idx = positions.indexOf(slot);
  if (idx === -1) return null;
  return (viewingPlayer + idx) % numPlayers;
}

type BoardProps = {
  numPlayers: number;
  viewingPlayer: number;
  state: QuantumState;
  positionNames: Record<number, string>;
  currentUserPos: number | null;
  isMyTurn: boolean;
  onTargetPlayer: (p: number) => void;
  gameLog: LogEntry[];
};

function Board({
  numPlayers,
  viewingPlayer,
  state,
  positionNames,
  currentUserPos,
  isMyTurn,
  onTargetPlayer,
  gameLog,
}: BoardProps) {
  const hasTopRow = [4, 5, 6].includes(numPlayers);

  function renderSlot(slot: number) {
    const player = slotToPlayer(slot, numPlayers, viewingPlayer);
    if (player === null) return <div key={slot} />;

    const isCurrentUser = player === currentUserPos;
    const isActive = state.current_player === player;
    const canBeTargeted =
      isMyTurn &&
      state.game_state === "target_player" &&
      player !== viewingPlayer &&
      !state.players_are_out.includes(player);

    return (
      <div key={slot}>
        <PlayerCard
          playerNumber={player}
          name={positionNames[player] ?? `Player ${player}`}
          state={state}
          isCurrentUser={isCurrentUser}
          isActive={isActive}
          canBeTargeted={canBeTargeted}
          onTarget={() => onTargetPlayer(player)}
          hintLevel={currentUserPos !== null ? (state.hint_levels[currentUserPos] ?? 0) : 0}
        />
      </div>
    );
  }

  const rowStart = hasTopRow ? "row-start-2" : "row-start-1";
  const thirdRow = hasTopRow ? "row-start-3" : "row-start-2";
  const bottomRow = hasTopRow ? "row-start-4" : "row-start-3";
  const rows = hasTopRow ? "grid-rows-4" : "grid-rows-3";

  return (
    <div className={`grid grid-cols-3 ${rows} gap-2 w-full`}>
      {hasTopRow && (
        <>
          <div className="col-start-1 row-start-1">{renderSlot(0)}</div>
          <div className="col-start-2 row-start-1">{renderSlot(1)}</div>
          <div className="col-start-3 row-start-1">{renderSlot(2)}</div>
        </>
      )}
      <div className={`col-start-1 ${rowStart}`}>{renderSlot(3)}</div>
      <div className={`col-start-2 ${rowStart} row-span-2`}>
        <GameLog entries={gameLog} state={state} positionNames={positionNames} />
      </div>
      <div className={`col-start-3 ${rowStart}`}>{renderSlot(5)}</div>
      <div className={`col-start-1 ${thirdRow}`}>{renderSlot(6)}</div>
      <div className={`col-start-3 ${thirdRow}`}>{renderSlot(8)}</div>
      <div className={`col-start-2 ${bottomRow}`}>{renderSlot(10)}</div>
    </div>
  );
}

// ── GameLog ────────────────────────────────────────────────────────────────

function GameLog({
  entries,
  state,
  positionNames,
}: {
  entries: LogEntry[];
  state: QuantumState;
  positionNames: Record<number, string>;
}) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (ref.current) ref.current.scrollTop = ref.current.scrollHeight;
  }, [entries.length]);

  return (
    <div className="metal-panel border border-[#585858] p-2 h-full flex flex-col">
      <div className="text-gray-300 text-xs uppercase tracking-widest mb-1 text-center">Log</div>
      <div ref={ref} className="overflow-y-auto flex-1 space-y-0.5 text-xs">
        {entries.length === 0 ? (
          <div className="text-gray-400 text-center">No moves yet</div>
        ) : (
          entries.map((e) => (
            <div key={e.move_number} className={`${logOutcomeColor(e.outcome)} leading-tight`}>
              {logText(e, positionNames, state.suit_names)}
            </div>
          ))
        )}
      </div>
    </div>
  );
}

// ── ActionPanel ────────────────────────────────────────────────────────────

type ActionPanelProps = {
  state: QuantumState;
  currentUserPos: number;
  positionNames: Record<number, string>;
  targetedPlayer: number | null;
  setTargetedPlayer: (p: number | null) => void;
  onSetSuitName: (name: string) => void;
  onSetHintLevel: (level: number) => void;
  onConfirmTarget: (player: number, suit: number) => void;
  onRespond: (response: boolean) => void;
  onClaimNoWin: () => void;
  onClaimSuit: (suit: number) => void;
  maxHintLevel: number;
  wsError: string | null;
};

function ActionPanel({
  state,
  currentUserPos,
  positionNames,
  targetedPlayer,
  setTargetedPlayer,
  onSetSuitName,
  onSetHintLevel,
  onConfirmTarget,
  onRespond,
  onClaimNoWin,
  onClaimSuit,
  maxHintLevel,
  wsError,
}: ActionPanelProps) {
  const [suitInput, setSuitInput] = useState("");
  const [selectedSuit, setSelectedSuit] = useState<number | null>(null);
  const mySuitName = state.suit_names[currentUserPos];
  const myHintLevel = state.hint_levels[currentUserPos] ?? 0;

  const isMyTurn =
    state.game_state === "response"
      ? state.current_target_player === currentUserPos
      : state.current_player === currentUserPos;

  if (wsError) {
    return (
      <div className="metal-panel border-2 border-red-600 p-3 text-red-400 text-sm text-center">
        {wsError}
      </div>
    );
  }

  if (!mySuitName) {
    return (
      <div className="metal-panel border-2 border-[#707070] p-4 space-y-3">
        <div className="text-gray-300 text-xs uppercase tracking-widest text-center">
          Choose Your Suit Name
        </div>
        <div className="flex gap-2">
          <input
            type="text"
            value={suitInput}
            onChange={(e) => setSuitInput(e.target.value)}
            placeholder="e.g. Dragons, Unicorns"
            maxLength={20}
            className="flex-1 metal-panel border border-[#585858] px-3 py-2 text-white text-sm bg-transparent"
          />
          <button
            onClick={() => { onSetSuitName(suitInput); setSuitInput(""); }}
            disabled={!suitInput.trim()}
            className="metal-panel border-2 border-purple-600 px-4 py-2 text-purple-200 text-sm disabled:opacity-50"
          >
            Set
          </button>
        </div>
      </div>
    );
  }

  if (state.game_state === "finished") {
    const winnerName =
      state.winner !== null
        ? (positionNames[state.winner] ?? `Player ${state.winner}`)
        : null;
    return (
      <div className="metal-panel border-2 border-gold-300 p-4 text-center">
        <div className="text-gold-300 text-lg">Game Over</div>
        {winnerName && (
          <div className="text-white mt-1">{winnerName} wins!</div>
        )}
      </div>
    );
  }

  if (!isMyTurn) {
    const phase = state.game_state;
    const waitingFor =
      phase === "response" && state.current_target_player !== null
        ? (positionNames[state.current_target_player] ?? `Player ${state.current_target_player}`)
        : (positionNames[state.current_player] ?? `Player ${state.current_player}`);
    return (
      <div className="metal-panel border border-[#585858] p-4 text-center space-y-2">
        <div className="text-gray-400 text-sm">Waiting for {waitingFor}…</div>
        {maxHintLevel > 0 && (
          <HintControls
            myHintLevel={myHintLevel}
            maxHintLevel={maxHintLevel}
            onSetHintLevel={onSetHintLevel}
          />
        )}
      </div>
    );
  }

  if (state.game_state === "target_player") {
    const availableSuits = state.available_moves.filter((m): m is number => typeof m === "number");
    return (
      <div className="metal-panel border-2 border-[#707070] p-4 space-y-3">
        <div className="text-gray-300 text-xs uppercase tracking-widest text-center">Target a Player</div>
        {targetedPlayer === null ? (
          <div className="text-gray-400 text-sm text-center">Click a player card to target them</div>
        ) : (
          <>
            <div className="text-white text-sm text-center">
              Targeting: <span className="text-purple-200">{positionNames[targetedPlayer] ?? `Player ${targetedPlayer}`}</span>
            </div>
            <div className="text-gray-300 text-xs mb-1">Select Suit:</div>
            <div className="grid grid-cols-2 gap-2">
              {availableSuits.map((s) => (
                <button
                  key={s}
                  onClick={() => setSelectedSuit(s)}
                  className={`metal-panel border-2 px-3 py-2 text-sm ${
                    selectedSuit === s
                      ? "border-purple-600 bg-purple-900 text-purple-200"
                      : "border-[#707070] text-white hover:border-purple-600"
                  }`}
                >
                  {suitLabel(state, s)}
                </button>
              ))}
            </div>
            <div className="flex gap-2">
              <button
                onClick={() => setTargetedPlayer(null)}
                className="metal-panel border border-[#585858] px-3 py-2 text-gray-400 text-sm flex-1"
              >
                Cancel
              </button>
              <button
                onClick={() => {
                  if (selectedSuit !== null) {
                    onConfirmTarget(targetedPlayer, selectedSuit);
                    setTargetedPlayer(null);
                    setSelectedSuit(null);
                  }
                }}
                disabled={selectedSuit === null}
                className="metal-panel border-2 border-purple-600 px-3 py-2 text-purple-200 text-sm flex-1 disabled:opacity-50"
              >
                Ask
              </button>
            </div>
          </>
        )}
        {maxHintLevel > 0 && (
          <HintControls
            myHintLevel={myHintLevel}
            maxHintLevel={maxHintLevel}
            onSetHintLevel={onSetHintLevel}
          />
        )}
      </div>
    );
  }

  if (state.game_state === "response") {
    if (state.current_target_suit === null) return null;
    const askingPlayer = state.current_player;
    const suit = state.current_target_suit;
    const moves = state.available_moves as boolean[];
    const canYes = moves.includes(true);
    const canNo = moves.includes(false);
    return (
      <div className="metal-panel border-2 border-[#707070] p-4 space-y-3">
        <div className="text-gray-300 text-xs uppercase tracking-widest text-center">Respond</div>
        <div className="text-white text-sm text-center">
          <span className="text-purple-200">{positionNames[askingPlayer] ?? `Player ${askingPlayer}`}</span>
          {" asked you for "}
          <span className="text-gold-300">{suitLabel(state, suit)}</span>
        </div>
        <div className="grid grid-cols-2 gap-3">
          <button
            onClick={() => onRespond(true)}
            disabled={!canYes}
            className="metal-panel border-2 border-green-600 px-4 py-3 text-green-300 font-bold disabled:opacity-50"
          >
            Yes
          </button>
          <button
            onClick={() => onRespond(false)}
            disabled={!canNo}
            className="metal-panel border-2 border-red-600 px-4 py-3 text-red-400 font-bold disabled:opacity-50"
          >
            No
          </button>
        </div>
      </div>
    );
  }

  if (state.game_state === "claim_win") {
    const availableSuits = state.available_moves.filter((m): m is number => typeof m === "number");
    return (
      <div className="metal-panel border-2 border-[#707070] p-4 space-y-3">
        <div className="text-gray-300 text-xs uppercase tracking-widest text-center">Claim Victory?</div>
        <button
          onClick={onClaimNoWin}
          className="metal-panel border border-[#585858] w-full px-4 py-2 text-gray-300 text-sm"
        >
          I cannot win
        </button>
        <div className="text-gray-300 text-xs">Claim you own all cards of a suit:</div>
        <div className="grid grid-cols-2 gap-2">
          {availableSuits.map((s) => (
            <button
              key={s}
              onClick={() => onClaimSuit(s)}
              className="metal-panel border-2 border-gold-300 px-3 py-2 text-gold-300 text-sm hover:border-purple-600"
            >
              All {suitLabel(state, s)}
            </button>
          ))}
        </div>
        {maxHintLevel > 0 && (
          <HintControls
            myHintLevel={myHintLevel}
            maxHintLevel={maxHintLevel}
            onSetHintLevel={onSetHintLevel}
          />
        )}
      </div>
    );
  }

  return null;
}

function HintControls({
  myHintLevel,
  maxHintLevel,
  onSetHintLevel,
}: {
  myHintLevel: number;
  maxHintLevel: number;
  onSetHintLevel: (l: number) => void;
}) {
  const labels = ["No hints", "Track cards", "Full deduction"];
  return (
    <div className="border-t border-[#585858] pt-2">
      <div className="text-gray-300 text-xs mb-1">Hints (permanent once raised):</div>
      <div className="flex gap-1">
        {labels.slice(0, maxHintLevel + 1).map((label, i) => (
          <button
            key={i}
            onClick={() => onSetHintLevel(i)}
            disabled={i < myHintLevel}
            className={`metal-panel border px-2 py-1 text-xs flex-1 ${
              i === myHintLevel
                ? "border-purple-600 text-purple-200"
                : i < myHintLevel
                ? "border-[#404040] text-gray-600 cursor-not-allowed"
                : "border-[#585858] text-gray-300 hover:border-purple-600"
            }`}
          >
            {label}
          </button>
        ))}
      </div>
    </div>
  );
}

// ── WebSocket hook ─────────────────────────────────────────────────────────

function useQuantumWebSocket(matchId: string) {
  const [state, setState] = useState<QuantumState | null>(null);
  const [wsError, setWsError] = useState<string | null>(null);
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    let cancelled = false;
    let reconnectTimer: ReturnType<typeof setTimeout>;

    function connect() {
      const ws = new WebSocket(getWsUrl(`/api/match/${matchId}/ws`));
      wsRef.current = ws;

      ws.onopen = () => { if (!cancelled) setWsError(null); };
      ws.onclose = () => {
        if (!cancelled) {
          setWsError("Connection lost — reconnecting…");
          reconnectTimer = setTimeout(connect, 2000);
        }
      };
      ws.onerror = () => { if (!cancelled) setWsError("Connection error"); };
      ws.onmessage = (event: MessageEvent<string>) => {
        if (cancelled) return;
        try {
          const msg = JSON.parse(event.data) as { message_type: string; parameters: unknown };
          if (msg.message_type === "game_state") {
            setState(msg.parameters as QuantumState);
            setWsError(null);
          } else if (msg.message_type === "error") {
            const payload = msg.parameters as { message: string };
            setWsError(payload.message);
          }
        } catch {
          // ignore parse errors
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

  const sendMove = useCallback(
    (action: string, params: Record<string, unknown>) => {
      if (wsRef.current?.readyState === WebSocket.OPEN) {
        wsRef.current.send(JSON.stringify({ action, ...params }));
      } else {
        setWsError("Not connected — please wait and try again");
      }
    },
    [],
  );

  return { state, wsError, sendMove };
}

// ── Main Match component ───────────────────────────────────────────────────

export function QuantumMatch({ matchId, myPosition, positionNames, settings }: MatchComponentProps) {
  const { state, wsError, sendMove } = useQuantumWebSocket(matchId);
  const [targetedPlayer, setTargetedPlayer] = useState<number | null>(null);

  const maxHintLevel = state?.max_hint_level
    ?? (typeof settings.max_hint_level === "number" ? settings.max_hint_level : 2);

  const numPlayers = Object.keys(positionNames).length || 4;
  const viewingPlayer = myPosition ?? 0;

  function onSetSuitName(name: string) {
    sendMove("set_suit_name", { suit_name: name });
  }

  function onSetHintLevel(level: number) {
    sendMove("set_hint_level", { hint_level: level });
  }

  function onConfirmTarget(targeted: number, suit: number) {
    sendMove("target_player", { targeted_player: targeted, suit });
  }

  function onRespond(response: boolean) {
    sendMove("respond_to_target", { response });
  }

  function onClaimNoWin() {
    sendMove("claim_no_win", {});
  }

  function onClaimSuit(suit: number) {
    sendMove("claim_own_suit", { suit });
  }

  if (!state) {
    return (
      <div className="flex items-center justify-center h-32">
        <span className="text-carved">{wsError ?? "Loading…"}</span>
      </div>
    );
  }

  const statusText = () => {
    if (state.game_state === "finished") {
      return state.winner !== null
        ? `${positionNames[state.winner] ?? `Player ${state.winner}`} wins!`
        : "Game over";
    }
    const current = positionNames[state.current_player] ?? `Player ${state.current_player}`;
    if (state.game_state === "target_player") return `${current}'s turn`;
    if (state.game_state === "response") {
      const target =
        state.current_target_player !== null
          ? (positionNames[state.current_target_player] ?? `Player ${state.current_target_player}`)
          : "?";
      return `${target} responds`;
    }
    if (state.game_state === "claim_win") return `${current} may claim victory`;
    return "In progress";
  };

  const isMyTurn =
    myPosition !== null &&
    (state.game_state === "response"
      ? state.current_target_player === myPosition
      : state.current_player === myPosition);

  return (
    <div className="flex flex-col gap-4 p-2">
      <div className="text-carved text-center text-lg">{statusText()}</div>

      <Board
        numPlayers={numPlayers}
        viewingPlayer={viewingPlayer}
        state={state}
        positionNames={positionNames}
        currentUserPos={myPosition}
        isMyTurn={isMyTurn}
        onTargetPlayer={setTargetedPlayer}
        gameLog={state.game_log}
      />

      {myPosition !== null && (
        <ActionPanel
          state={state}
          currentUserPos={myPosition}
          positionNames={positionNames}
          targetedPlayer={targetedPlayer}
          setTargetedPlayer={setTargetedPlayer}
          onSetSuitName={onSetSuitName}
          onSetHintLevel={onSetHintLevel}
          onConfirmTarget={onConfirmTarget}
          onRespond={onRespond}
          onClaimNoWin={onClaimNoWin}
          onClaimSuit={onClaimSuit}
          maxHintLevel={maxHintLevel}
          wsError={wsError}
        />
      )}
    </div>
  );
}
