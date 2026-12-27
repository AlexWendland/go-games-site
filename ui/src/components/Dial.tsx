import { useEffect, useState } from "react";

export type DialProps<T extends string | number> = {
  label: string;
  options: readonly T[];
  value: T;
  format: (v: T) => string;
  onChange?: (v: T) => void;
};

const STEP = 30;      // degrees between adjacent items on the cylinder
const RADIUS = 85;    // px — sets physical spacing between items on screen
const PERSP = 350;    // px — per-item perspective (controls squish depth)
const DURATION = 280; // ms

export function Dial<T extends string | number>({
  label,
  options,
  value,
  format,
  onChange,
}: DialProps<T>) {
  const [displayIndex, setDisplayIndex] = useState(() => {
    const i = options.indexOf(value as never);
    return i === -1 ? 0 : i;
  });
  const [offset, setOffset] = useState(0);
  const [animating, setAnimating] = useState(false);

  /* eslint-disable react/set-state-in-effect, react-hooks/exhaustive-deps
     Syncs derived displayIndex to prop changes with a double-render (intentional).
     displayIndex is omitted from deps because including it causes an infinite loop:
     the effect sets displayIndex, which would immediately re-trigger it. */
  useEffect(() => {
    const i = options.indexOf(value as never);
    if (i !== -1 && i !== displayIndex) {
      setDisplayIndex(i);
      setOffset(0);
      setAnimating(false);
    }
  }, [value, options]);
  /* eslint-enable react/set-state-in-effect, react-hooks/exhaustive-deps */

  const readOnly = !onChange;

  function step(dir: 1 | -1) {
    if (animating) return;
    const newIdx = displayIndex + dir;
    if (newIdx < 0 || newIdx >= options.length) return;

    setAnimating(true);
    setOffset(-STEP * dir);

    setTimeout(() => {
      // Snap without transition — end angle equals new-state start angle, so invisible.
      setAnimating(false);
      setOffset(0);
      setDisplayIndex(newIdx);
      onChange?.(options[newIdx]);
    }, DURATION);
  }

  return (
    <div className="flex items-center justify-between py-2.5 border-b border-[#585858] last:border-0">
      <span className="text-xs uppercase tracking-wider text-gray-500">{label}</span>

      <div className="flex items-center gap-1">
        {!readOnly && (
          <button
            onClick={() => step(-1)}
            aria-label={`Decrease ${label}`}
            disabled={displayIndex === 0 || animating}
            className="text-gray-300 hover:text-white active:text-white disabled:opacity-20 disabled:cursor-not-allowed min-w-11 min-h-11 text-center transition-colors"
          >
            ◀
          </button>
        )}

        {/* Drum viewport */}
        <div
          className="relative overflow-hidden"
          style={{
            width: 180,
            height: 22,
            maskImage:
              "linear-gradient(to right, transparent 0%, black 18%, black 82%, transparent 100%)",
            WebkitMaskImage:
              "linear-gradient(to right, transparent 0%, black 18%, black 82%, transparent 100%)",
          }}
        >
          {[-3, -2, -1, 0, 1, 2, 3].map((rel) => {
            const idx = displayIndex + rel;
            if (idx < 0 || idx >= options.length) return null;

            const angleRad = ((rel * STEP + offset) * Math.PI) / 180;
            const facing = Math.cos(angleRad); // 1 at centre, 0 at ±90°
            if (facing <= 0) return null;

            // Physical X position on screen (arc projection)
            const xPos = RADIUS * Math.sin(angleRad);
            // Colour: white at centre, mid-gray at edges
            const ch = Math.round(90 + 165 * facing);

            return (
              <span
                key={idx}
                style={{
                  position: "absolute",
                  left: "50%",
                  top: 0,
                  bottom: 0,
                  display: "flex",
                  alignItems: "center",
                  whiteSpace: "nowrap",
                  transform: `translateX(calc(-50% + ${xPos}px)) perspective(${PERSP}px) rotateY(${rel * STEP + offset}deg)`,
                  color: `rgb(${ch},${ch},${ch})`,
                  opacity: 0.2 + 0.8 * facing,
                  fontSize: 13,
                  fontWeight: rel === 0 ? 600 : 400,
                  transition: animating
                    ? `transform ${DURATION}ms ease-in-out, color ${DURATION}ms ease-in-out, opacity ${DURATION}ms ease-in-out`
                    : "none",
                  pointerEvents: "none",
                  userSelect: "none",
                }}
              >
                {format(options[idx])}
              </span>
            );
          })}
        </div>

        {!readOnly && (
          <button
            onClick={() => step(1)}
            aria-label={`Increase ${label}`}
            disabled={displayIndex === options.length - 1 || animating}
            className="text-gray-300 hover:text-white active:text-white disabled:opacity-20 disabled:cursor-not-allowed min-w-11 min-h-11 text-center transition-colors"
          >
            ▶
          </button>
        )}
      </div>
    </div>
  );
}
