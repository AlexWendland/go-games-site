package wizard

import (
	"encoding/json"
	"fmt"
	"testing"
)

func TestValidateSettingsPartialUpdates(t *testing.T) {
	tests := []struct {
		name     string
		proposed string
		wantErr  bool
	}{
		{name: "a single house rule", proposed: `{"hidden_first_round": false}`, wantErr: false},
		{name: "player count in range", proposed: `{"max_players": 6}`, wantErr: false},
		{name: "player count out of range", proposed: `{"max_players": 7}`, wantErr: true},
		{name: "invalid JSON", proposed: `{`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			settings := NewSettings()

			err := settings.ValidateSettings(json.RawMessage(tc.proposed))

			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateSettings(%s) error = %v, wantErr %v", tc.proposed, err, tc.wantErr)
			}
		})
	}
}

func TestTimePerMoveSetting(t *testing.T) {
	tests := []struct {
		name     string
		proposed string
		wantErr  bool
	}{
		{name: "shortest allowed", proposed: `{"time_per_move": 15}`, wantErr: false},
		{name: "longest allowed", proposed: `{"time_per_move": 120}`, wantErr: false},
		{name: "too short", proposed: `{"time_per_move": 14}`, wantErr: true},
		{name: "too long", proposed: `{"time_per_move": 121}`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			settings := NewSettings()

			err := settings.ValidateSettings(json.RawMessage(tc.proposed))

			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateSettings(%s) error = %v, wantErr %v", tc.proposed, err, tc.wantErr)
			}
		})
	}
}

func TestNewGameTimePerMove(t *testing.T) {
	tests := []struct {
		name     string
		settings string
		wantErr  bool
		wantTime int
	}{
		{name: "missing uses the default", settings: `{"max_players": 3}`, wantTime: defaultTimePerMove},
		{name: "in range is used", settings: `{"max_players": 3, "time_per_move": 15}`, wantTime: 15},
		{name: "zero is rejected", settings: `{"max_players": 3, "time_per_move": 0}`, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			game, err := NewGame(json.RawMessage(tc.settings))

			if (err != nil) != tc.wantErr {
				t.Fatalf("NewGame(%s) error = %v, wantErr %v", tc.settings, err, tc.wantErr)
			}
			if err == nil && game.timePerMove != tc.wantTime {
				t.Errorf("timePerMove = %d, want %d", game.timePerMove, tc.wantTime)
			}
		})
	}
}

func TestValidateSettingsPlayerCount(t *testing.T) {
	tests := []struct {
		name    string
		players int
		wantErr bool
	}{
		{name: "fewest players", players: 3, wantErr: false},
		{name: "most players", players: 6, wantErr: false},
		{name: "too few", players: 2, wantErr: true},
		{name: "too many", players: 7, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			settings := NewSettings()

			err := settings.ValidateSettings(json.RawMessage(fmt.Sprintf(`{"max_players": %d}`, tc.players)))

			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateSettings error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestApplySettingsPlayerCount(t *testing.T) {
	tests := []struct {
		name     string
		proposed string
		want     int
	}{
		{name: "valid count is applied", proposed: `{"max_players": 5}`, want: 5},
		{name: "invalid count is ignored", proposed: `{"max_players": 0}`, want: defaultPlayers},
		{name: "empty update keeps the current count", proposed: `{}`, want: defaultPlayers},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			settings := NewSettings()

			settings.ApplySettings(json.RawMessage(tc.proposed))

			if got := int(settings.GetMaxPlayers()); got != tc.want {
				t.Errorf("GetMaxPlayers() = %d, want %d", got, tc.want)
			}
		})
	}
}
