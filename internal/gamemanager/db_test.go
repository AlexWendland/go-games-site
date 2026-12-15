package gamemanager_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/AlexWendland/go-games-site/internal/db"
	"github.com/AlexWendland/go-games-site/internal/db/migrations"
	"github.com/AlexWendland/go-games-site/internal/domain"
	"github.com/AlexWendland/go-games-site/internal/gamemanager"
	"github.com/AlexWendland/go-games-site/internal/match"
)

func openTestDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(":memory:", migrations.FS)
	if err != nil {
		t.Fatalf("open test DB: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func createTestUser(t *testing.T, ctx context.Context, d *db.DB, userID string) {
	t.Helper()
	_, err := d.CreateUser(ctx, db.CreateUserParams{
		UserID:      userID,
		DisplayName: userID,
		CreatedAt:   time.Now(),
		IsActive:    true,
	})
	if err != nil {
		t.Fatalf("create user %q: %v", userID, err)
	}
}

func startTestGame(t *testing.T, ctx context.Context, d *db.DB) match.MatchDbService {
	t.Helper()
	createTestUser(t, ctx, d, "host")
	createTestUser(t, ctx, d, "guest")

	svc := gamemanager.NewSQLCGameStart(d)
	positions := map[domain.PlayerPositionNumber]domain.PlayerId{
		0: {UserId: "host"},
		1: {UserId: "guest"},
	}
	matchDB, err := svc.StartGame(ctx, "game-uuid", "tictactoe", domain.PlayerId{UserId: "host"}, positions, json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("StartGame: %v", err)
	}
	return matchDB
}

func TestStartGame_createsGameRow(t *testing.T) {
	ctx := context.Background()
	d := openTestDB(t)
	startTestGame(t, ctx, d)

	game, err := d.GetGameByGameID(ctx, "game-uuid")
	if err != nil {
		t.Fatalf("GetGameByGameID: %v", err)
	}
	if game.GameType != "tictactoe" {
		t.Errorf("GameType = %q, want %q", game.GameType, "tictactoe")
	}
	if game.Status != "open" {
		t.Errorf("Status = %q, want %q", game.Status, "open")
	}
}

func TestStartGame_unknownHostFails(t *testing.T) {
	ctx := context.Background()
	d := openTestDB(t)

	svc := gamemanager.NewSQLCGameStart(d)
	positions := map[domain.PlayerPositionNumber]domain.PlayerId{0: {UserId: "nobody"}}
	_, err := svc.StartGame(ctx, "game-uuid", "tictactoe", domain.PlayerId{UserId: "nobody"}, positions, nil)
	if err == nil {
		t.Error("expected error when host does not exist in DB")
	}
}

func TestStartGame_rollsBackOnUnknownPlayer(t *testing.T) {
	ctx := context.Background()
	d := openTestDB(t)
	createTestUser(t, ctx, d, "host")

	svc := gamemanager.NewSQLCGameStart(d)
	positions := map[domain.PlayerPositionNumber]domain.PlayerId{
		0: {UserId: "host"},
		1: {UserId: "nobody"}, // does not exist
	}
	_, err := svc.StartGame(ctx, "game-uuid", "tictactoe", domain.PlayerId{UserId: "host"}, positions, nil)
	if err == nil {
		t.Error("expected error when a player does not exist in DB")
	}

	// The game row should not have been committed.
	_, err = d.GetGameByGameID(ctx, "game-uuid")
	if err == nil {
		t.Error("game row should not exist after a rolled-back StartGame")
	}
}

func TestMatchDB_getEventCount_initiallyZero(t *testing.T) {
	ctx := context.Background()
	d := openTestDB(t)
	matchSvc := startTestGame(t, ctx, d)

	count, err := matchSvc.GetCurrentEventCount(ctx)
	if err != nil {
		t.Fatalf("GetCurrentEventCount: %v", err)
	}
	if count != 0 {
		t.Errorf("event count = %d, want 0", count)
	}
}

func TestMatchDB_saveGameAction_insertsEvent(t *testing.T) {
	ctx := context.Background()
	d := openTestDB(t)
	matchSvc := startTestGame(t, ctx, d)

	pos := domain.PlayerPositionNumber(0)
	err := matchSvc.SaveGameAction(ctx, match.GameActionRecord{
		Position:       &pos,
		SequenceNumber: 0,
		Payload:        json.RawMessage(`{"position":4}`),
		NewState:       json.RawMessage(`{}`),
		GameStatus:     domain.OpenGameStatus,
		CreatedAt:      time.Now(),
	})
	if err != nil {
		t.Fatalf("SaveGameAction: %v", err)
	}

	count, err := matchSvc.GetCurrentEventCount(ctx)
	if err != nil {
		t.Fatalf("GetCurrentEventCount: %v", err)
	}
	if count != 1 {
		t.Errorf("event count = %d, want 1", count)
	}
}

func TestMatchDB_saveGameAction_finishesGame(t *testing.T) {
	ctx := context.Background()
	d := openTestDB(t)
	matchSvc := startTestGame(t, ctx, d)

	err := matchSvc.SaveGameAction(ctx, match.GameActionRecord{
		Position:       nil,
		SequenceNumber: 0,
		Payload:        json.RawMessage(`{}`),
		NewState:       json.RawMessage(`{}`),
		GameStatus:     domain.FinishedGameStatus,
		CreatedAt:      time.Now(),
	})
	if err != nil {
		t.Fatalf("SaveGameAction: %v", err)
	}

	game, err := d.GetGameByGameID(ctx, "game-uuid")
	if err != nil {
		t.Fatalf("GetGameByGameID: %v", err)
	}
	if game.Status != "finished" {
		t.Errorf("game status = %q, want %q", game.Status, "finished")
	}
	if game.FinishedAt == nil {
		t.Error("finished_at should be set after game finishes")
	}
}

func TestMatchDB_saveGameAction_errorOnAlreadyFinished(t *testing.T) {
	// Verifies that saving a finishing action on an already-finished game fails
	// (FinishGame returns 0 rows affected because of the AND status='open' guard),
	// and that the event insert is also rolled back by the transaction.
	ctx := context.Background()
	d := openTestDB(t)
	matchSvc := startTestGame(t, ctx, d)

	finishRecord := match.GameActionRecord{
		SequenceNumber: 0,
		Payload:        json.RawMessage(`{}`),
		NewState:       json.RawMessage(`{}`),
		GameStatus:     domain.FinishedGameStatus,
		CreatedAt:      time.Now(),
	}
	if err := matchSvc.SaveGameAction(ctx, finishRecord); err != nil {
		t.Fatalf("first SaveGameAction: %v", err)
	}

	// A second finish save (new sequence number, same finished status) must fail
	// because the game is now 'finished' — FinishGame finds 0 rows.
	finishRecord.SequenceNumber = 1
	if err := matchSvc.SaveGameAction(ctx, finishRecord); err == nil {
		t.Error("expected error when finishing an already-finished game")
	}

	// Only the first event should have been committed.
	count, err := matchSvc.GetCurrentEventCount(ctx)
	if err != nil {
		t.Fatalf("GetCurrentEventCount: %v", err)
	}
	if count != 1 {
		t.Errorf("event count = %d, want 1 (second save should have been rolled back)", count)
	}
}

func TestMatchDB_saveGameAction_rollsBackEventOnInsertFailure(t *testing.T) {
	// Verifies that when InsertGameEvent fails (duplicate sequence number), the
	// whole transaction is rolled back and no event is committed. This covers the
	// insert-fails direction of transaction atomicity; the FinishGame-fails direction
	// cannot be forced without schema changes because FinishGame is now guarded by
	// AND status = 'open' (a second call returns a "not in open state" error which
	// is caught by the WithTx rollback).
	ctx := context.Background()
	d := openTestDB(t)
	matchSvc := startTestGame(t, ctx, d)

	record := match.GameActionRecord{
		SequenceNumber: 0,
		Payload:        json.RawMessage(`{}`),
		NewState:       json.RawMessage(`{}`),
		GameStatus:     domain.OpenGameStatus,
		CreatedAt:      time.Now(),
	}
	if err := matchSvc.SaveGameAction(ctx, record); err != nil {
		t.Fatalf("first SaveGameAction: %v", err)
	}

	// Duplicate sequence number violates the UNIQUE index — InsertGameEvent fails.
	err := matchSvc.SaveGameAction(ctx, record)
	if err == nil {
		t.Error("expected error on duplicate sequence number")
	}

	// Only the first event should be in the DB.
	count, err := matchSvc.GetCurrentEventCount(ctx)
	if err != nil {
		t.Fatalf("GetCurrentEventCount: %v", err)
	}
	if count != 1 {
		t.Errorf("event count = %d, want 1 (second save should have been rolled back)", count)
	}
}
