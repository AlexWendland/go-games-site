const SUIT_COLORS: Record<number, string> = {
  0: "text-red-400",
  1: "text-purple-400",
  2: "text-green-400",
  3: "text-gold-300",
};

const SUIT_SYMBOLS: Record<number, string> = {
  0: "R",
  1: "P",
  2: "G",
  3: "Y",
};

type CardProps = {
  card: number;
  trumpSuit: number;
  isPlayable: boolean;
  isPlayed?: boolean;
  isWinner?: boolean;
  isLeader?: boolean;
  onClick?: () => void;
};

function cardLabel(card: number): string {
  if (card < 0) return "";
  if (card >= 56) return "W";
  if (card >= 52) return "N";
  const suit = Math.floor(card / 13);
  const value = (card % 13) + 1;
  return `${SUIT_SYMBOLS[suit] ?? "?"}${value}`;
}

function cardColor(card: number): string {
  if (card < 0) return "text-gray-500";
  if (card >= 56) return "text-gold-300";
  if (card >= 52) return "text-gray-400";
  return SUIT_COLORS[Math.floor(card / 13)] ?? "text-white";
}

function cardNote(card: number, trumpSuit: number): string {
  if (card >= 56) return "Wins";
  if (card >= 52) return "Loses";
  const suit = Math.floor(card / 13);
  if (suit === trumpSuit) return "Trump";
  return "";
}

export function Card({ card, trumpSuit, isPlayable, isPlayed, isWinner, isLeader, onClick }: CardProps) {
  const label = cardLabel(card);
  const color = cardColor(card);
  const note = cardNote(card, trumpSuit);
  const borderColor = isWinner ? "border-gold-300" : "border-[#585858]";

  const classes = [
    `relative metal-panel border-2 ${borderColor} w-14 h-20 flex flex-col items-center justify-center select-none`,
    isPlayable && onClick ? "cursor-pointer hover:border-purple-600" : "",
    !isPlayable && !isPlayed ? "opacity-50" : "",
    isPlayed && !isWinner ? "opacity-80" : "",
  ].filter(Boolean).join(" ");

  return (
    <button
      className={classes}
      onClick={onClick}
      disabled={!isPlayable || !onClick}
      aria-label={label || "Empty card slot"}
      type="button"
    >
      {isLeader && (
        <span className="absolute top-1 left-1 text-[9px] text-gold-300 leading-none">Lead</span>
      )}
      {note && (
        <span className="absolute top-1 right-1 text-[9px] text-gray-400 leading-none">{note}</span>
      )}
      <span className={`text-2xl font-bold ${color}`}>{label}</span>
    </button>
  );
}
