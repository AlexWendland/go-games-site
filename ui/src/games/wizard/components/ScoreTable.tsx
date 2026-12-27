import { formatRoundResult } from "../status";
import type { RoundResult, ScoreSheet } from "../types";

type ScoreTableProps = {
  scoreSheet: ScoreSheet;
  numPlayers: number;
  roundCount: number;
  positionNames: Record<number, string>;
  scores: Record<number, number>;
};

/** One player's round on the score sheet: the score above bid/won, so narrow columns stay narrow. */
export function RoundResultCell({ result }: { result: RoundResult }) {
  const { score, bidWon } = formatRoundResult(result);
  return (
    <>
      <span className="block">{score}</span>
      <span className="block">{bidWon}</span>
    </>
  );
}

/** Every player's score for each round so far, with running totals. */
export function ScoreTable({ scoreSheet, numPlayers, roundCount, positionNames, scores }: ScoreTableProps) {
  const players = Array.from({ length: numPlayers }, (_, player) => player);
  const rounds = Array.from({ length: roundCount }, (_, index) => index + 1);
  return (
    <div className="metal-panel border border-[#585858] overflow-x-auto">
      <table className="text-xs text-gray-300 w-full">
        <thead>
          <tr>
            <th className="px-2 py-1 text-left border-b border-[#585858]">Round</th>
            {players.map((player) => (
              <th key={player} className="px-2 py-1 text-center border-b border-[#585858]">
                <span className="block max-w-20 truncate">{positionNames[player] ?? `P${player + 1}`}</span>
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rounds.map((round) => (
            <tr key={round} className="border-b border-[#585858] last:border-0">
              <td className="px-2 py-1">{round}</td>
              {players.map((player) => {
                const result = scoreSheet[player]?.[round];
                return (
                  <td key={player} className="px-2 py-1 text-center">
                    {result ? <RoundResultCell result={result} /> : "—"}
                  </td>
                );
              })}
            </tr>
          ))}
          <tr>
            <td className="px-2 py-1 font-bold text-gold-300">Total</td>
            {players.map((player) => (
              <td key={player} className="px-2 py-1 text-center font-bold text-gold-300">
                {scores[player] ?? 0}
              </td>
            ))}
          </tr>
        </tbody>
      </table>
    </div>
  );
}
