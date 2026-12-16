package topconnectfour

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

const (
	minPlayers     = 2
	maxPlayers     = 8
	minBoardSize   = 6
	maxBoardSize   = 10
	defaultPlayers = 2
	defaultBoard   = 8
)

type settingsData struct {
	MaxPlayers int    `json:"max_players"`
	BoardSize  int    `json:"board_size"`
	Gravity    string `json:"gravity"`
	Geometry   string `json:"geometry"`
}

// Settings implements lobby.GameSettings for Topological Connect Four.
type Settings struct {
	current settingsData
}

func NewSettings() *Settings {
	return &Settings{
		current: settingsData{
			MaxPlayers: defaultPlayers,
			BoardSize:  defaultBoard,
			Gravity:    "edge",
			Geometry:   "torus",
		},
	}
}

func (s *Settings) GetMaxPlayers() domain.PlayerPositionNumber {
	return domain.PlayerPositionNumber(s.current.MaxPlayers)
}

func (s *Settings) ValidateSettings(proposed json.RawMessage) error {
	var p settingsData
	if err := json.Unmarshal(proposed, &p); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	if p.MaxPlayers < minPlayers || p.MaxPlayers > maxPlayers {
		return fmt.Errorf("max_players must be between %d and %d", minPlayers, maxPlayers)
	}
	if p.BoardSize < minBoardSize || p.BoardSize > maxBoardSize {
		return fmt.Errorf("board_size must be between %d and %d", minBoardSize, maxBoardSize)
	}
	if _, ok := gravityFuncs[p.Gravity]; !ok {
		return errors.New("gravity must be 'none', 'bottom', or 'edge'")
	}
	if _, ok := geometryFuncs[p.Geometry]; !ok {
		return errors.New("geometry must be one of: no_geometry, torus, band, mobius, klein, rp2, sphere")
	}
	return nil
}

func (s *Settings) ApplySettings(proposed json.RawMessage) {
	var p settingsData
	if err := json.Unmarshal(proposed, &p); err != nil {
		return
	}
	s.current = p
}

func (s *Settings) GetSettings() json.RawMessage {
	data, _ := json.Marshal(s.current)
	return data
}
