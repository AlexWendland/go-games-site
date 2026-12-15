export type ToggleProps<T extends string> = {
  options: readonly T[];
  value: T;
  format: (v: T) => string;
  onChange?: (v: T) => void;
};

/**
 * A two- (or more) option toggle where the selected option sits flat on the
 * surface and unselected options appear as raised physical buttons.
 */
export function Toggle<T extends string>({ options, value, format, onChange }: ToggleProps<T>) {
  return (
    <div className="flex gap-3 items-end">
      {options.map((option) => {
        const isSelected = value === option;
        return (
          <button
            key={option}
            onClick={() => onChange?.(option)}
            disabled={!onChange}
            className={[
              "px-3 py-[3px] text-xs font-medium select-none",
              onChange && !isSelected ? "cursor-pointer" : "cursor-default",
            ]
              .filter(Boolean)
              .join(" ")}
            style={{
              color: isSelected ? "white" : "#9ca3af",
              background: isSelected ? "transparent" : "rgba(255,255,255,0.06)",
              border: `1px solid ${isSelected ? "transparent" : "#707070"}`,
              boxShadow: isSelected
                ? "none"
                : "0 3px 0 rgba(0,0,0,0.55), inset 0 1px 0 rgba(255,255,255,0.08)",
              transform: isSelected ? "translateY(3px)" : "translateY(0)",
              transition:
                "transform 180ms ease, box-shadow 180ms ease, border-color 180ms ease, color 180ms ease, background 180ms ease",
            }}
          >
            {format(option)}
          </button>
        );
      })}
    </div>
  );
}
