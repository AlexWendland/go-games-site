import { act, renderHook } from "@testing-library/react";
import { describe, expect, it, vi } from "vitest";
import { useServerNow } from "./useServerNow";

describe("useServerNow", () => {
  const cases: { name: string; clockOffset: number; isRunning: boolean; wantBefore: number; wantAfter: number }[] = [
    { name: "ticks with the device clock while running", clockOffset: 0, isRunning: true, wantBefore: 1000, wantAfter: 1001 },
    { name: "adds the server clock offset", clockOffset: 10, isRunning: true, wantBefore: 1010, wantAfter: 1011 },
    { name: "stands still when not running", clockOffset: 0, isRunning: false, wantBefore: 1000, wantAfter: 1000 },
  ];

  it.each(cases)("$name", ({ clockOffset, isRunning, wantBefore, wantAfter }) => {
    vi.useFakeTimers({ now: new Date(1000 * 1000), toFake: ["Date", "setInterval", "clearInterval"] });

    const { result } = renderHook(() => useServerNow(clockOffset, isRunning));
    const before = result.current;
    act(() => vi.advanceTimersByTime(1000));

    expect([before, result.current]).toEqual([wantBefore, wantAfter]);
  });

  it("catches up straight away when it starts running", () => {
    vi.useFakeTimers({ now: new Date(1000 * 1000), toFake: ["Date", "setTimeout", "clearTimeout", "setInterval", "clearInterval"] });
    const { result, rerender } = renderHook(({ isRunning }) => useServerNow(0, isRunning), { initialProps: { isRunning: false } });
    vi.setSystemTime(new Date(1005 * 1000));

    rerender({ isRunning: true });
    act(() => vi.advanceTimersByTime(0));

    expect(result.current).toBe(1005);
  });
});
