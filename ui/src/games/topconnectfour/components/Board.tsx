import { useState } from "react";
import { Square } from "./Square";
import { geometryFns } from "./geometry";

type BoardProps = {
  board: number[][];         // board[row][col] = move number, -1 = empty
  boardSize: number;
  numPlayers: number;
  geometry: string;
  winningLine: [number, number][];
  availableMoves: [number, number][];
  currentViewedMove: number; // moves with number >= this are hidden (history mode)
  currentPlayer: number | null;
  myPosition: number | null;
  gameOver: boolean;
  onMove: (row: number, col: number) => void;
};

type ArrowDir = "up" | "down" | "left" | "right";

const ARROW_PATHS: Record<ArrowDir, string> = {
  up: "M14 12v5a1 1 0 0 1-1 1h-2a1 1 0 0 1-1-1v-5H8a1 1 0 0 1-.7-1.7l4-4a1 1 0 0 1 1.4 0l4 4A1 1 0 0 1 16 12h-2z",
  down: "M10 12V7a1 1 0 0 1 1-1h2a1 1 0 0 1 1 1v5h2a1 1 0 0 1 .7 1.7l-4 4a1 1 0 0 1-1.4 0l-4-4A1 1 0 0 1 8 12h2z",
  left: "M12 10h5a1 1 0 0 1 1 1v2a1 1 0 0 1-1 1h-5v2a1 1 0 0 1-1.7.7l-4-4a1 1 0 0 1 0-1.4l4-4A1 1 0 0 1 12 8v2z",
  right: "M12 14H7a1 1 0 0 1-1-1v-2a1 1 0 0 1 1-1h5V8a1 1 0 0 1 1.7-.7l4 4a1 1 0 0 1 0 1.4l-4 4A1 1 0 0 1 12 16v-2z",
};

function ArrowButton({ dir, onClick, visible }: { dir: ArrowDir; onClick: () => void; visible: boolean }) {
  if (!visible) return <div />;
  return (
    <button
      type="button"
      onClick={onClick}
      aria-label={`Scroll ${dir}`}
      className="flex items-center justify-center w-full h-full text-gray-400 hover:text-gray-100 transition-colors"
    >
      <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" className="w-6 h-6 sm:w-8 sm:h-8">
        <path d={ARROW_PATHS[dir]} fill="currentColor" />
      </svg>
    </button>
  );
}

export function Board({
  board,
  boardSize,
  numPlayers,
  geometry,
  winningLine,
  availableMoves,
  currentViewedMove,
  currentPlayer,
  myPosition,
  gameOver,
  onMove,
}: BoardProps) {
  const [rowOffset, setRowOffset] = useState(0);
  const [colOffset, setColOffset] = useState(0);
  const [hoveredCell, setHoveredCell] = useState<[number, number] | null>(null);

  const normFn = geometryFns[geometry] ?? geometryFns["no_geometry"];

  const showHorizontal = geometry !== "no_geometry";
  const showVertical = geometry !== "no_geometry" && geometry !== "band" && geometry !== "mobius";

  const isAvailable = (r: number, c: number) =>
    availableMoves.some(([ar, ac]) => ar === r && ac === c);
  const isWinning = (r: number, c: number) =>
    winningLine.some(([wr, wc]) => wr === r && wc === c);

  // Determine the player visible at board position (r, c) up to currentViewedMove.
  function playerAt(r: number, c: number): number | null {
    if (!board.length) return null;
    const moveNum = board[r]?.[c] ?? -1;
    if (moveNum < 0 || moveNum >= currentViewedMove) return null;
    return moveNum % numPlayers;
  }

  function handleClick(r: number, c: number) {
    if (gameOver || currentPlayer === null || myPosition !== currentPlayer) return;
    onMove(r, c);
  }

  const isMyTurn = !gameOver && myPosition !== null && myPosition === currentPlayer;

  // Build grid: boardSize+2 columns and rows (+2 for arrow buttons)
  const cells: React.ReactNode[] = [];
  const gridSize = boardSize + 2;

  for (let rowIdx = 0; rowIdx < boardSize; rowIdx++) {
    for (let colIdx = 0; colIdx < boardSize; colIdx++) {
      // rowIdx 0 = top visual row → board row = boardSize-1-rowIdx + rowOffset
      const boardRow = (boardSize - 1 - rowIdx) + rowOffset;
      const boardCol = colIdx + colOffset;
      const norm = normFn(boardSize, boardRow, boardCol);
      const gridRow = rowIdx + 2; // 1-indexed, offset by arrow row
      const gridCol = colIdx + 2;

      if (norm === null) {
        cells.push(
          <div key={`${rowIdx}-${colIdx}`} style={{ gridRow, gridColumn: gridCol }}
            className="border border-[#333] metal-panel opacity-25" />,
        );
        continue;
      }

      const [nr, nc] = norm;
      const player = playerAt(nr, nc);
      const available = isAvailable(nr, nc);
      const winning = isWinning(nr, nc);
      const hovered = hoveredCell !== null && hoveredCell[0] === nr && hoveredCell[1] === nc;

      cells.push(
        <div key={`${rowIdx}-${colIdx}`} style={{ gridRow, gridColumn: gridCol }}>
          <Square
            player={player}
            row={nr}
            col={nc}
            isWinning={winning}
            isAvailable={available}
            isHovered={hovered}
            disabled={!isMyTurn || !available}
            onClick={() => handleClick(nr, nc)}
            onMouseEnter={() => setHoveredCell([nr, nc])}
            onMouseLeave={() => setHoveredCell(null)}
          />
        </div>,
      );
    }
  }

  return (
    <div
      className="grid gap-0.5 aspect-square w-full max-w-[480px] mx-auto"
      style={{
        gridTemplateColumns: `repeat(${gridSize}, minmax(0, 1fr))`,
        gridTemplateRows: `repeat(${gridSize}, minmax(0, 1fr))`,
      }}
    >
      {/* Top arrow */}
      <div style={{ gridRow: 1, gridColumn: `1 / span ${gridSize}` }} className="flex justify-center py-0.5">
        <ArrowButton dir="up" onClick={() => setRowOffset(rowOffset + 1)} visible={showVertical} />
      </div>
      {/* Bottom arrow */}
      <div style={{ gridRow: gridSize, gridColumn: `1 / span ${gridSize}` }} className="flex justify-center py-0.5">
        <ArrowButton dir="down" onClick={() => setRowOffset(rowOffset - 1)} visible={showVertical} />
      </div>
      {/* Left arrow */}
      <div style={{ gridRow: `2 / span ${boardSize}`, gridColumn: 1 }} className="flex items-center justify-center px-0.5">
        <ArrowButton dir="left" onClick={() => setColOffset(colOffset - 1)} visible={showHorizontal} />
      </div>
      {/* Right arrow */}
      <div style={{ gridRow: `2 / span ${boardSize}`, gridColumn: gridSize }} className="flex items-center justify-center px-0.5">
        <ArrowButton dir="right" onClick={() => setColOffset(colOffset + 1)} visible={showHorizontal} />
      </div>
      {cells}
    </div>
  );
}
