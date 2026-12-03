package gamemanager

import (
	"context"
	"testing"
	"time"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

func TestManager_CreateLobby_validGameType(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	manager := NewManager(ctx)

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
	manager := NewManager(ctx)

	_, err := manager.CreateLobby("chess", domain.PlayerId{UserId: "host"})

	if err == nil {
		t.Error("CreateLobby() expected error for unknown game type, got nil")
	}
}

func TestManager_GetLobby_notFound(t *testing.T) {
	manager := NewManager(context.Background())

	_, ok := manager.GetLobby("nonexistent")

	if ok {
		t.Error("GetLobby() = true for nonexistent lobby, want false")
	}
}

func TestManager_GetMatch_notFound(t *testing.T) {
	manager := NewManager(context.Background())

	_, ok := manager.GetMatch("nonexistent")

	if ok {
		t.Error("GetMatch() = true for nonexistent match, want false")
	}
}

func TestManager_lobbyRemovedAfterContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	manager := NewManager(ctx)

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
