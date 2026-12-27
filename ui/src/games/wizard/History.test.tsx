import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { WizardHistory } from "./History";

describe("WizardHistory", () => {
  it("shows the winner and each round from the saved game", () => {
    const finishedSave = {
      num_players: 6,
      current_round: 11,
      score_sheet: { 0: { 1: { bid: 1, tricks_won: 1, score: 30 } }, 1: { 1: { bid: 1, tricks_won: 0, score: -10 } }, 2: {}, 3: {}, 4: {}, 5: {} },
    };
    const players = Object.fromEntries(
      ["Ann", "Bob", "Cat", "Dan", "Eve", "Fay"].map((name, position) => [String(position), { user_id: name, display_name: name }]),
    );

    render(
      <WizardHistory
        gameId="game-1"
        players={players}
        events={[{ sequence_number: 1, position: 0, payload: {}, new_state: finishedSave, game_status: "finished", created_at: "" }]}
      />,
    );

    expect(screen.getByText("Ann wins!")).toBeInTheDocument();
    expect(screen.getByText("+30")).toBeInTheDocument();
    expect(screen.getByText("1/0")).toBeInTheDocument();
  });
});
