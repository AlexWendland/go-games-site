package wizard

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

func TestWinners(t *testing.T) {
	tests := []struct {
		name   string
		scores []int
		want   []int
	}{
		{name: "single winner", scores: []int{30, -10, 20}, want: []int{0}},
		{name: "tie shares the win", scores: []int{30, 30, 20}, want: []int{0, 1}},
		{name: "all negative still has a winner", scores: []int{-30, -10, -20}, want: []int{1}},
		{name: "all tied negative", scores: []int{-10, -10, -10}, want: []int{0, 1, 2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sheet := newScoreSheet(len(tc.scores))
			for player, score := range tc.scores {
				sheet.results[player][1] = roundResult{Score: score}
			}
			w := &wizardLogic{numPlayers: len(tc.scores), currentRound: 60/len(tc.scores) + 1, sheet: sheet}

			got := w.winners()

			if !slices.Equal(got, tc.want) {
				t.Errorf("winners() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFirstTrickLeaderOfNextRound(t *testing.T) {
	tests := []struct {
		name            string
		lastWinnerLeads bool
		wantLeader      int
	}{
		// Starting player 0 bids first in round 1, so player 1 bids first in round 2.
		{name: "official rules: first bidder leads", lastWinnerLeads: false, wantLeader: 1},
		{name: "house rule: last trick winner leads", lastWinnerLeads: true, wantLeader: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := &wizardLogic{
				numPlayers:     4,
				currentRound:   1,
				startingPlayer: 0,
				rules:          houseRules{LastWinnerLeads: tc.lastWinnerLeads},
				sheet:          newScoreSheet(4),
				round: &gameRound{
					numPlayers:   4,
					trickRecords: []trickRecord{{Winner: 3}},
					bidding:      &biddingRound{bids: map[int]int{0: 0, 1: 0, 2: 0, 3: 1}},
				},
				rng: rand.New(rand.NewSource(1)),
			}

			w.completeRound()

			if got := w.round.currentLeadingPlayer(); got != tc.wantLeader {
				t.Errorf("first trick leader = %d, want %d", got, tc.wantLeader)
			}
		})
	}
}

func TestBidTotalRestriction(t *testing.T) {
	tests := []struct {
		name          string
		restricted    bool
		round         int
		earlierBids   map[int]int
		bidder        int
		wantValidBids []int
	}{
		{name: "restricted after round 3 forbids the bid making the total", restricted: true, round: 4,
			earlierBids: map[int]int{0: 1, 1: 1}, bidder: 2, wantValidBids: []int{0, 1, 3, 4}},
		{name: "restricted rounds 1 to 3 allow any bid", restricted: true, round: 3,
			earlierBids: map[int]int{0: 1, 1: 1}, bidder: 2, wantValidBids: []int{0, 1, 2, 3}},
		{name: "unrestricted allows any bid", restricted: false, round: 4,
			earlierBids: map[int]int{0: 1, 1: 1}, bidder: 2, wantValidBids: []int{0, 1, 2, 3, 4}},
		{name: "earlier bids already over the total leave nothing to forbid", restricted: true, round: 4,
			earlierBids: map[int]int{0: 3, 1: 3}, bidder: 2, wantValidBids: []int{0, 1, 2, 3, 4}},
		{name: "a bidder who is not last may make any bid", restricted: true, round: 4,
			earlierBids: map[int]int{0: 2}, bidder: 1, wantValidBids: []int{0, 1, 2, 3, 4}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bidding := newBiddingRound(roundSetup{numPlayers: 3, roundNumber: tc.round, firstBidder: 0, bidTotalRestricted: tc.restricted}, false)
			for player, amount := range tc.earlierBids {
				bidding.bids[player] = amount
			}
			bidding.currentPlayer = tc.bidder

			got := bidding.validBids(tc.bidder)

			if !slices.Equal(got, tc.wantValidBids) {
				t.Errorf("validBids = %v, want %v", got, tc.wantValidBids)
			}
		})
	}
}

func TestBidTotalRestrictionRejectsForbiddenBid(t *testing.T) {
	tests := []struct {
		name    string
		bid     int
		wantErr bool
	}{
		{name: "bid making the total is rejected", bid: 2, wantErr: true},
		{name: "any other bid is accepted", bid: 1, wantErr: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bidding := newBiddingRound(roundSetup{numPlayers: 3, roundNumber: 4, firstBidder: 0, bidTotalRestricted: true}, false)
			bidding.bids[0] = 1
			bidding.bids[1] = 1
			bidding.currentPlayer = 2

			err := bidding.setBid(2, tc.bid)

			if (err != nil) != tc.wantErr {
				t.Errorf("setBid(2, %d) error = %v, wantErr %v", tc.bid, err, tc.wantErr)
			}
		})
	}
}

func TestHiddenFirstRound(t *testing.T) {
	tests := []struct {
		name                string
		hidden              bool
		trumpCard           int
		wantOwnCardsVisible bool
		wantRoundAfterBids  int
	}{
		{name: "hidden: own card unseen and round plays itself", hidden: true, trumpCard: 12,
			wantOwnCardsVisible: false, wantRoundAfterBids: 2},
		{name: "not hidden: own card seen and cards are played by hand", hidden: false, trumpCard: 12,
			wantOwnCardsVisible: true, wantRoundAfterBids: 1},
		{name: "hidden with a Wizard turned up: dealer chooses, then round plays itself", hidden: true, trumpCard: wizardStart,
			wantOwnCardsVisible: false, wantRoundAfterBids: 2},
		{name: "not hidden with a Wizard turned up: dealer chooses, then cards are played by hand", hidden: false, trumpCard: wizardStart,
			wantOwnCardsVisible: true, wantRoundAfterBids: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Round 1 with player 0 bidding first, so player 2 deals.
			saved, _ := json.Marshal(saveState{
				NumPlayers:   3,
				CurrentRound: 1,
				PlayerHands:  map[int][]int{0: {0}, 1: {14}, 2: {28}},
				TrumpCard:    tc.trumpCard,
				TrumpSuit:    getCardSuit(tc.trumpCard),
				Phase:        phaseBidding,
				Bids:         map[int]int{0: noCard, 1: noCard, 2: noCard},
				BiddingStart: 0,
				TrumpToBeSet: isWizard(tc.trumpCard),
				Rules:        houseRules{HiddenFirstRound: tc.hidden},
				TimePerMove:  30,
			})
			g := &Game{}
			g.SetGameState(saved)
			var seenBeforeBidding publicState
			_ = json.Unmarshal(g.GetPlayerState(0), &seenBeforeBidding)
			moves := []moveData{{Action: "bid", Bid: new(0)}, {Action: "bid", Bid: new(0)}, {Action: "bid", Bid: new(0)}}
			players := []int{0, 1, 2}
			if isWizard(tc.trumpCard) {
				moves = append([]moveData{{Action: "set_trump", SetSuit: new(0)}}, moves...)
				players = append([]int{2}, players...)
			}

			for i, move := range moves {
				payload, _ := json.Marshal(move)
				if err := g.MakeMove(domain.PlayerPositionNumber(players[i]), payload); err != nil {
					t.Fatalf("move %d (%+v): %v", i, move, err)
				}
			}

			if got := len(seenBeforeBidding.VisibleCards[0]) > 0; got != tc.wantOwnCardsVisible {
				t.Errorf("own cards visible = %v, want %v", got, tc.wantOwnCardsVisible)
			}
			if g.w.currentRound != tc.wantRoundAfterBids {
				t.Errorf("round after all bids = %d, want %d", g.w.currentRound, tc.wantRoundAfterBids)
			}
		})
	}
}

func TestSetTrump(t *testing.T) {
	tests := []struct {
		name          string
		move          moveData
		player        int
		wantErr       bool
		wantTrumpSuit int
	}{
		// Player 0 bids first, so player 2 is the dealer.
		{name: "dealer chooses a colour", move: moveData{Action: "set_trump", SetSuit: new(1)}, player: 2, wantTrumpSuit: 1},
		{name: "non-dealer cannot choose", move: moveData{Action: "set_trump", SetSuit: new(1)}, player: 0, wantErr: true, wantTrumpSuit: noSuit},
		{name: "no trump is not a choice", move: moveData{Action: "set_trump", SetSuit: new(-1)}, player: 2, wantErr: true, wantTrumpSuit: noSuit},
		{name: "suit out of range", move: moveData{Action: "set_trump", SetSuit: new(4)}, player: 2, wantErr: true, wantTrumpSuit: noSuit},
		{name: "missing suit", move: moveData{Action: "set_trump"}, player: 2, wantErr: true, wantTrumpSuit: noSuit},
		{name: "bidding before trump is chosen", move: moveData{Action: "bid", Bid: new(0)}, player: 0, wantErr: true, wantTrumpSuit: noSuit},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			saved, _ := json.Marshal(saveState{
				NumPlayers:   3,
				CurrentRound: 2,
				PlayerHands:  map[int][]int{0: {0, 1}, 1: {2, 3}, 2: {4, 5}},
				TrumpCard:    wizardStart,
				TrumpSuit:    noSuit,
				Phase:        phaseBidding,
				Bids:         map[int]int{0: noCard, 1: noCard, 2: noCard},
				BiddingStart: 0,
				TrumpToBeSet: true,
				TimePerMove:  30,
			})
			g := &Game{}
			g.SetGameState(saved)
			move, _ := json.Marshal(tc.move)

			err := g.MakeMove(domain.PlayerPositionNumber(tc.player), move)

			if (err != nil) != tc.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tc.wantErr)
			}
			if g.w.round.trumpSuit != tc.wantTrumpSuit {
				t.Errorf("trump suit = %d, want %d", g.w.round.trumpSuit, tc.wantTrumpSuit)
			}
		})
	}
}

