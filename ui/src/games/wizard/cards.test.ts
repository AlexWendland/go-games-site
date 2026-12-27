import { describe, expect, it } from "vitest";
import { cardColour, cardLabel, cardName, cardNote, isCardPlayable, trumpLabel } from "./cards";

describe("card display", () => {
  const cases: { card: number; wantName: string; wantLabel: string; wantColour: string }[] = [
    { card: 0, wantName: "Red 1", wantLabel: "R1", wantColour: "text-red-400" },
    { card: 17, wantName: "Purple 5", wantLabel: "P5", wantColour: "text-purple-400" },
    { card: 38, wantName: "Green 13", wantLabel: "G13", wantColour: "text-green-400" },
    { card: 51, wantName: "Yellow 13", wantLabel: "Y13", wantColour: "text-gold-300" },
    { card: 52, wantName: "Jester", wantLabel: "J", wantColour: "text-gray-300" },
    { card: 59, wantName: "Wizard", wantLabel: "W", wantColour: "text-gold-300" },
    { card: -1, wantName: "", wantLabel: "", wantColour: "text-gray-300" },
  ];

  it.each(cases)("card $card is $wantName", ({ card, wantName, wantLabel, wantColour }) => {
    const got = [cardName(card), cardLabel(card), cardColour(card)];

    expect(got).toEqual([wantName, wantLabel, wantColour]);
  });
});

describe("cardNote", () => {
  const cases: { name: string; card: number; trumpSuit: number; want: string }[] = [
    { name: "wizard", card: 56, trumpSuit: 0, want: "Wins" },
    { name: "jester", card: 52, trumpSuit: 0, want: "Loses" },
    { name: "trump card", card: 14, trumpSuit: 1, want: "Trump" },
    { name: "plain card", card: 14, trumpSuit: 0, want: "" },
    { name: "no card when there is no trump", card: -1, trumpSuit: -1, want: "" },
  ];

  it.each(cases)("$name", ({ card, trumpSuit, want }) => {
    const got = cardNote(card, trumpSuit);

    expect(got).toBe(want);
  });
});

describe("trumpLabel", () => {
  const cases: { name: string; trumpSuit: number; trumpToBeSet: boolean; want: string }[] = [
    { name: "dealer still choosing", trumpSuit: -1, trumpToBeSet: true, want: "Trump: to be set" },
    { name: "no trump", trumpSuit: -1, trumpToBeSet: false, want: "No trump" },
    { name: "a suit", trumpSuit: 2, trumpToBeSet: false, want: "Trump: Green" },
  ];

  it.each(cases)("$name", ({ trumpSuit, trumpToBeSet, want }) => {
    const got = trumpLabel(trumpSuit, trumpToBeSet);

    expect(got).toBe(want);
  });
});

describe("isCardPlayable", () => {
  const cases: { name: string; roundState: string; isMyTurn: boolean; card: number; want: boolean }[] = [
    { name: "my turn in a trick and allowed", roundState: "trick", isMyTurn: true, card: 0, want: true },
    { name: "a card the server does not allow", roundState: "trick", isMyTurn: true, card: 14, want: false },
    { name: "someone else's turn", roundState: "trick", isMyTurn: false, card: 0, want: false },
    { name: "while bidding", roundState: "bidding", isMyTurn: true, card: 0, want: false },
  ];

  it.each(cases)("$name", ({ roundState, isMyTurn, card, want }) => {
    const got = isCardPlayable(card, { round_state: roundState, playable_cards: [0] }, isMyTurn);

    expect(got).toBe(want);
  });
});
