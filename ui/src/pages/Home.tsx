import { useState } from "react";
import { useNavigate } from "react-router-dom";
import { useAuth } from "../context/AuthContext";
import { apiFetch } from "../api/client";
import { GAMES } from "../games";
import type { GameConfig } from "../games";
import type { components } from "../api/types";

type CreateLobbyResponse = components["schemas"]["CreateLobbyResponse"];

function GameCard({ game }: { game: GameConfig }) {
  const { auth } = useAuth();
  const navigate = useNavigate();
  const [error, setError] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);

  async function handleCreateLobby() {
    setError(null);
    setCreating(true);
    try {
      const response = await apiFetch("/api/lobby", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        credentials: "include",
        body: JSON.stringify({ game_type: game.id }),
      });
      if (!response.ok) {
        setError("Failed to create lobby. Please try again.");
        return;
      }
      const data: CreateLobbyResponse = await response.json();
      navigate(`/lobby/${game.id}/${data.lobby_id}`);
    } catch {
      setError("Network error. Please try again.");
    } finally {
      setCreating(false);
    }
  }

  return (
    <div className="bg-gray-800 border border-gray-700 rounded-lg p-6 flex flex-col gap-4">
      <div>
        <h2 className="text-xl font-semibold text-orange-200">{game.displayName}</h2>
        <p className="mt-1 text-gray-400 text-sm">{game.description}</p>
        <p className="mt-1 text-gray-500 text-sm">{game.maxPlayers} players</p>
      </div>
      {error && <p className="text-red-400 text-sm">{error}</p>}
      {auth.status === "authenticated" ? (
        <button
          onClick={handleCreateLobby}
          disabled={creating}
          className="mt-auto bg-orange-600 hover:bg-orange-500 disabled:bg-gray-600 disabled:cursor-not-allowed text-white font-medium py-2 px-4 rounded transition-colors"
        >
          {creating ? "Creating…" : "Create Lobby"}
        </button>
      ) : (
        <p className="mt-auto text-sm text-gray-500 italic">
          {auth.status === "loading" ? "Loading…" : "Log in to play"}
        </p>
      )}
    </div>
  );
}

export default function Home() {
  return (
    <div className="max-w-4xl mx-auto px-4 py-8">
      <h1 className="text-3xl font-bold text-orange-200 mb-2">Games</h1>
      <p className="text-gray-400 mb-8">Choose a game and create a lobby to invite friends.</p>
      <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-6">
        {GAMES.map((game) => (
          <GameCard key={game.id} game={game} />
        ))}
      </div>
    </div>
  );
}
