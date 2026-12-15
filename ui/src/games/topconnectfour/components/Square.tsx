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
  let bg = "metal-panel";
  if (player !== null) {
    bg = isWinning ? "bg-yellow-400" : PLAYER_COLORS[player % PLAYER_COLORS.length].split(" ")[0];
  } else if (isHovered && isAvailable) {
    bg = "bg-purple-900";
  } else if (isAvailable) {
    bg = "metal-panel";
  }

  const textColor = player !== null
    ? (isWinning ? "text-black" : PLAYER_COLORS[player % PLAYER_COLORS.length].split(" ")[1])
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
        text-sm font-bold transition-colors
        ${bg} ${textColor}
        disabled:cursor-not-allowed
      `}
      aria-label={
        player !== null
          ? `Player ${player + 1} at row ${row + 1}, column ${col + 1}`
          : `Row ${row + 1}, column ${col + 1}${isAvailable ? " — available" : ""}`
      }
    >
      {player !== null ? PLAYER_SYMBOLS[player % PLAYER_SYMBOLS.length] : "·"}
    </button>
  );
}
