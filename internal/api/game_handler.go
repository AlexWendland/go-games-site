package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/gorilla/websocket"

	"github.com/AlexWendland/go-games-site/internal/domain"
	"github.com/AlexWendland/go-games-site/internal/lobby"
	"github.com/AlexWendland/go-games-site/internal/match"
)

var wsUpgrader = websocket.Upgrader{
	// TODO: restrict allowed origins in production.
	CheckOrigin: func(r *http.Request) bool { return true },
}

// GameManager is the interface the API layer needs from gamemanager.Manager.
type GameManager interface {
	CreateLobby(gameType string, hostId domain.PlayerId) (string, error)
	GetLobby(id string) (*lobby.Lobby, bool)
	GetMatch(id string) (*match.Match, bool)
}

type GameHandler struct {
	authService AuthService
	gameManager GameManager
}

type CreateLobbyRequest struct {
	GameType string `json:"game_type"`
}

type CreateLobbyResponse struct {
	LobbyId string `json:"lobby_id"`
}

func (h *GameHandler) CreateLobby(w http.ResponseWriter, r *http.Request) {
	user, ok := h.authService.UserFromRequest(r)
	if !ok {
		http.Error(w, "unauthorised", http.StatusUnauthorized)
		return
	}

	var req CreateLobbyRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.GameType == "" {
		http.Error(w, "game_type is required", http.StatusBadRequest)
		return
	}

	hostId := domain.PlayerId{UserId: user.UserId}
	lobbyId, err := h.gameManager.CreateLobby(req.GameType, hostId)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, CreateLobbyResponse{LobbyId: lobbyId})
}

func (h *GameHandler) LobbyWebSocket(w http.ResponseWriter, r *http.Request) {
	user, ok := h.authService.UserFromRequest(r)
	if !ok {
		http.Error(w, "unauthorised", http.StatusUnauthorized)
		return
	}

	l, ok := h.gameManager.GetLobby(r.PathValue("lobby_id"))
	if !ok {
		http.Error(w, "lobby not found", http.StatusNotFound)
		return
	}

	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("websocket upgrade failed", "err", err)
		return
	}
	defer func() { _ = conn.Close() }()

	playerId := domain.PlayerId{UserId: user.UserId}
	messages, subId := l.AddSubscriber(playerId)
	defer l.RemoveSubscriber(subId)

	go relayToWebSocket(conn, messages)

	inputChannel := l.GetInputChannel()
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var envelope struct {
			Action string `json:"action"`
		}
		if err := json.Unmarshal(data, &envelope); err != nil {
			continue
		}
		actionType := lobby.LobbyAction
		if envelope.Action == "start" {
			actionType = lobby.StartAction
		}
		select {
		case inputChannel <- lobby.GameAction{
			ActionType:    actionType,
			UserId:        playerId,
			ActionPayload: data,
		}:
		default:
		}
	}
}

func (h *GameHandler) MatchWebSocket(w http.ResponseWriter, r *http.Request) {
	user, ok := h.authService.UserFromRequest(r)
	if !ok {
		http.Error(w, "unauthorised", http.StatusUnauthorized)
		return
	}

	m, ok := h.gameManager.GetMatch(r.PathValue("match_id"))
	if !ok {
		http.Error(w, "match not found", http.StatusNotFound)
		return
	}

	conn, err := wsUpgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("websocket upgrade failed", "err", err)
		return
	}
	defer func() { _ = conn.Close() }()

	playerId := domain.PlayerId{UserId: user.UserId}
	messages, subId := m.AddSubscriber(playerId)
	defer m.RemoveSubscriber(subId)

	go relayToWebSocket(conn, messages)

	inputChannel := m.GetInputChannel()
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		select {
		case inputChannel <- match.MatchAction{
			ActionType:    match.MoveAction,
			UserId:        playerId,
			ActionPayload: data,
		}:
		default:
		}
	}
}

// relayToWebSocket reads from messages and writes each to conn until the
// channel is closed, then closes the connection so the read loop unblocks.
func relayToWebSocket(conn *websocket.Conn, messages <-chan json.RawMessage) {
	for msg := range messages {
		if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			return
		}
	}
	_ = conn.Close()
}
