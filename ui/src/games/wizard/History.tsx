import type { HistoryComponentProps } from "../types";

type RoundResult = {
  bid: number;
  tricks_won: number;
  score: number;
};

type WizardState = {
  score_sheet: Record<number, Record<number, RoundResult>>;
  winners: number[];
  scores: Record<number, number>;
  round_number: number;
  max_round_number: number;
};

export function WizardHistory({ events, players }: HistoryComponentProps) {
  if (events.length === 0) {
    return <p className="text-carved text-center">No history yet.</p>;
  }

  const finalState = events[events.length - 1].new_state as WizardState;
  const numPlayers = Object.keys(players).length || 4;
  const positionNames: Record<number, string> = {};
  for (let i = 0; i < numPlayers; i++) {
    positionNames[i] = players[String(i)]?.display_name ?? `Player ${i + 1}`;
  }

  const winnersText = (finalState.winners?.length ?? 0) > 0
    ? finalState.winners.map((w) => positionNames[w] ?? `P${w + 1}`).join(", ")
    : null;

  const scoreSheet = finalState.score_sheet ?? {};
  const scores = finalState.scores ?? {};
  const roundCount = finalState.round_number;

  return (
    <div className="max-w-2xl mx-auto px-4 py-8 space-y-4">
      <div>
        <h1 className="text-4xl font-display text-carved">Wizard</h1>
        {winnersText && <p className="text-carved mt-1">{winnersText} wins!</p>}
      </div>

      <div className="metal-panel border border-[#585858] overflow-x-auto">
        <table className="text-xs text-gray-300 w-full">
          <thead>
            <tr>
              <th className="px-2 py-1 text-left border-b border-[#585858] text-gray-400">Round</th>
              {Array.from({ length: numPlayers }, (_, i) => (
                <th key={i} className="px-2 py-1 text-center border-b border-[#585858]">
                  {positionNames[i]}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {Array.from({ length: roundCount }, (_, idx) => {
              const round = idx + 1;
              return (
                <tr key={round} className="border-b border-[#585858] last:border-0">
                  <td className="px-2 py-1 text-gray-400">{round}</td>
                  {Array.from({ length: numPlayers }, (_, p) => {
                    const result = scoreSheet[p]?.[round];
                    return (
                      <td key={p} className="px-2 py-1 text-center">
                        {result
                          ? <span title={`bid ${result.bid}, won ${result.tricks_won}`}>
                              {result.score > 0 ? `+${result.score}` : result.score}
                            </span>
                          : "—"
                        }
                      </td>
                    );
                  })}
                </tr>
              );
            })}
            <tr>
              <td className="px-2 py-1 font-bold text-gold-300">Total</td>
              {Array.from({ length: numPlayers }, (_, p) => (
                <td key={p} className="px-2 py-1 text-center font-bold text-gold-300">
                  {scores[p] ?? 0}
                </td>
              ))}
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  );
}
