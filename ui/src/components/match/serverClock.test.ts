import { describe, expect, it } from "vitest";
import { secondsRemaining, serverClockOffset } from "./serverClock";

describe("serverClockOffset", () => {
  const cases: { name: string; serverNowUnix: number | undefined; clientNowUnix: number; want: number }[] = [
    { name: "device clock behind the server", serverNowUnix: 1010, clientNowUnix: 1000, want: 10 },
    { name: "device clock ahead of the server", serverNowUnix: 1000, clientNowUnix: 1010, want: -10 },
    { name: "server time missing", serverNowUnix: undefined, clientNowUnix: 1000, want: 0 },
  ];

  it.each(cases)("$name", ({ serverNowUnix, clientNowUnix, want }) => {
    const got = serverClockOffset(serverNowUnix, clientNowUnix);

    expect(got).toBe(want);
  });
});

describe("secondsRemaining", () => {
  const cases: { name: string; deadlineUnix: number; nowUnix: number; want: number }[] = [
    { name: "time left", deadlineUnix: 1030, nowUnix: 1000, want: 30 },
    { name: "deadline passed", deadlineUnix: 1000, nowUnix: 1005, want: 0 },
    { name: "no deadline", deadlineUnix: 0, nowUnix: 1000, want: 0 },
  ];

  it.each(cases)("$name", ({ deadlineUnix, nowUnix, want }) => {
    const got = secondsRemaining(deadlineUnix, nowUnix);

    expect(got).toBe(want);
  });
});
