package gamemanager

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/AlexWendland/go-games-site/internal/domain"
	"github.com/AlexWendland/go-games-site/internal/game"
	"github.com/AlexWendland/go-games-site/internal/match"
)

func TestManager_CreateLobby_validGameType(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	manager := NewManager(ctx, NoOpGameStart())

	lobbyId, err := manager.CreateLobby("tictactoe", domain.PlayerId{UserId: "host"})

	if err != nil {
		t.Fatalf("CreateLobby() error = %v", err)
	}
	if lobbyId == "" {
		t.Error("CreateLobby() returned empty lobby ID")
	}
	lobbyInstance, ok := manager.GetLobby(lobbyId)
	if !ok {
		t.Error("GetLobby() = false after CreateLobby")
	}
	if lobbyInstance == nil {
		t.Error("GetLobby() returned nil lobby")
	}
}

func TestManager_CreateLobby_unknownGameType(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	manager := NewManager(ctx, NoOpGameStart())

	_, err := manager.CreateLobby("chess", domain.PlayerId{UserId: "host"})

	if err == nil {
		t.Error("CreateLobby() expected error for unknown game type, got nil")
	}
}

func TestManager_GetLobby_notFound(t *testing.T) {
	manager := NewManager(context.Background(), NoOpGameStart())

	_, ok := manager.GetLobby("nonexistent")

	if ok {
		t.Error("GetLobby() = true for nonexistent lobby, want false")
	}
}

func TestManager_GetMatch_notFound(t *testing.T) {
	manager := NewManager(context.Background(), NoOpGameStart())

	_, ok := manager.GetMatch("nonexistent")

	if ok {
		t.Error("GetMatch() = true for nonexistent match, want false")
	}
}

func TestManager_lobbyRemovedAfterContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	manager := NewManager(ctx, NoOpGameStart())

	lobbyId, err := manager.CreateLobby("tictactoe", domain.PlayerId{UserId: "host"})
	if err != nil {
		t.Fatalf("CreateLobby() error = %v", err)
	}

	cancel()

	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if _, ok := manager.GetLobby(lobbyId); !ok {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Error("lobby not removed from registry within 1 second of context cancel")
}

func TestManager_buildOnStartFunc_createsMatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	manager := NewManager(ctx, NoOpGameStart())

	factory := game.Registry["tictactoe"]
	host := domain.PlayerId{UserId: "host"}
	onStart := manager.buildOnStartFunc(factory, "game-abc", "tictactoe", host)

	positions := map[domain.PlayerPositionNumber]domain.PlayerId{
		0: host,
		1: {UserId: "guest"},
	}
	matchId, err := onStart(positions, json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("onStart() error = %v", err)
	}
	if matchId == "" {
		t.Error("onStart() returned empty match ID")
	}
	if _, ok := manager.GetMatch(matchId); !ok {
		t.Error("match not registered after onStart()")
	}
}

func TestNoOpGameStart_returnsMatchService(t *testing.T) {
	ctx := context.Background()
	svc := NoOpGameStart()
	matchSvc, err := svc.StartGame(ctx, "id", "tictactoe", domain.PlayerId{UserId: "host"},
		map[domain.PlayerPositionNumber]domain.PlayerId{0: {UserId: "host"}},
		json.RawMessage(`{}`),
	)
	if err != nil {
		t.Fatalf("StartGame() error = %v", err)
	}
	if err := matchSvc.SaveGameAction(ctx, noOpActionRecord()); err != nil {
		t.Fatalf("SaveGameAction() error = %v", err)
	}
}

func noOpActionRecord() match.GameActionRecord {
	return match.GameActionRecord{
		SequenceNumber: 0,
		Payload:        json.RawMessage(`{}`),
		NewState:       json.RawMessage(`{}`),
		GameStatus:     "open",
		CreatedAt:      time.Now(),
	}
}