func TestDealerActsFirstWhenTrumpToBeChosen(t *testing.T) {
	tests := []struct {
		name         string
		trumpToBeSet bool
		wantPlayer   int
	}{
		{name: "dealer chooses trump first", trumpToBeSet: true, wantPlayer: 2},
		{name: "first bidder starts when trump is known", trumpToBeSet: false, wantPlayer: 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bidding := newBiddingRound(roundSetup{numPlayers: 3, roundNumber: 2, firstBidder: 0}, tc.trumpToBeSet)

			got := bidding.playerToAct()

			if got != tc.wantPlayer {
				t.Errorf("playerToAct = %d, want %d", got, tc.wantPlayer)
			}
		})
	}
}

func TestLastRoundHasNoTrump(t *testing.T) {
	tests := []struct {
		numPlayers int
		lastRound  int
	}{
		{numPlayers: 3, lastRound: 20},
		{numPlayers: 4, lastRound: 15},
		{numPlayers: 5, lastRound: 12},
		{numPlayers: 6, lastRound: 10},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%d players", tc.numPlayers), func(t *testing.T) {
			setup := roundSetup{numPlayers: tc.numPlayers, roundNumber: tc.lastRound, firstBidder: 0}

			round := newGameRound(setup, rand.New(rand.NewSource(1)))

			if round.trumpCard != noCard || round.trumpSuit != noSuit || round.trumpToBeSet() {
				t.Errorf("trump card %d, suit %d, to be set %v, want no trump", round.trumpCard, round.trumpSuit, round.trumpToBeSet())
			}
		})
	}
}

