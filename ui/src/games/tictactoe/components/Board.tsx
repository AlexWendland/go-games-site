type TicTacToeBoardProps = {
  board: string[];
  winLine: number[];
  onMove?: (index: number) => void;
};

export function TicTacToeBoard({ board, winLine, onMove }: TicTacToeBoardProps) {
  return (
    <div className="grid grid-cols-3 gap-2 max-w-xs mx-auto mb-6">
      {board.map((cell, index) => {
        const isEmpty = cell === "";
        const isWinCell = winLine.includes(index);
        const canClick = onMove !== undefined && isEmpty;
        return (
          <button
            key={index}
            onClick={() => canClick && onMove(index)}
            disabled={!canClick}
            className={[
              "aspect-square flex items-center justify-center text-4xl font-bold transition-colors select-none",
              "metal-panel",
              isWinCell ? "bg-purple-900 border-2 border-purple-600" : "border border-[#585858]",
              canClick ? "hover:brightness-125 cursor-pointer" : "cursor-default",
            ].join(" ")}
          >
            <span
              className={
                cell === "x"
                  ? "text-purple-300"
                  : cell === "o"
                    ? "text-gold-300"
                    : ""
              }
            >
              {cell === "x" ? "X" : cell === "o" ? "O" : ""}
            </span>
          </button>
        );
      })}
    </div>
  );
}
