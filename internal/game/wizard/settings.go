package wizard

import (
	"encoding/json"
	"fmt"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

const (
	minPlayers     = 3
	maxPlayers     = 6
	defaultPlayers = 4

	defaultTimePerMove = 60
	minTimePerMove     = 15
	maxTimePerMove     = 120
)

// houseRules are optional departures from the official Amigo rules.
type houseRules struct {
	// The last trick winner of a round leads the first trick of the next round,
	// instead of the player to the dealer's left.
	LastWinnerLeads bool `json:"last_winner_leads"`
	// From round 4 onwards the bids may not add up to the number of tricks.
	BidTotalRestricted bool `json:"bid_total_restricted"`
	// In round 1 players see everyone's card but their own, and the cards play automatically.
	HiddenFirstRound bool `json:"hidden_first_round"`
}

// defaultHouseRules turns every house rule on, matching how the game was played before the rules were optional.
func defaultHouseRules() houseRules {
	return houseRules{LastWinnerLeads: true, BidTotalRestricted: true, HiddenFirstRound: true}
}

type settingsData struct {
	MaxPlayers  int `json:"max_players"`
	TimePerMove int `json:"time_per_move"` // seconds before a random legal move is made for the player
	houseRules
}

// defaultSettings returns the settings used for anything a stored or proposed settings value leaves out.
func defaultSettings() settingsData {
	return settingsData{MaxPlayers: defaultPlayers, TimePerMove: defaultTimePerMove, houseRules: defaultHouseRules()}
}

// Settings implements lobby.GameSettings for Wizard.
type Settings struct {
	current settingsData
}

func NewSettings() *Settings {
	return &Settings{current: defaultSettings()}
}

func (s *Settings) GetMaxPlayers() domain.PlayerPositionNumber {
	return domain.PlayerPositionNumber(s.current.MaxPlayers)
}

func (s *Settings) ValidateSettings(proposed json.RawMessage) error {
	p := s.current
	if err := json.Unmarshal(proposed, &p); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	if p.MaxPlayers < minPlayers || p.MaxPlayers > maxPlayers {
		return fmt.Errorf("max_players must be between %d and %d", minPlayers, maxPlayers)
	}
	if p.TimePerMove < minTimePerMove || p.TimePerMove > maxTimePerMove {
		return fmt.Errorf("time_per_move must be between %d and %d", minTimePerMove, maxTimePerMove)
	}
	return nil
}

func (s *Settings) ApplySettings(proposed json.RawMessage) {
	if err := s.ValidateSettings(proposed); err != nil {
		return
	}
	p := s.current
	if err := json.Unmarshal(proposed, &p); err != nil {
		return
	}
	s.current = p
}

func (s *Settings) GetSettings() json.RawMessage {
	data, _ := json.Marshal(s.current)
	return data
}
