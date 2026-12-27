/**
 * Seconds the server's clock is ahead of this device's clock, measured when a state arrives.
 * Add it to the device's time to count down to a server deadline. 0 when the server did not send its time.
 */
export function serverClockOffset(serverNowUnix: number | undefined, clientNowUnix: number): number {
  if (serverNowUnix === undefined) return 0;
  return serverNowUnix - clientNowUnix;
}

/** Whole seconds left before the turn deadline; 0 when there is no deadline or it has passed. */
export function secondsRemaining(deadlineUnix: number, nowUnix: number): number {
  if (deadlineUnix <= 0) return 0;
  return Math.max(0, deadlineUnix - nowUnix);
}
