import type { HistoryComponentProps } from "../types";

type LogEntry = {
  player: number;
  function_call: string;
  parameters: Record<string, unknown>;
  outcome: string;
  move_number: number;
};

type QuantumFinalState = {
  game_log: LogEntry[];
  suit_names: Record<number, string | null>;
  winner: number | null;
  game_state: string;
};

function outcomeLabel(outcome: string): string {
  switch (outcome) {
    case "won": return "Won";
    case "contradiction_reverted": return "Error (reverted)";
    case "contradiction_continue": return "Error (continued)";
    default: return "OK";
  }
}

function outcomeColor(outcome: string): string {
  switch (outcome) {
    case "won": return "text-gold-300";
    case "contradiction_reverted":
    case "contradiction_continue": return "text-red-400";
    default: return "text-gray-300";
  }
}

export function QuantumHistory({ events, players }: HistoryComponentProps) {
  if (events.length === 0) {
    return <div className="text-carved text-center">No game data.</div>;
  }

  const finalState = events[events.length - 1].new_state as QuantumFinalState;
  const log: LogEntry[] = finalState?.game_log ?? [];
  const suitNames = finalState?.suit_names ?? {};

  function displayName(position: number): string {
    return players[String(position)]?.display_name ?? `Player ${position}`;
  }

  const winnerName =
    finalState?.winner !== null && finalState?.winner !== undefined
      ? displayName(finalState.winner)
      : null;

  return (
    <div className="space-y-4">
      {winnerName && (
        <div className="text-center">
          <span className="text-carved text-xs uppercase tracking-widest">Winner</span>
          <div className="text-gold-300 text-xl mt-1">{winnerName}</div>
        </div>
      )}

      <div className="metal-panel border border-[#585858] p-3">
        <div className="text-gray-300 text-xs uppercase tracking-widest mb-2 text-center">
          Game Log
        </div>
        <div className="space-y-1 max-h-96 overflow-y-auto">
          {log.map((entry) => {
            const pName = displayName(entry.player);
            const params = entry.parameters ?? {};
            let description = entry.function_call;
            if (entry.function_call === "set_suit_name") {
              description = `${pName} chose "${params.suit_name}"`;
            } else if (entry.function_call === "target_player") {
              const target = displayName(params.targeted_player as number);
              const suit = suitNames[params.suit as number] ?? `Suit ${params.suit}`;
              description = `${pName} asked ${target} for ${suit}`;
            } else if (entry.function_call === "respond_to_target") {
              description = params.response ? `${pName} gave a card` : `${pName} said go fish`;
            } else if (entry.function_call === "claim_no_win") {
              description = `${pName} did not claim win`;
            } else if (entry.function_call === "claim_own_suit") {
              const suit = suitNames[params.suit as number] ?? `Suit ${params.suit}`;
              description = `${pName} claimed all ${suit}`;
            } else if (entry.function_call === "claim_all_suits_determined") {
              description = `${pName} claimed all suits determined`;
            }
            return (
              <div key={entry.move_number} className="flex justify-between text-xs gap-2">
                <span className={outcomeColor(entry.outcome)}>{description}</span>
                <span className="text-gray-500 shrink-0">{outcomeLabel(entry.outcome)}</span>
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}
