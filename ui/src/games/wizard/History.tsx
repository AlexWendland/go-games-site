import type { HistoryComponentProps } from "../types";
import { ScoreTable } from "./components/ScoreTable";
import { historySummary } from "./status";
import type { WizardSaveState } from "./types";

export function WizardHistory({ events, players }: HistoryComponentProps) {
  if (events.length === 0) {
    return <p className="text-carved text-center">No history yet.</p>;
  }

  const finalSave = events[events.length - 1].new_state as WizardSaveState;
  const summary = historySummary(finalSave);
  const positionNames: Record<number, string> = {};
  for (let position = 0; position < summary.numPlayers; position++) {
    positionNames[position] = players[String(position)]?.display_name ?? `Player ${position + 1}`;
  }
  const winnersText = summary.winners.map((winner) => positionNames[winner]).join(", ");

  return (
    <div className="max-w-2xl mx-auto px-4 py-8 space-y-4">
      <div>
        <h1 className="text-4xl font-display text-carved">Wizard</h1>
        {winnersText && <p className="text-carved mt-1">{winnersText} wins!</p>}
      </div>

      <ScoreTable
        scoreSheet={finalSave.score_sheet ?? {}}
        numPlayers={summary.numPlayers}
        roundCount={summary.roundsPlayed}
        positionNames={positionNames}
        scores={summary.scores}
      />
    </div>
  );
}
