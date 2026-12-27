import { cardColour, cardLabel, cardName, cardNote } from "../cards";

type CardProps = {
  card: number;
  trumpSuit: number;
  isPlayable: boolean;
  isWinner?: boolean;
  isLeader?: boolean;
  onClick?: () => void;
};

/** A single card. Playable cards get a purple border so it is clear what can be tapped. */
export function Card({ card, trumpSuit, isPlayable, isWinner, isLeader, onClick }: CardProps) {
  const note = cardNote(card, trumpSuit);
  const borderColour = isWinner ? "border-gold-300" : isPlayable ? "border-purple-600" : "border-[#707070]";

  return (
    <button
      className={`relative metal-panel border-2 ${borderColour} w-14 h-20 flex flex-col items-center justify-center select-none enabled:active:border-purple-300`}
      onClick={onClick}
      disabled={!isPlayable || !onClick}
      aria-label={cardName(card) || "Empty card slot"}
      type="button"
    >
      {isLeader && (
        <span className="absolute top-1 left-1 text-[10px] text-gold-300 leading-none">Lead</span>
      )}
      {note && (
        <span className="absolute bottom-1 inset-x-0 text-center text-[10px] text-gray-300 leading-none">{note}</span>
      )}
      <span className={`text-2xl font-bold ${cardColour(card)}`}>{cardLabel(card)}</span>
    </button>
  );
}