func TestNewSettingsHaveHouseRulesOn(t *testing.T) {
	settings := NewSettings()

	got := settings.current.houseRules

	if got != defaultHouseRules() {
		t.Errorf("rules = %+v, want all on", got)
	}
}

func TestOldSaveWithoutRulesHasHouseRulesOn(t *testing.T) {
	g := &Game{}
	oldSave := json.RawMessage(`{"num_players": 3, "current_round": 2, "phase": "bidding",
		"player_hands": {"0": [0, 1], "1": [2, 3], "2": [4, 5]}, "bids": {"0": -1, "1": -1, "2": -1}}`)

	g.SetGameState(oldSave)

	if g.w.rules != defaultHouseRules() {
		t.Errorf("rules = %+v, want all on", g.w.rules)
	}
}

func TestApplySettingsHouseRules(t *testing.T) {
	tests := []struct {
		name     string
		previous string
		proposed string
		want     string
	}{
		{name: "explicit false turns a rule off",
			previous: `{"max_players":4,"last_winner_leads":true,"bid_total_restricted":true,"hidden_first_round":true}`,
			proposed: `{"max_players":4,"hidden_first_round":false}`,
			want:     `{"max_players":4,"time_per_move":60,"last_winner_leads":true,"bid_total_restricted":true,"hidden_first_round":false}`},
		{name: "omitted rules keep their current value",
			previous: `{"max_players":4,"last_winner_leads":false,"bid_total_restricted":true,"hidden_first_round":true}`,
			proposed: `{"max_players":5}`,
			want:     `{"max_players":5,"time_per_move":60,"last_winner_leads":false,"bid_total_restricted":true,"hidden_first_round":true}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			settings := NewSettings()
			settings.ApplySettings(json.RawMessage(tc.previous))

			settings.ApplySettings(json.RawMessage(tc.proposed))

			if got := string(settings.GetSettings()); got != tc.want {
				t.Errorf("GetSettings() = %s, want %s", got, tc.want)
			}
		})
	}
}

func TestSaveRestoreKeepsTrumpChoice(t *testing.T) {
	tests := []struct {
		name             string
		moves            []moveData
		players          []int
		wantTrumpToBeSet bool
		wantTrumpSuit    int
		wantPlayerToAct  int
	}{
		{name: "before the dealer chooses", wantTrumpToBeSet: true, wantTrumpSuit: noSuit, wantPlayerToAct: 2},
		{name: "after the dealer chooses", moves: []moveData{{Action: "set_trump", SetSuit: new(1)}}, players: []int{2},
			wantTrumpToBeSet: false, wantTrumpSuit: 1, wantPlayerToAct: 0},
		{name: "after the first bid", moves: []moveData{{Action: "set_trump", SetSuit: new(1)}, {Action: "bid", Bid: new(0)}}, players: []int{2, 0},
			wantTrumpToBeSet: false, wantTrumpSuit: 1, wantPlayerToAct: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			start, _ := json.Marshal(saveState{
				NumPlayers:   3,
				CurrentRound: 2,
				PlayerHands:  map[int][]int{0: {0, 1}, 1: {2, 3}, 2: {4, 5}},
				TrumpCard:    wizardStart,
				TrumpSuit:    noSuit,
				Phase:        phaseBidding,
				Bids:         map[int]int{0: noCard, 1: noCard, 2: noCard},
				BiddingStart: 0,
				TrumpToBeSet: true,
				Rules:        houseRules{BidTotalRestricted: true},
				TimePerMove:  30,
			})
			original := &Game{}
			original.SetGameState(start)
			for i, move := range tc.moves {
				payload, _ := json.Marshal(move)
				if err := original.MakeMove(domain.PlayerPositionNumber(tc.players[i]), payload); err != nil {
					t.Fatalf("move %d: %v", i, err)
				}
			}

			restored := &Game{}
			restored.SetGameState(original.GetSaveState())

			var state publicState
			_ = json.Unmarshal(restored.GetPublicState(), &state)
			if state.TrumpToBeSet != tc.wantTrumpToBeSet {
				t.Errorf("trump_to_be_set = %v, want %v", state.TrumpToBeSet, tc.wantTrumpToBeSet)
			}
			if state.TrumpSuit != tc.wantTrumpSuit || restored.w.round.trumpSuit != tc.wantTrumpSuit {
				t.Errorf("trump suit = %d (round %d), want %d", state.TrumpSuit, restored.w.round.trumpSuit, tc.wantTrumpSuit)
			}
			if state.CurrentPlayer != tc.wantPlayerToAct {
				t.Errorf("current_player = %d, want %d", state.CurrentPlayer, tc.wantPlayerToAct)
			}
			if restored.w.rules != (houseRules{BidTotalRestricted: true}) {
				t.Errorf("rules = %+v, want only bid_total_restricted", restored.w.rules)
			}
		})
	}
}
