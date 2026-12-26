export type TopConnectFourState = {
  board: number[][];
  winner: number;      // -1 = no winner
  winning_line: [number, number][];
  available_moves: [number, number][];
  current_move: number;
  status: string;
  board_size: number;
  num_players: number;
  geometry: string;
  gravity: string;
};
