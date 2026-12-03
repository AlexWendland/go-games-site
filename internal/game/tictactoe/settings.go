package tictactoe

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

const (
	minTimePerMove        = 1
	maxTimePerMove        = 90
	defaultTimePerMove    = 30
	defaultStartingPlayer = "x"
)

type settingsData struct {
	TimePerMove    int    `json:"time_per_move"`
	StartingPlayer string `json:"starting_player"`
}

// Settings implements lobby.GameSettings for TicTacToe.
type Settings struct {
	current settingsData
}

func NewSettings() *Settings {
	return &Settings{
		current: settingsData{
			TimePerMove:    defaultTimePerMove,
			StartingPlayer: defaultStartingPlayer,
		},
	}
}

func (s *Settings) GetMaxPlayers() domain.PlayerPositionNumber {
	return 2
}

func (s *Settings) ValidateSettings(proposed json.RawMessage) error {
	var p settingsData
	if err := json.Unmarshal(proposed, &p); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	if p.TimePerMove < minTimePerMove || p.TimePerMove > maxTimePerMove {
		return fmt.Errorf("time_per_move must be between %d and %d", minTimePerMove, maxTimePerMove)
	}
	if p.StartingPlayer != "x" && p.StartingPlayer != "o" && p.StartingPlayer != "random" {
		return errors.New("starting_player must be 'x', 'o', or 'random'")
	}
	return nil
}

func (s *Settings) ApplySettings(proposed json.RawMessage) {
	var p settingsData
	_ = json.Unmarshal(proposed, &p)
	s.current = p
}

func (s *Settings) GetSettings() json.RawMessage {
	data, _ := json.Marshal(s.current)
	return data
}
