import { useState } from "react";
import type { MatchComponentProps } from "../types";
import { Card } from "./components/Card";
import { ScoreTable } from "./components/ScoreTable";
import { PlayerCard } from "../../components/match/PlayerCard";
import { secondsRemaining } from "../../components/match/serverClock";
import { useServerNow } from "../../components/match/useServerNow";
import { TRUMP_SUITS, isCardPlayable, trumpLabel } from "./cards";
import { statusText } from "./status";
import { useWizardWebSocket } from "./useWizardWebSocket";

function SuitSelector({ onSelect }: { onSelect: (suit: number) => void }) {
  return (
    <div className="metal-panel border border-[#585858] p-4">
      <p className="text-gray-300 text-sm mb-3">Choose trump suit:</p>
      <div className="flex flex-wrap gap-2">
        {TRUMP_SUITS.map(({ suit, name, colour }) => (
          <button
            key={suit}
            className={`metal-panel border border-[#585858] min-h-11 min-w-11 px-4 ${colour} hover:border-purple-600 active:border-purple-600`}
            onClick={() => onSelect(suit)}
            type="button"
          >
            {name}
          </button>
        ))}
      </div>
    </div>
  );
}

export function WizardMatch({ matchId, myPosition: propPosition, positionNames }: MatchComponentProps) {
  const { gameState, wsError, connected, connectedPositions, serverPosition, clockOffset, sendMove } = useWizardWebSocket(matchId);
  const myPosition = propPosition ?? serverPosition;
  const [showScores, setShowScores] = useState(false);
  const isGameOver = (gameState?.winners.length ?? 0) > 0;
  const serverNowUnix = useServerNow(clockOffset, !isGameOver);

  if (!gameState) {
    return (
      <div className="max-w-2xl mx-auto px-4 py-8">
        <p className="text-center text-carved">{connected ? "Loading…" : "Connecting…"}</p>
      </div>
    );
  }

  const state = gameState;
  // The server scores every seat, so this is right even when position names are unknown.
  const numPlayers = Object.keys(state.scores).length;
  const players = Array.from({ length: numPlayers }, (_, player) => player);
  const isMyTurn = myPosition !== null && state.current_player === myPosition;
  const isMyBid = isMyTurn && state.round_state === "bidding";
  const myHand = myPosition !== null ? (state.visible_cards[myPosition] ?? []) : [];

  return (
    <div className="max-w-2xl mx-auto px-4 py-8 space-y-4">
      <div>
        <h1 className="text-5xl font-display text-carved">Wizard</h1>
        <p className="text-carved text-sm mt-1">Round {state.round_number} of {state.max_round_number}</p>
      </div>

      <div className="flex flex-wrap gap-2">
        {players.map((player) => (
          <PlayerCard
            key={player}
            label={`P${player + 1}`}
            name={positionNames[player] ?? `Player ${player + 1}`}
            isActive={!isGameOver && state.current_player === player}
            isCurrentUser={myPosition === player}
            connected={connectedPositions.includes(player)}
            secondsLeft={state.current_player === player ? secondsRemaining(state.turn_deadline_unix, serverNowUnix) : 0}
            maxSeconds={state.time_per_move}
          />
        ))}
      </div>

      <div className="metal-panel border border-[#585858] px-4 py-3 flex flex-wrap items-center justify-between gap-2">
        <span className="text-white font-semibold min-w-0 break-words">{statusText(state, positionNames)}</span>
        <span className="text-gray-300 text-sm shrink-0">{trumpLabel(state.trump_suit, state.trump_to_be_set)}</span>
      </div>

      {wsError && (
        <div className="metal-panel border border-red-500 px-4 py-2 text-red-400 text-sm">{wsError}</div>
      )}

      {state.trump_card >= 0 && (
        <div className="flex items-center gap-3">
          <span className="text-carved text-xs uppercase tracking-wider">Trump card:</span>
          <Card card={state.trump_card} trumpSuit={state.trump_suit} isPlayable={false} />
        </div>
      )}

      <div>
        <p className="text-carved text-xs uppercase tracking-wider mb-2">Current trick</p>
        <div className="flex gap-2 flex-wrap">
          {players.map((player) => (
            <div key={player} className="flex flex-col items-center gap-1">
              <span className="text-xs text-carved max-w-14 truncate">{positionNames[player] ?? `P${player + 1}`}</span>
              <Card
                card={state.current_trick[player] ?? -1}
                trumpSuit={state.trump_suit}
                isPlayable={false}
                isLeader={state.current_leading_player === player}
              />
              {state.round_bids[player] !== undefined && (
                <span className="text-xs text-carved">
                  {state.round_bids[player]}/{state.trick_count[player] ?? 0}
                </span>
              )}
            </div>
          ))}
        </div>
      </div>

      {isMyBid && state.trump_to_be_set && (
        <SuitSelector onSelect={(suit) => sendMove({ action: "set_trump", set_suit: suit })} />
      )}

      {isMyBid && !state.trump_to_be_set && (
        <div className="metal-panel border border-[#585858] p-4">
          <p className="text-gray-300 text-sm mb-3">Your bid:</p>
          <div className="flex gap-2 flex-wrap">
            {state.valid_bids.map((bid) => (
              <button
                key={bid}
                className="metal-panel border border-[#585858] min-h-11 min-w-11 px-4 text-white hover:border-purple-600 active:border-purple-600"
                onClick={() => sendMove({ action: "bid", bid })}
                type="button"
              >
                {bid}
              </button>
            ))}
          </div>
        </div>
      )}

      {myHand.length > 0 && (
        <div>
          <p className="text-carved text-xs uppercase tracking-wider mb-2">Your hand</p>
          <div className="flex gap-2 flex-wrap">
            {myHand.map((card) => {
              const isPlayable = isCardPlayable(card, state, isMyTurn);
              return (
                <Card
                  key={card}
                  card={card}
                  trumpSuit={state.trump_suit}
                  isPlayable={isPlayable}
                  onClick={isPlayable ? () => sendMove({ action: "play_card", card }) : undefined}
                />
              );
            })}
          </div>
        </div>
      )}

      <button
        className="metal-panel border border-[#585858] min-h-11 px-4 text-gray-300 text-sm hover:text-white active:text-white w-full"
        onClick={() => setShowScores((shown) => !shown)}
        type="button"
      >
        {showScores ? "Hide scores" : "Show scores"}
      </button>

      {showScores && (
        <ScoreTable
          scoreSheet={state.score_sheet}
          numPlayers={numPlayers}
          roundCount={state.round_number}
          positionNames={positionNames}
          scores={state.scores}
        />
      )}
    </div>
  );
}
