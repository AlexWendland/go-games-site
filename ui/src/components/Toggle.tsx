export type ToggleProps<T extends string> = {
  options: readonly T[];
  value: T;
  format: (v: T) => string;
  onChange?: (v: T) => void;
};

/**
 * A two- (or more) option toggle where the selected option sits pressed into the
 * surface and unselected options appear as raised metal buttons.
 */
export function Toggle<T extends string>({ options, value, format, onChange }: ToggleProps<T>) {
  return (
    <div className="flex flex-wrap justify-end gap-2">
      {options.map((option) => {
        const isSelected = value === option;
        return (
          <button
            key={option}
            type="button"
            onClick={() => onChange?.(option)}
            disabled={!onChange}
            aria-pressed={isSelected}
            className={[
              "min-h-11 min-w-11 px-3 text-xs font-medium select-none border transition-transform duration-150",
              isSelected
                ? "bg-purple-900 border-purple-600 text-white translate-y-[3px]"
                : "metal-panel border-[#707070] text-gray-300",
              onChange && !isSelected ? "cursor-pointer active:translate-y-[3px]" : "cursor-default",
            ].join(" ")}
          >
            {format(option)}
          </button>
        );
      })}
    </div>
  );
}
