type PlayerCardProps = {
  label: string;
  name: string;
  isActive: boolean;
  isCurrentUser: boolean;
  secondsLeft: number;
  maxSeconds: number;
};

export function PlayerCard({
  label,
  name,
  isActive,
  isCurrentUser,
  secondsLeft,
  maxSeconds,
}: PlayerCardProps) {
  const timerPercent = maxSeconds > 0 ? Math.min(100, Math.round((secondsLeft / maxSeconds) * 100)) : 0;
  const timerColor =
    timerPercent > 50 ? "bg-green-500" : timerPercent > 20 ? "bg-yellow-500" : "bg-red-500";

  return (
    <div
      className={`flex-1 rounded-lg border px-4 py-3 transition-colors ${
        isActive
          ? "bg-orange-900/30 border-orange-600"
          : "bg-gray-800 border-gray-700"
      } ${isCurrentUser ? "ring-1 ring-orange-400" : ""}`}
    >
      <div className="flex items-center gap-2 mb-1">
        <span className="text-2xl font-bold text-orange-300">{label}</span>
        <span className="text-sm font-semibold text-gray-100 truncate">{name}</span>
        {isCurrentUser && <span className="text-xs text-gray-500 ml-auto">(you)</span>}
      </div>
      {isActive && maxSeconds > 0 && (
        <div className="mt-2">
          <div className="flex justify-between text-xs text-gray-400 mb-1">
            <span>Time remaining</span>
            <span>{secondsLeft}s</span>
          </div>
          <div className="h-1.5 bg-gray-700 rounded-full overflow-hidden">
            <div
              className={`h-full rounded-full transition-all duration-1000 ${timerColor}`}
              style={{ width: `${timerPercent}%` }}
            />
          </div>
        </div>
      )}
    </div>
  );
}
