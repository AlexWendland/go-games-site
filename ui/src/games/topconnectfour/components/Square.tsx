// Player colours for up to 8 players — all from the design-system palette.
const PLAYER_COLORS = [
  "bg-purple-600 text-white",
  "bg-gold-200 text-black",
  "bg-red-500 text-white",
  "bg-yellow-200 text-black",
  "bg-green-500 text-white",
  "bg-purple-300 text-black",
  "bg-gold-500 text-white",
  "bg-red-300 text-white",
] as const;

// Lighter shades of each player colour used to highlight the winning line.
const PLAYER_WIN_COLORS = [
  "bg-purple-200 text-black",
  "bg-gold-100 text-black",
  "bg-red-200 text-black",
  "bg-yellow-100 text-black",
  "bg-green-200 text-black",
  "bg-purple-100 text-black",
  "bg-gold-200 text-black",
  "bg-red-100 text-black",
] as const;

const PLAYER_SYMBOLS = ["●", "■", "▲", "★", "◆", "✚", "♦", "♥"] as const;

type SquareProps = {
  player: number | null;
  row: number;
  col: number;
  isWinning: boolean;
  isAvailable: boolean;
  isHovered: boolean;
  disabled: boolean;
  onClick: () => void;
  onMouseEnter: () => void;
  onMouseLeave: () => void;
};

export function Square({
  player,
  row,
  col,
  isWinning,
  isAvailable,
  isHovered,
  disabled,
  onClick,
  onMouseEnter,
  onMouseLeave,
}: SquareProps) {
  const playerColorClass = player !== null ? PLAYER_COLORS[player % PLAYER_COLORS.length] : null;
  const winColorClass = player !== null ? PLAYER_WIN_COLORS[player % PLAYER_WIN_COLORS.length] : null;
  const activeColorClass = isWinning ? winColorClass : playerColorClass;

  let bg = "metal-panel";
  if (activeColorClass !== null) {
    bg = activeColorClass.split(" ")[0];
  } else if (isHovered && isAvailable) {
    bg = "bg-purple-900";
  }

  const textColor = activeColorClass !== null
    ? activeColorClass.split(" ")[1]
    : "text-transparent";

  return (
    <button
      disabled={disabled}
      onClick={onClick}
      onMouseEnter={onMouseEnter}
      onMouseLeave={onMouseLeave}
      className={`
        w-full aspect-square flex items-center justify-center
        border border-[#585858] select-none
        text-2xl font-bold transition-colors
        ${bg} ${textColor}
        disabled:cursor-not-allowed
      `}
      aria-label={
        player !== null
          ? `Player ${player + 1} at row ${row + 1}, column ${col + 1}${isWinning ? " — winning" : ""}`
          : `Row ${row + 1}, column ${col + 1}${isAvailable ? " — available" : ""}`
      }
    >
      {player !== null ? PLAYER_SYMBOLS[player % PLAYER_SYMBOLS.length] : "·"}
    </button>
  );
}
