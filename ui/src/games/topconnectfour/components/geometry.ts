// Geometry normalisation functions matching the Go backend exactly.
// Returns [-1, -1] when the position is off the board for bounded topologies.

function mod(a: number, b: number): number {
  return ((a % b) + b) % b;
}

function floorDiv(a: number, b: number): number {
  return Math.floor(a / b);
}

export type GeometryFn = (boardSize: number, row: number, col: number) => [number, number] | null;

function noGeometry(boardSize: number, row: number, col: number): [number, number] | null {
  if (row < 0 || row >= boardSize || col < 0 || col >= boardSize) return null;
  return [row, col];
}

function torusGeometry(boardSize: number, row: number, col: number): [number, number] {
  return [mod(row, boardSize), mod(col, boardSize)];
}

function bandGeometry(boardSize: number, row: number, col: number): [number, number] | null {
  if (row < 0 || row >= boardSize) return null;
  return [row, mod(col, boardSize)];
}

function mobiusGeometry(boardSize: number, row: number, col: number): [number, number] | null {
  if (row < 0 || row >= boardSize) return null;
  const flipCount = floorDiv(col, boardSize);
  col = mod(col, boardSize);
  if (mod(flipCount, 2) === 1) {
    row = boardSize - 1 - row;
  }
  return [row, col];
}

function kleinGeometry(boardSize: number, row: number, col: number): [number, number] {
  row = mod(row, boardSize);
  const flipCount = floorDiv(col, boardSize);
  col = mod(col, boardSize);
  if (mod(flipCount, 2) === 1) {
    row = boardSize - 1 - row;
  }
  return [row, col];
}

function rp2Geometry(boardSize: number, row: number, col: number): [number, number] {
  const colFlipCount = floorDiv(col, boardSize);
  const rowFlipCount = floorDiv(row, boardSize);
  row = mod(row, boardSize);
  col = mod(col, boardSize);
  if (mod(colFlipCount, 2) === 1) {
    row = boardSize - 1 - row;
  }
  if (mod(rowFlipCount, 2) === 1) {
    col = boardSize - 1 - col;
  }
  return [row, col];
}

function sphereGeometry(boardSize: number, row: number, col: number): [number, number] {
  while (!(row >= 0 && row < boardSize && col >= 0 && col < boardSize)) {
    if (row >= boardSize) {
      [row, col] = [col, 2 * boardSize - row - 1];
    } else if (row < 0) {
      [row, col] = [col, (-row) - 1];
    } else if (col >= boardSize) {
      [col, row] = [row, 2 * boardSize - col - 1];
    } else {
      [col, row] = [row, (-col) - 1];
    }
  }
  return [row, col];
}

export const geometryFns: Record<string, GeometryFn> = {
  no_geometry: noGeometry,
  torus: torusGeometry,
  band: bandGeometry,
  mobius: mobiusGeometry,
  klein: kleinGeometry,
  rp2: rp2Geometry,
  sphere: sphereGeometry,
};
