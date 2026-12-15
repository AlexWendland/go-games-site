package ultimate

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

const (
	defaultTimeControl = "per_move"
	defaultTimePerMove = 30
	defaultTotalTime   = 300
	minTimePerMove     = 1
	maxTimePerMove     = 90
	minTotalTime       = 60
	maxTotalTime       = 600
)

type settingsData struct {
	TimeControl string `json:"time_control"` // "none" | "per_move" | "chess_clock"
	TimePerMove int    `json:"time_per_move"`
	TotalTime   int    `json:"total_time"`
}

// Settings implements lobby.GameSettings for Ultimate Tic Tac Toe.
type Settings struct {
	current settingsData
}

func NewSettings() *Settings {
	return &Settings{
		current: settingsData{
			TimeControl: defaultTimeControl,
			TimePerMove: defaultTimePerMove,
			TotalTime:   defaultTotalTime,
		},
	}
}

func (s *Settings) GetMaxPlayers() domain.PlayerPositionNumber { return 2 }

func (s *Settings) ValidateSettings(proposed json.RawMessage) error {
	var p settingsData
	if err := json.Unmarshal(proposed, &p); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	if p.TimeControl != "per_move" && p.TimeControl != "chess_clock" {
		return errors.New("time_control must be 'per_move' or 'chess_clock'")
	}
	if p.TimeControl == "per_move" && (p.TimePerMove < minTimePerMove || p.TimePerMove > maxTimePerMove) {
		return fmt.Errorf("time_per_move must be between %d and %d", minTimePerMove, maxTimePerMove)
	}
	if p.TimeControl == "chess_clock" && (p.TotalTime < minTotalTime || p.TotalTime > maxTotalTime) {
		return fmt.Errorf("total_time must be between %d and %d", minTotalTime, maxTotalTime)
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
