export type UltimateState = {
  moves: (number | null)[];
  sector_to_play: number | null;
  sectors_owned: (number | null)[];
  winner: number | null;
  winning_line: number[];
  move_number: number;
  status: string;
  turn_deadline_unix: number;
  remaining_time: [number, number];
};

export function statusText(
  state: UltimateState,
  positionNames: Record<number, string>,
): string {
  if (state.status === "finished") {
    if (state.winner === null) return "Draw!";
    const name = positionNames[state.winner] ?? (state.winner === 0 ? "X" : "O");
    return `${name} wins!`;
  }
  const currentPosition = state.move_number % 2;
  const name = positionNames[currentPosition] ?? (currentPosition === 0 ? "X" : "O");
  return `${name}'s turn`;
}
