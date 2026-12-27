const SUIT_NAMES = ["Red", "Purple", "Green", "Yellow"] as const;
const SUIT_COLOURS = ["text-red-400", "text-purple-400", "text-green-400", "text-gold-300"] as const;
const CARDS_IN_SUIT = 13;
const JESTER_START = 52;
const WIZARD_START = 56;

/** Full name of a card for screen readers, e.g. "Red 5", "Jester" or "Wizard". Empty for no card (-1). */
export function cardName(card: number): string {
  if (card < 0) return "";
  if (card >= WIZARD_START) return "Wizard";
  if (card >= JESTER_START) return "Jester";
  return `${SUIT_NAMES[Math.floor(card / CARDS_IN_SUIT)]} ${(card % CARDS_IN_SUIT) + 1}`;
}

/** Short label printed on a card, e.g. "R5", "J" or "W". Empty for no card (-1). */
export function cardLabel(card: number): string {
  if (card < 0) return "";
  if (card >= WIZARD_START) return "W";
  if (card >= JESTER_START) return "J";
  return `${SUIT_NAMES[Math.floor(card / CARDS_IN_SUIT)][0]}${(card % CARDS_IN_SUIT) + 1}`;
}

/** Text colour for a card's label: its suit colour, gold for a Wizard, grey otherwise. */
export function cardColour(card: number): string {
  if (card >= WIZARD_START) return "text-gold-300";
  if (card < 0 || card >= JESTER_START) return "text-gray-300";
  return SUIT_COLOURS[Math.floor(card / CARDS_IN_SUIT)];
}

/** A reminder shown in the card's corner: "Wins" for a Wizard, "Loses" for a Jester, "Trump" for a trump card. */
export function cardNote(card: number, trumpSuit: number): string {
  if (card >= WIZARD_START) return "Wins";
  if (card >= JESTER_START) return "Loses";
  if (card >= 0 && Math.floor(card / CARDS_IN_SUIT) === trumpSuit) return "Trump";
  return "";
}

/** The suit names in suit order, for choosing a trump suit. */
export const TRUMP_SUITS = SUIT_NAMES.map((name, suit) => ({ suit, name, colour: SUIT_COLOURS[suit] }));

/** What the trump indicator shows: the suit, "No trump", or that the dealer still has to choose. */
export function trumpLabel(trumpSuit: number, trumpToBeSet: boolean): string {
  if (trumpToBeSet) return "Trump: to be set";
  if (trumpSuit < 0) return "No trump";
  return `Trump: ${SUIT_NAMES[trumpSuit]}`;
}

/** Whether the viewing player may play card now: it is their turn in a trick and the server allows it. */
export function isCardPlayable(card: number, state: { round_state: string; playable_cards: number[] }, isMyTurn: boolean): boolean {
  return isMyTurn && state.round_state === "trick" && state.playable_cards.includes(card);
}
