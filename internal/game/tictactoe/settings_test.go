package tictactoe

import (
	"encoding/json"
	"testing"
)

func TestNewSettings_defaults(t *testing.T) {
	s := NewSettings()

	var got settingsData
	if err := json.Unmarshal(s.GetSettings(), &got); err != nil {
		t.Fatalf("GetSettings returned invalid JSON: %v", err)
	}
	if got.TimePerMove != defaultTimePerMove {
		t.Errorf("TimePerMove = %d, want %d", got.TimePerMove, defaultTimePerMove)
	}
	if got.StartingPlayer != defaultStartingPlayer {
		t.Errorf("StartingPlayer = %s, want %s", got.StartingPlayer, defaultStartingPlayer)
	}
}

func TestSettings_GetMaxPlayers(t *testing.T) {
	s := NewSettings()
	if s.GetMaxPlayers() != 2 {
		t.Errorf("GetMaxPlayers() = %d, want 2", s.GetMaxPlayers())
	}
}

func TestSettings_ValidateSettings(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid x start at mid time", `{"time_per_move":30,"starting_player":"x"}`, false},
		{"valid o start at max time", `{"time_per_move":90,"starting_player":"o"}`, false},
		{"valid random start at min time", `{"time_per_move":1,"starting_player":"random"}`, false},
		{"time_per_move too low", `{"time_per_move":0,"starting_player":"x"}`, true},
		{"time_per_move too high", `{"time_per_move":91,"starting_player":"x"}`, true},
		{"invalid starting_player", `{"time_per_move":30,"starting_player":"z"}`, true},
		{"invalid JSON", `not json`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewSettings()

			err := s.ValidateSettings(json.RawMessage(tt.input))

			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateSettings() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestSettings_ApplyThenGet(t *testing.T) {
	s := NewSettings()
	input := json.RawMessage(`{"time_per_move":60,"starting_player":"o"}`)

	s.ApplySettings(input)

	var got settingsData
	if err := json.Unmarshal(s.GetSettings(), &got); err != nil {
		t.Fatalf("GetSettings returned invalid JSON: %v", err)
	}
	if got.TimePerMove != 60 {
		t.Errorf("TimePerMove = %d, want 60", got.TimePerMove)
	}
	if got.StartingPlayer != "o" {
		t.Errorf("StartingPlayer = %s, want o", got.StartingPlayer)
	}
}
