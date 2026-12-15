import type { UltimateState } from "./utils";

// ── Sector components ──────────────────────────────────────────────────────

function WonSector({ winner, inWinLine }: { winner: number; inWinLine: boolean }) {
  const borderClass = inWinLine
    ? winner === 0
      ? "border-purple-400"
      : "border-gold-300"
    : "border-[#707070]";
  const textClass = winner === 0 ? "text-purple-200" : "text-gold-200";
  return (
    <div
      className={`metal-panel border-2 ${borderClass} flex items-center justify-center`}
      style={{ aspectRatio: "1" }}
    >
      <span className={`text-4xl font-bold ${textClass}`}>
        {winner === 0 ? "X" : "O"}
      </span>
    </div>
  );
}

type SectorProps = {
  sectorIndex: number;
  state: UltimateState;
  onMove?: (globalIndex: number) => void;
};

function Sector({ sectorIndex, state, onMove }: SectorProps) {
  const sectorOwner = state.sectors_owned[sectorIndex];
  if (sectorOwner !== null) {
    return (
      <WonSector
        winner={sectorOwner % 2}
        inWinLine={state.winning_line.includes(sectorIndex)}
      />
    );
  }

  const isForcedHere = state.sector_to_play === sectorIndex;
  const isFreeChoice = state.sector_to_play === null;
  const isActiveSector = isForcedHere || isFreeChoice;
  const isPlayable = onMove !== undefined && isActiveSector;
  const borderClass = isPlayable ? "border-purple-400" : "border-[#707070]";

  return (
    <div
      className={`metal-panel border-2 ${borderClass} p-1 ${isPlayable ? "brightness-110" : ""}`}
    >
      <div className="grid grid-cols-3 gap-0.5">
        {Array.from({ length: 9 }, (_, localIndex) => {
          const globalIndex = sectorIndex * 9 + localIndex;
          const cellValue = state.moves[globalIndex];
          const isClickable =
            isPlayable && cellValue === null && state.status === "open";
          const textClass =
            cellValue !== null
              ? cellValue % 2 === 0
                ? "text-purple-300"
                : "text-gold-300"
              : "";
          return (
            <button
              key={localIndex}
              onClick={() => isClickable && onMove(globalIndex)}
              disabled={!isClickable}
              className={[
                "aspect-square flex items-center justify-center",
                "border border-[#585858] metal-panel",
                "text-base font-bold select-none",
                isClickable ? "hover:brightness-150 cursor-pointer" : "cursor-default",
                textClass,
              ].join(" ")}
            >
              {cellValue !== null ? (cellValue % 2 === 0 ? "X" : "O") : ""}
            </button>
          );
        })}
      </div>
    </div>
  );
}

// ── Board ──────────────────────────────────────────────────────────────────

type UltimateBoardProps = {
  state: UltimateState;
  onMove?: (globalIndex: number) => void;
};

export function UltimateBoard({ state, onMove }: UltimateBoardProps) {
  return (
    <div className="grid grid-cols-3 gap-2 w-full max-w-lg mx-auto mb-6">
      {Array.from({ length: 9 }, (_, sectorIndex) => (
        <Sector
          key={sectorIndex}
          sectorIndex={sectorIndex}
          state={state}
          onMove={onMove}
        />
      ))}
    </div>
  );
}
