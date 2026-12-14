type ConnectionBadgeProps = {
  connected: boolean;
};

export function ConnectionBadge({ connected }: ConnectionBadgeProps) {
  return (
    <span
      className={`text-xs px-2 py-1 font-medium border ${
        connected
          ? "bg-green-900 border-green-700 text-green-300"
          : "bg-gray-800 border-gray-600 text-gray-400"
      }`}
    >
      {connected ? "Connected" : "Connecting…"}
    </span>
  );
}
