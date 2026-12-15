package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/AlexWendland/go-games-site/internal/config"
	"github.com/AlexWendland/go-games-site/internal/db"
	"github.com/AlexWendland/go-games-site/internal/domain"
	"github.com/AlexWendland/go-games-site/internal/gamemanager"
	"github.com/AlexWendland/go-games-site/internal/match"
)

func createUserParams(userID string) db.CreateUserParams {
	return db.CreateUserParams{
		UserID:      userID,
		DisplayName: userID,
		CreatedAt:   time.Now(),
		IsActive:    true,
	}
}

// seedUsers creates "host" and "guest" users and returns a GameStartService.
func seedUsers(t *testing.T, ctx context.Context, database *db.DB) gamemanager.GameStartService {
	t.Helper()
	for _, id := range []string{"host", "guest"} {
		if _, err := database.CreateUser(ctx, createUserParams(id)); err != nil {
			t.Fatalf("create user %q: %v", id, err)
		}
	}
	return gamemanager.NewSQLCGameStart(database)
}

var testPositions = map[domain.PlayerPositionNumber]domain.PlayerId{
	0: {UserId: "host"},
	1: {UserId: "guest"},
}

// gameHistoryQuerierStub implements GameHistoryQuerier for unit tests that need
// to control individual query outcomes (e.g. to exercise mid-operation errors).
type gameHistoryQuerierStub struct {
	getGameByGameID          func(ctx context.Context, gameID string) (db.Game, error)
	getPlayersByGameRowID    func(ctx context.Context, gameID int64) ([]db.GetPlayersByGameRowIDRow, error)
	getGameEventsByGameRowID func(ctx context.Context, gameID int64) ([]db.GameEvent, error)
}

func (s gameHistoryQuerierStub) GetGameByGameID(ctx context.Context, gameID string) (db.Game, error) {
	return s.getGameByGameID(ctx, gameID)
}
func (s gameHistoryQuerierStub) GetPlayersByGameRowID(ctx context.Context, gameID int64) ([]db.GetPlayersByGameRowIDRow, error) {
	return s.getPlayersByGameRowID(ctx, gameID)
}
func (s gameHistoryQuerierStub) GetGameEventsByGameRowID(ctx context.Context, gameID int64) ([]db.GameEvent, error) {
	return s.getGameEventsByGameRowID(ctx, gameID)
}

func newStubServer(t *testing.T, querier GameHistoryQuerier) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(ApiHandler(&config.Config{}, makeTestAuth(), UserServiceStub{}, makeTestManager(t), querier))
	t.Cleanup(server.Close)
	return server
}

func TestGetGame_found(t *testing.T) {
	database := openTestDB(t)
	ctx := context.Background()
	gameStart := seedUsers(t, ctx, database)

	if _, err := gameStart.StartGame(ctx, "game-abc", "tictactoe", domain.PlayerId{UserId: "host"}, testPositions, json.RawMessage(`{}`)); err != nil {
		t.Fatalf("StartGame: %v", err)
	}

	server := newStubServer(t, database)

	resp, err := http.Get(server.URL + "/game/game-abc")
	if err != nil {
		t.Fatalf("GET /game/game-abc: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var body GameResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.GameId != "game-abc" {
		t.Errorf("GameId = %q, want %q", body.GameId, "game-abc")
	}
	if body.GameType != "tictactoe" {
		t.Errorf("GameType = %q, want %q", body.GameType, "tictactoe")
	}
	if body.Status != "open" {
		t.Errorf("Status = %q, want %q", body.Status, "open")
	}
	if len(body.Players) != 2 {
		t.Errorf("Players count = %d, want 2", len(body.Players))
	}
	if _, ok := body.Players["0"]; !ok {
		t.Error("Players[\"0\"] missing")
	}
	if _, ok := body.Players["1"]; !ok {
		t.Error("Players[\"1\"] missing")
	}
}

func TestGetGame_notFound(t *testing.T) {
	server := newStubServer(t, openTestDB(t))

	resp, err := http.Get(server.URL + "/game/no-such-game")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", resp.StatusCode)
	}
}

func TestGetGame_lobbyStatus(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	manager := gamemanager.NewManager(ctx, gamemanager.NoOpGameStart())
	gameId, err := manager.CreateLobby("tictactoe", domain.PlayerId{UserId: "host"})
	if err != nil {
		t.Fatalf("CreateLobby: %v", err)
	}

	server := httptest.NewServer(ApiHandler(&config.Config{}, makeTestAuth(), UserServiceStub{}, manager, openTestDB(t)))
	t.Cleanup(server.Close)

	resp, err := http.Get(server.URL + "/game/" + gameId)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var body GameResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.GameId != gameId {
		t.Errorf("GameId = %q, want %q", body.GameId, gameId)
	}
	if body.GameType != "tictactoe" {
		t.Errorf("GameType = %q, want %q", body.GameType, "tictactoe")
	}
	if body.Status != GameResponseStatusLobby {
		t.Errorf("Status = %q, want %q", body.Status, GameResponseStatusLobby)
	}
}

