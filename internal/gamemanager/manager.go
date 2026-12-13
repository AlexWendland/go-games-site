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
	ctx     context.Context
	lobbies map[string]*lobby.Lobby
	matches map[string]*match.Match
	mu      sync.RWMutex
}

func NewManager(ctx context.Context) *Manager {
	return &Manager{
		ctx:     ctx,
		lobbies: make(map[string]*lobby.Lobby),
		matches: make(map[string]*match.Match),
	}
}

// CreateLobby creates a lobby for the given game type, starts its Serve loop,
// and registers it. Returns the lobby ID.
func (m *Manager) CreateLobby(gameType string, hostId domain.PlayerId) (string, error) {
	factory, ok := game.Registry[gameType]
	if !ok {
		return "", fmt.Errorf("unknown game type: %s", gameType)
	}

	lobbyId := uuid.New().String()
	settings := factory.NewSettings()
	onStart := m.buildOnStartFunc(factory)

	l := lobby.CreateLobby(lobbyId, hostId, settings, onStart)
	m.mu.Lock()
	m.lobbies[lobbyId] = l
	m.mu.Unlock()

	go l.Serve(m.ctx, func() {
		m.mu.Lock()
		delete(m.lobbies, lobbyId)
		m.mu.Unlock()
	})
	return lobbyId, nil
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

func (m *Manager) buildOnStartFunc(factory game.Factory) lobby.OnStartFunc {
	return func(positions map[domain.PlayerPositionNumber]domain.PlayerId, settings json.RawMessage) (string, error) {
		gameInstance, err := factory.NewGame(settings)
		if err != nil {
			return "", fmt.Errorf("creating game: %w", err)
		}

		matchId := uuid.New().String()
		// TODO: replace noOpMatchDb with a real implementation once the SQL
		// queries for SaveGameAction and GetCurrentEventCount are written.
		matchInstance, err := match.CreateMatch(m.ctx, gameInstance, matchId, positions, noOpMatchDb{})
		if err != nil {
			return "", fmt.Errorf("creating match: %w", err)
		}

		m.mu.Lock()
		m.matches[matchId] = matchInstance
		m.mu.Unlock()

		go matchInstance.Serve(m.ctx, func() {
			m.mu.Lock()
			delete(m.matches, matchId)
			m.mu.Unlock()
		})
		return matchId, nil
	}
}

// noOpMatchDb satisfies match.MatchDbService while persistence is not yet wired up.
type noOpMatchDb struct{}

func (noOpMatchDb) SaveGameAction(_ context.Context, _ string, _ match.GameActionRecord) error {
	return nil
}

func (noOpMatchDb) GetCurrentEventCount(_ context.Context, _ string) (int, error) {
	return 0, nil
}
