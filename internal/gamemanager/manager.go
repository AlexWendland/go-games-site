// Package gamemanager maintains the in-memory registry of active lobbies and
// matches. It is the single place that wires together the game factory, the
// lobby lifecycle, and the match lifecycle.
package gamemanager

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/google/uuid"

	"github.com/AlexWendland/go-games-site/internal/domain"
	"github.com/AlexWendland/go-games-site/internal/game"
	"github.com/AlexWendland/go-games-site/internal/lobby"
	"github.com/AlexWendland/go-games-site/internal/match"
)

// Manager holds the live lobby and match registries for the application.
type Manager struct {
	ctx       context.Context
	gameStart GameStartService
	lobbies   map[string]*lobby.Lobby
	matches   map[string]*match.Match
	mu        sync.RWMutex
}

func NewManager(ctx context.Context, gameStart GameStartService) *Manager {
	return &Manager{
		ctx:       ctx,
		gameStart: gameStart,
		lobbies:   make(map[string]*lobby.Lobby),
		matches:   make(map[string]*match.Match),
	}
}

// CreateLobby creates a lobby for the given game type, starts its Serve loop,
// and registers it. Returns the game ID, which is reused as the match ID when
// the game starts so a single URL covers the full game lifecycle.
func (m *Manager) CreateLobby(gameType string, hostId domain.PlayerId) (string, error) {
	factory, ok := game.Registry[gameType]
	if !ok {
		return "", fmt.Errorf("unknown game type: %s", gameType)
	}

	gameId := uuid.New().String()
	settings := factory.NewSettings()
	onStart := m.buildOnStartFunc(factory, gameId, gameType, hostId)

	l := lobby.CreateLobby(gameId, gameType, hostId, settings, onStart)
	m.mu.Lock()
	m.lobbies[gameId] = l
	m.mu.Unlock()

	go l.Serve(m.ctx, func() {
		m.mu.Lock()
		delete(m.lobbies, gameId)
		m.mu.Unlock()
	})
	return gameId, nil
}

func (m *Manager) GetLobby(id string) (*lobby.Lobby, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	l, ok := m.lobbies[id]
	return l, ok
}

func (m *Manager) GetMatch(id string) (*match.Match, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	match, ok := m.matches[id]
	return match, ok
}

// GetLobbyInfo returns the game type for an active in-memory lobby, used by
// the game API to serve a "lobby" status before the game starts.
func (m *Manager) GetLobbyInfo(id string) (gameType string, found bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	l, ok := m.lobbies[id]
	if !ok {
		return "", false
	}
	return l.GameType(), true
}

func (m *Manager) buildOnStartFunc(factory game.Factory, gameId string, gameType string, hostId domain.PlayerId) lobby.OnStartFunc {
	return func(positions map[domain.PlayerPositionNumber]domain.PlayerId, settings json.RawMessage) (string, error) {
		gameInstance, err := factory.NewGame(settings)
		if err != nil {
			return "", fmt.Errorf("creating game: %w", err)
		}

		dbService, err := m.gameStart.StartGame(m.ctx, gameId, gameType, hostId, positions, settings)
		if err != nil {
			return "", fmt.Errorf("persisting game start: %w", err)
		}

		matchInstance, err := match.CreateMatch(m.ctx, gameInstance, gameId, positions, dbService)
		if err != nil {
			return "", fmt.Errorf("creating match: %w", err)
		}

		m.mu.Lock()
		m.matches[gameId] = matchInstance
		m.mu.Unlock()

		go matchInstance.Serve(m.ctx, func() {
			m.mu.Lock()
			delete(m.matches, gameId)
			m.mu.Unlock()
		})
		return gameId, nil
	}
}
