package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/AlexWendland/go-games-site/internal/db"
	"github.com/AlexWendland/go-games-site/internal/domain"
)

// GameHistoryQuerier is the narrow set of DB queries needed by the game history
// endpoints. Keeping it narrow lets tests inject a stub instead of a full *db.DB.
type GameHistoryQuerier interface {
	GetGameByGameID(ctx context.Context, gameID string) (db.Game, error)
	GetPlayersByGameRowID(ctx context.Context, gameID int64) ([]db.GetPlayersByGameRowIDRow, error)
	GetGameEventsByGameRowID(ctx context.Context, gameID int64) ([]db.GameEvent, error)
}

type gameHistoryHandler struct {
	querier     GameHistoryQuerier
	gameManager GameManager
}

// lookupGame fetches the game by game_id, writing the HTTP error and returning
// false when the game is not found, still in lobby, or on a DB error.
// A lobby-state game returns 403; a truly unknown ID returns 404.
func (h *gameHistoryHandler) lookupGame(ctx context.Context, w http.ResponseWriter, gameID string) (db.Game, bool) {
	game, err := h.querier.GetGameByGameID(ctx, gameID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return db.Game{}, false
	}
	if errors.Is(err, sql.ErrNoRows) {
		if _, found := h.gameManager.GetLobbyInfo(gameID); found {
			http.Error(w, "game is not finished", http.StatusForbidden)
			return db.Game{}, false
		}
		// Retry DB once to close the lobby→match transition race.
		game, err = h.querier.GetGameByGameID(ctx, gameID)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "game not found", http.StatusNotFound)
			return db.Game{}, false
		}
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return db.Game{}, false
		}
	}
	return game, true
}

func (h *gameHistoryHandler) getGame(w http.ResponseWriter, r *http.Request) {
	gameID := r.PathValue("game_id")

	dbGame, err := h.querier.GetGameByGameID(r.Context(), gameID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// Game not in DB yet — check if there is an active in-memory lobby.
	if errors.Is(err, sql.ErrNoRows) {
		gameType, found := h.gameManager.GetLobbyInfo(gameID)
		if found {
			writeJSON(w, http.StatusOK, GameResponse{
				GameId:   gameID,
				GameType: gameType,
				Status:   GameResponseStatusLobby,
				Players:  map[string]PlayerInfo{},
			})
			return
		}
		// Retry DB once to close the lobby→match transition race.
		dbGame, err = h.querier.GetGameByGameID(r.Context(), gameID)
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "game not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	playerRows, err := h.querier.GetPlayersByGameRowID(r.Context(), dbGame.ID)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	players := make(map[string]PlayerInfo, len(playerRows))
	for _, row := range playerRows {
		players[strconv.FormatInt(row.Position, 10)] = PlayerInfo{
			UserId:      row.UserID,
			DisplayName: row.DisplayName,
		}
	}

	writeJSON(w, http.StatusOK, GameResponse{
		GameId:   dbGame.GameID,
		GameType: dbGame.GameType,
		Status:   GameResponseStatus(dbGame.Status),
		Players:  players,
	})
}

func (h *gameHistoryHandler) getGameHistory(w http.ResponseWriter, r *http.Request) {
	game, ok := h.lookupGame(r.Context(), w, r.PathValue("game_id"))
	if !ok {
		return
	}

	if game.Status != domain.FinishedGameStatus {
		http.Error(w, "game is not finished", http.StatusForbidden)
		return
	}

	eventRows, err := h.querier.GetGameEventsByGameRowID(r.Context(), game.ID)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	events := make([]GameHistoryEvent, len(eventRows))
	for i, row := range eventRows {
		event, err := eventFromRow(row)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		events[i] = event
	}

	writeJSON(w, http.StatusOK, GameHistoryResponse{Events: events})
}

func eventFromRow(row db.GameEvent) (GameHistoryEvent, error) {
	var newState map[string]interface{}
	if err := json.Unmarshal(row.NewState, &newState); err != nil {
		return GameHistoryEvent{}, err
	}

	event := GameHistoryEvent{
		SequenceNumber: int(row.SequenceNumber),
		GameStatus:     GameHistoryEventGameStatus(row.GameStatus),
		NewState:       newState,
		CreatedAt:      row.CreatedAt,
	}

	if len(row.Payload) > 0 {
		var payloadMap map[string]interface{}
		if err := json.Unmarshal(row.Payload, &payloadMap); err == nil {
			event.Payload = &payloadMap
		}
	}

	if row.Position != nil {
		pos := int(*row.Position)
		event.Position = &pos
	}

	return event, nil
}
