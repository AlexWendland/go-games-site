type HistoryControlsProps = {
  step: number;
  maxStep: number;
  onStep: (step: number) => void;
};

export function HistoryControls({ step, maxStep, onStep }: HistoryControlsProps) {
  const buttonClass =
    "w-10 h-10 flex items-center justify-center metal-panel border border-[#585858] " +
    "text-gray-300 hover:text-white hover:brightness-125 " +
    "disabled:opacity-30 disabled:cursor-not-allowed transition-colors";

  return (
    <div className="metal-panel border border-[#585858] px-4 py-3 flex items-center gap-3">
      <button
        onClick={() => onStep(0)}
        disabled={step === 0}
        className={buttonClass}
        aria-label="First move"
      >
        ⏮
      </button>
      <button
        onClick={() => onStep(step - 1)}
        disabled={step === 0}
        className={buttonClass}
        aria-label="Previous move"
      >
        ◀
      </button>
      <span className="flex-1 text-center text-sm text-gray-300">
        {step === 0 ? "Start" : `Move ${step} of ${maxStep}`}
      </span>
      <button
        onClick={() => onStep(step + 1)}
        disabled={step === maxStep}
        className={buttonClass}
        aria-label="Next move"
      >
        ▶
      </button>
      <button
        onClick={() => onStep(maxStep)}
        disabled={step === maxStep}
        className={buttonClass}
        aria-label="Last move"
      >
        ⏭
      </button>
    </div>
  );
}
