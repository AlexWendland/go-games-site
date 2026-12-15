import { PlugConnected, PlugDisconnected } from "../icons";

type PlayerCardProps = {
  label: string;
  name: string;
  isActive: boolean;
  isCurrentUser: boolean;
  connected: boolean;
  secondsLeft: number;
  maxSeconds: number;
  showTimer?: boolean;
  showConnected?: boolean;
};

export function PlayerCard({
  label,
  name,
  isActive,
  isCurrentUser,
  connected,
  secondsLeft,
  maxSeconds,
  showTimer,
  showConnected = true,
}: PlayerCardProps) {
  const timerPercent = maxSeconds > 0 ? Math.min(100, Math.round((secondsLeft / maxSeconds) * 100)) : 0;
  const displayTimer = (showTimer ?? isActive) && maxSeconds > 0;
  const timerColor =
    timerPercent > 50 ? "bg-green-500" : timerPercent > 20 ? "bg-yellow-500" : "bg-red-500";

  return (
    <div
      className={`flex-1 border border-[#585858] px-4 py-3 transition-colors ${
        isActive
          ? "bg-purple-900 border-purple-600"
          : "metal-panel"
      } ${isCurrentUser ? "border-purple-400" : ""}`}
    >
      <div className="flex items-center gap-2 mb-1">
        <span className="text-3xl font-display text-purple-300">{label}</span>
        <span className={`text-sm truncate ${isCurrentUser ? "font-bold text-purple-200" : "font-semibold text-gray-100"}`}>
          {name}
        </span>
        {showConnected && (connected ? (
          <PlugConnected
            size={20}
            className="ml-auto shrink-0 text-green-400"
            aria-label="Connected"
          />
        ) : (
          <PlugDisconnected
            size={20}
            className="ml-auto shrink-0 text-red-400"
            aria-label="Disconnected"
          />
        ))}
      </div>
      {displayTimer && (
        <div className="mt-2">
          <div className="flex justify-between text-xs text-gray-400 mb-1">
            <span>Time remaining</span>
            <span>{secondsLeft}s</span>
          </div>
          <div className="h-1.5 bg-[#464646] overflow-hidden">
            <div
              className={`h-full transition-all duration-1000 ${timerColor}`}
              style={{ width: `${timerPercent}%` }}
            />
          </div>
        </div>
      )}
    </div>
  );
}
