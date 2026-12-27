import { act, fireEvent, render, screen, within } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { WizardSettingsPanel } from "./SettingsPanel";

describe("WizardSettingsPanel", () => {
  const cases: { rule: string; key: string; clicked: "On" | "Off"; want: boolean }[] = [
    { rule: "Last winner leads next round", key: "last_winner_leads", clicked: "Off", want: false },
    { rule: "Bids can't equal tricks (round 4+)", key: "bid_total_restricted", clicked: "Off", want: false },
    { rule: "Hidden first round", key: "hidden_first_round", clicked: "Off", want: false },
    { rule: "Hidden first round", key: "hidden_first_round", clicked: "On", want: true },
  ];

  it.each(cases)("host turning $rule $clicked sends $key = $want", ({ rule, key, clicked, want }) => {
    const onUpdate = vi.fn();
    const settings = { max_players: 4, last_winner_leads: true, bid_total_restricted: true, hidden_first_round: false };
    render(<WizardSettingsPanel settings={settings} isHost={true} onUpdate={onUpdate} />);

    fireEvent.click(within(screen.getByRole("group", { name: rule })).getByRole("button", { name: clicked }));

    expect(onUpdate).toHaveBeenCalledWith({ ...settings, [key]: want });
  });

  const displayCases: { name: string; storedValue: boolean | undefined; wantPressed: string }[] = [
    { name: "a stored false shows as Off", storedValue: false, wantPressed: "Off" },
    { name: "a stored true shows as On", storedValue: true, wantPressed: "On" },
    { name: "a missing value shows as On", storedValue: undefined, wantPressed: "On" },
  ];

  it.each(displayCases)("$name", ({ storedValue, wantPressed }) => {
    render(<WizardSettingsPanel settings={{ max_players: 4, hidden_first_round: storedValue }} isHost={false} onUpdate={() => {}} />);

    const pressed = within(screen.getByRole("group", { name: "Hidden first round" })).getByRole("button", { pressed: true });

    expect(pressed).toHaveTextContent(wantPressed);
  });

  it("does not let a non-host change a house rule", () => {
    const onUpdate = vi.fn();
    render(<WizardSettingsPanel settings={{ max_players: 4 }} isHost={false} onUpdate={onUpdate} />);

    const offButton = within(screen.getByRole("group", { name: "Hidden first round" })).getByRole("button", { name: "Off" });
    fireEvent.click(offButton);

    expect(offButton).toBeDisabled();
    expect(onUpdate).not.toHaveBeenCalled();
  });

  const timeCases: { name: string; stored: number | undefined; button: string; want: number }[] = [
    { name: "increasing from the default 60s gives 90s", stored: undefined, button: "Increase Time per move", want: 90 },
    { name: "decreasing from 30s gives 15s", stored: 30, button: "Decrease Time per move", want: 15 },
  ];

  it.each(timeCases)("$name", ({ stored, button, want }) => {
    vi.useFakeTimers();
    const onUpdate = vi.fn();
    const settings = { max_players: 4, time_per_move: stored };
    render(<WizardSettingsPanel settings={settings} isHost={true} onUpdate={onUpdate} />);

    fireEvent.click(screen.getByRole("button", { name: button }));
    act(() => vi.runAllTimers());

    expect(onUpdate).toHaveBeenCalledWith({ ...settings, time_per_move: want });
  });

  it("does not offer a non-host the time per move arrows", () => {
    render(<WizardSettingsPanel settings={{ max_players: 4 }} isHost={false} onUpdate={() => {}} />);

    const arrows = screen.queryAllByRole("button", { name: /Time per move/ });

    expect(arrows).toHaveLength(0);
  });
});
