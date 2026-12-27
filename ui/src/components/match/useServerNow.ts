import { useEffect, useState } from "react";

/**
 * The server's current time in whole Unix seconds, ticking every second while isRunning.
 * clockOffset (from serverClockOffset) corrects for this device's clock, so countdowns to
 * server deadlines are right even when the device's clock is wrong.
 */
export function useServerNow(clockOffset: number, isRunning: boolean): number {
  const [deviceNowUnix, setDeviceNowUnix] = useState(() => Math.floor(Date.now() / 1000));

  useEffect(() => {
    if (!isRunning) return;
    const tick = () => setDeviceNowUnix(Math.floor(Date.now() / 1000));
    // Tick straight away as well, so a clock that starts running long after mounting is not stale.
    const firstTick = setTimeout(tick, 0);
    const interval = setInterval(tick, 1000);
    return () => {
      clearTimeout(firstTick);
      clearInterval(interval);
    };
  }, [isRunning]);

  return deviceNowUnix + clockOffset;
}
