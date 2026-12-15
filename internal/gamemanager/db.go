package gamemanager

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/AlexWendland/go-games-site/internal/db"
	"github.com/AlexWendland/go-games-site/internal/domain"
	"github.com/AlexWendland/go-games-site/internal/match"
)

// GameStartService creates the persistent game record and player positions when a
// lobby transitions to a match, and returns a MatchDbService bound to that game.
type GameStartService interface {
	StartGame(
		ctx context.Context,
		gameID string,
		gameType string,
		host domain.PlayerId,
		positions map[domain.PlayerPositionNumber]domain.PlayerId,
		settings json.RawMessage,
	) (match.MatchDbService, error)
}

// NoOpGameStart returns a GameStartService that does nothing — for use in tests.
func NoOpGameStart() GameStartService { return noOpGameStart{} }

// noOpGameStart satisfies GameStartService without touching any database.
type noOpGameStart struct{}

func (noOpGameStart) StartGame(
	_ context.Context,
	_ string,
	_ string,
	_ domain.PlayerId,
	_ map[domain.PlayerPositionNumber]domain.PlayerId,
	_ json.RawMessage,
) (match.MatchDbService, error) {
	return noOpMatchDB{}, nil
}

// noOpMatchDB satisfies match.MatchDbService without touching any database.
type noOpMatchDB struct{}

func (noOpMatchDB) SaveGameAction(_ context.Context, _ match.GameActionRecord) error { return nil }
func (noOpMatchDB) GetCurrentEventCount(_ context.Context) (int, error)              { return 0, nil }

// sqlcGameStart creates a game row and position rows in the database, then
// returns a matchDB bound to that game's row ID.
type sqlcGameStart struct {
	database *db.DB
}

// NewSQLCGameStart returns a GameStartService backed by a real database.
func NewSQLCGameStart(database *db.DB) GameStartService {
	return &sqlcGameStart{database: database}
}

func (s *sqlcGameStart) StartGame(
	ctx context.Context,
	gameID string,
	gameType string,
	host domain.PlayerId,
	positions map[domain.PlayerPositionNumber]domain.PlayerId,
	settings json.RawMessage,
) (match.MatchDbService, error) {
	var gameRowID int64
	if err := s.database.WithTx(ctx, func(q *db.Queries) error {
		hostRow, err := q.GetUserByUserID(ctx, host.UserId)
		if err != nil {
			return fmt.Errorf("look up host user: %w", err)
		}

		now := time.Now()
		game, err := q.CreateGame(ctx, db.CreateGameParams{
			GameID:    gameID,
			GameType:  gameType,
			CreatedBy: hostRow.ID,
			CreatedAt: now,
			UpdatedAt: now,
			Settings:  settings,
		})
		if err != nil {
			return fmt.Errorf("create game: %w", err)
		}
		gameRowID = game.ID

		for position, player := range positions {
			userRow, err := q.GetUserByUserID(ctx, player.UserId)
			if err != nil {
				return fmt.Errorf("look up player %d: %w", position, err)
			}
			if err := q.InsertPosition(ctx, db.InsertPositionParams{
				GameID:   gameRowID,
				UserID:   userRow.ID,
				Position: int64(position),
			}); err != nil {
				return fmt.Errorf("insert position %d: %w", position, err)
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}

	return &matchDB{database: s.database, gameRowID: gameRowID}, nil
}

// matchDB implements match.MatchDbService for a specific game row.
type matchDB struct {
	database  *db.DB
	gameRowID int64
}

func (m *matchDB) SaveGameAction(ctx context.Context, record match.GameActionRecord) error {
	var position *int64
	if record.Position != nil {
		p := int64(*record.Position)
		position = &p
	}
	payload := record.Payload
	if payload == nil {
		payload = json.RawMessage("null")
	}
	return m.database.WithTx(ctx, func(q *db.Queries) error {
		if err := q.InsertGameEvent(ctx, db.InsertGameEventParams{
			GameID:         m.gameRowID,
			Position:       position,
			SequenceNumber: int64(record.SequenceNumber),
			Payload:        payload,
			NewState:       record.NewState,
			GameStatus:     record.GameStatus,
			CreatedAt:      record.CreatedAt,
		}); err != nil {
			return fmt.Errorf("insert game event: %w", err)
		}
		if record.GameStatus == domain.FinishedGameStatus {
			result, err := q.FinishGame(ctx, db.FinishGameParams{
				FinishedAt: &record.CreatedAt,
				UpdatedAt:  record.CreatedAt,
				ID:         m.gameRowID,
			})
			if err != nil {
				return fmt.Errorf("finish game: %w", err)
			}
			rows, err := result.RowsAffected()
			if err != nil {
				return fmt.Errorf("finish game rows affected: %w", err)
			}
			if rows == 0 {
				return fmt.Errorf("finish game: game is not in open state")
			}
		}
		return nil
	})
}

func (m *matchDB) GetCurrentEventCount(ctx context.Context) (int, error) {
	count, err := m.database.GetGameEventCount(ctx, m.gameRowID)
	if err != nil {
		return 0, fmt.Errorf("get event count: %w", err)
	}
	return int(count), nil
}