func TestGetGame_dbErrorOnLookup(t *testing.T) {
	querier := gameHistoryQuerierStub{
		getGameByGameID: func(_ context.Context, _ string) (db.Game, error) {
			return db.Game{}, fmt.Errorf("connection error")
		},
	}
	server := newStubServer(t, querier)

	resp, err := http.Get(server.URL + "/game/any-id")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", resp.StatusCode)
	}
}

func TestGetGame_dbErrorOnPlayers(t *testing.T) {
	querier := gameHistoryQuerierStub{
		getGameByGameID: func(_ context.Context, _ string) (db.Game, error) {
			return db.Game{GameID: "g", GameType: "tictactoe", Status: "open"}, nil
		},
		getPlayersByGameRowID: func(_ context.Context, _ int64) ([]db.GetPlayersByGameRowIDRow, error) {
			return nil, fmt.Errorf("connection error")
		},
	}
	server := newStubServer(t, querier)

	resp, err := http.Get(server.URL + "/game/g")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", resp.StatusCode)
	}
}

func TestGetGameHistory_finished(t *testing.T) {
	database := openTestDB(t)
	ctx := context.Background()
	gameStart := seedUsers(t, ctx, database)

	svc, err := gameStart.StartGame(ctx, "done-game", "tictactoe", domain.PlayerId{UserId: "host"}, testPositions, json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("StartGame: %v", err)
	}
	pos := domain.PlayerPositionNumber(0)
	if err := svc.SaveGameAction(ctx, match.GameActionRecord{
		Position:       &pos,
		SequenceNumber: 0,
		NewState:       json.RawMessage(`{"board":["X"]}`),
		GameStatus:     domain.FinishedGameStatus,
		CreatedAt:      time.Now(),
	}); err != nil {
		t.Fatalf("SaveGameAction: %v", err)
	}

	server := newStubServer(t, database)

	resp, err := http.Get(server.URL + "/game/done-game/history")
	if err != nil {
		t.Fatalf("GET /game/done-game/history: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var body GameHistoryResponse
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(body.Events) != 1 {
		t.Fatalf("Events count = %d, want 1", len(body.Events))
	}
	if body.Events[0].SequenceNumber != 0 {
		t.Errorf("SequenceNumber = %d, want 0", body.Events[0].SequenceNumber)
	}
	if body.Events[0].GameStatus != domain.FinishedGameStatus {
		t.Errorf("GameStatus = %q, want %q", body.Events[0].GameStatus, domain.FinishedGameStatus)
	}
}

func TestGetGameHistory_openGameReturns404(t *testing.T) {
	database := openTestDB(t)
	ctx := context.Background()
	gameStart := seedUsers(t, ctx, database)

	if _, err := gameStart.StartGame(ctx, "live-game", "tictactoe", domain.PlayerId{UserId: "host"}, testPositions, json.RawMessage(`{}`)); err != nil {
		t.Fatalf("StartGame: %v", err)
	}

	server := newStubServer(t, database)

	resp, err := http.Get(server.URL + "/game/live-game/history")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("status = %d, want 403", resp.StatusCode)
	}
}

func TestGetGameHistory_lobbyReturns403(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	manager := gamemanager.NewManager(ctx, gamemanager.NoOpGameStart())
	gameId, err := manager.CreateLobby("tictactoe", domain.PlayerId{UserId: "host"})
	if err != nil {
		t.Fatalf("CreateLobby: %v", err)
	}

	server := httptest.NewServer(ApiHandler(&config.Config{}, makeTestAuth(), UserServiceStub{}, manager, openTestDB(t)))
	t.Cleanup(server.Close)

	resp, err := http.Get(server.URL + "/game/" + gameId + "/history")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("status = %d, want 403", resp.StatusCode)
	}
}

func TestGetGameHistory_notFound(t *testing.T) {
	server := newStubServer(t, openTestDB(t))

	resp, err := http.Get(server.URL + "/game/no-such-game/history")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", resp.StatusCode)
	}
}

func TestGetGameHistory_dbErrorOnLookup(t *testing.T) {
	querier := gameHistoryQuerierStub{
		getGameByGameID: func(_ context.Context, _ string) (db.Game, error) {
			return db.Game{}, fmt.Errorf("connection error")
		},
	}
	server := newStubServer(t, querier)

	resp, err := http.Get(server.URL + "/game/any-id/history")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", resp.StatusCode)
	}
}

func TestGetGameHistory_dbErrorOnEvents(t *testing.T) {
	querier := gameHistoryQuerierStub{
		getGameByGameID: func(_ context.Context, _ string) (db.Game, error) {
			return db.Game{GameID: "g", GameType: "tictactoe", Status: domain.FinishedGameStatus}, nil
		},
		getGameEventsByGameRowID: func(_ context.Context, _ int64) ([]db.GameEvent, error) {
			return nil, fmt.Errorf("connection error")
		},
	}
	server := newStubServer(t, querier)

	resp, err := http.Get(server.URL + "/game/g/history")
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", resp.StatusCode)
	}
}
