package wizard

import (
	"encoding/json"
	"maps"
	"testing"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

func TestHiddenRoundTrickView(t *testing.T) {
	tests := []struct {
		name      string
		viewer    int
		bids      map[int]int
		wantTrick map[int]int
	}{
		{name: "public view hides every card", viewer: noCard,
			bids: map[int]int{0: noCard, 1: noCard, 2: noCard}, wantTrick: map[int]int{0: noCard, 1: noCard, 2: noCard}},
		{name: "player sees others but not their own card before bidding", viewer: 0,
			bids: map[int]int{0: noCard, 1: noCard, 2: noCard}, wantTrick: map[int]int{0: noCard, 1: 14, 2: 28}},
		{name: "player sees their own card after bidding", viewer: 0,
			bids: map[int]int{0: 1, 1: noCard, 2: noCard}, wantTrick: map[int]int{0: 0, 1: 14, 2: 28}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			saved, _ := json.Marshal(saveState{
				NumPlayers:    3,
				CurrentRound:  1,
				PlayerHands:   map[int][]int{0: {0}, 1: {14}, 2: {28}},
				TrumpCard:     12,
				TrumpSuit:     0,
				Phase:         phaseBidding,
				Bids:          tc.bids,
				BiddingPlayer: 1,
				Rules:         houseRules{HiddenFirstRound: true},
				TimePerMove:   30,
			})
			g := &Game{}
			g.SetGameState(saved)

			got := g.buildState(tc.viewer).CurrentTrick

			if !maps.Equal(got, tc.wantTrick) {
				t.Errorf("current_trick = %v, want %v", got, tc.wantTrick)
			}
		})
	}
}

func TestMakeMoveRejectsMissingValues(t *testing.T) {
	tests := []struct {
		name         string
		move         string
		phase        string
		trumpToBeSet bool
		player       int
	}{
		// Each state would accept the move if it had its value, so only the missing value can reject it.
		{name: "bid without an amount", move: `{"action": "bid"}`, phase: phaseBidding, player: 0},
		{name: "play_card without a card", move: `{"action": "play_card"}`, phase: phaseTrick, player: 0},
		{name: "set_trump without a suit", move: `{"action": "set_trump"}`, phase: phaseBidding, trumpToBeSet: true, player: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			saved, _ := json.Marshal(saveState{
				NumPlayers:        3,
				CurrentRound:      2,
				PlayerHands:       map[int][]int{0: {0, 1}, 1: {2, 3}, 2: {4, 5}},
				TrumpCard:         wizardStart,
				TrumpSuit:         noSuit,
				Phase:             tc.phase,
				Bids:              map[int]int{0: noCard, 1: noCard, 2: noCard},
				BiddingPlayer:     0,
				BiddingStart:      0,
				TrumpToBeSet:      tc.trumpToBeSet,
				CurrentTrickCards: map[int]int{0: noCard, 1: noCard, 2: noCard},
				TrickLeader:       0,
				TrickCurrent:      0,
				LeadingSuit:       noSuit,
				LeadingSuitOpen:   true,
				TimePerMove:       30,
			})
			g := &Game{}
			g.SetGameState(saved)
			before := string(g.GetSaveState())

			err := g.MakeMove(domain.PlayerPositionNumber(tc.player), json.RawMessage(tc.move))

			if err == nil {
				t.Errorf("MakeMove(%s) succeeded, want an error", tc.move)
			}
			if after := string(g.GetSaveState()); after != before {
				t.Errorf("state changed after a rejected move")
			}
		})
	}
}
