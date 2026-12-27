import { secondsRemaining } from "../../../components/match/serverClock";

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
  server_now_unix?: number;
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

/**
 * Seconds left for each player, indexed by position. The player to move counts down to the
 * turn deadline; with a chess clock the other player shows their saved time budget.
 */
export function turnSecondsLeft(state: UltimateState, serverNowUnix: number, isChessClock: boolean): [number, number] {
  if (state.status !== "open") return [0, 0];
  const activePlayer = state.move_number % 2;
  const noDeadlineYet = state.turn_deadline_unix <= 0;
  const activeLeft = isChessClock && noDeadlineYet
    ? state.remaining_time[activePlayer]
    : secondsRemaining(state.turn_deadline_unix, serverNowUnix);
  const inactiveLeft = isChessClock ? state.remaining_time[1 - activePlayer] : 0;
  return activePlayer === 0 ? [activeLeft, inactiveLeft] : [inactiveLeft, activeLeft];
}
