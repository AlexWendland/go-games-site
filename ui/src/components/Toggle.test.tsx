import { fireEvent, render, screen } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { Toggle } from "./Toggle";

describe("Toggle", () => {
  const cases: { name: string; editable: boolean; wantCalls: string[][]; wantDisabled: boolean }[] = [
    { name: "editable toggle reports the clicked option", editable: true, wantCalls: [["b"]], wantDisabled: false },
    { name: "read-only toggle ignores clicks", editable: false, wantCalls: [], wantDisabled: true },
  ];

  it.each(cases)("$name", ({ editable, wantCalls, wantDisabled }) => {
    const onChange = vi.fn();
    render(<Toggle options={["a", "b"]} value="a" format={(v) => v.toUpperCase()} onChange={editable ? onChange : undefined} />);

    fireEvent.click(screen.getByRole("button", { name: "B" }));

    expect(screen.getByRole("button", { pressed: true })).toHaveTextContent("A");
    expect(screen.getByRole("button", { name: "B" }).hasAttribute("disabled")).toBe(wantDisabled);
    expect(onChange.mock.calls).toEqual(wantCalls);
  });
});
