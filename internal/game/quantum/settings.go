package quantum

import (
	"encoding/json"
	"fmt"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

const (
	minPlayers     = 3
	maxPlayers     = 6
	defaultPlayers = 4
)

type settingsData struct {
	MaxPlayers   int `json:"max_players"`
	MaxHintLevel int `json:"max_hint_level"`
}

// Settings implements lobby.GameSettings for Quantum Go Fish.
type Settings struct {
	current settingsData
}

func NewSettings() *Settings {
	return &Settings{current: settingsData{MaxPlayers: defaultPlayers, MaxHintLevel: hintFull}}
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
	if p.MaxHintLevel < hintNone || p.MaxHintLevel > hintFull {
		return fmt.Errorf("max_hint_level must be 0 (none), 1 (track) or 2 (full)")
	}
	return nil
}

func (s *Settings) ApplySettings(proposed json.RawMessage) {
	if err := s.ValidateSettings(proposed); err != nil {
		return
	}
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
