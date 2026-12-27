package wizard

import (
	"encoding/json"
	"math/rand"
	"slices"
	"testing"
	"time"
)

// fakeScheduler records timer calls instead of starting real timers.
type fakeScheduler struct {
	scheduled []string
	delays    []time.Duration
	cancelled []string
}

func (f *fakeScheduler) Schedule(eventID string, delay time.Duration) {
	f.scheduled = append(f.scheduled, eventID)
	f.delays = append(f.delays, delay)
}

func (f *fakeScheduler) Cancel(eventID string) { f.cancelled = append(f.cancelled, eventID) }

func TestTurnTimerFollowsEachMove(t *testing.T) {
	saved, _ := json.Marshal(saveState{
		NumPlayers:    3,
		CurrentRound:  2,
		PlayerHands:   map[int][]int{0: {0, 1}, 1: {2, 3}, 2: {4, 5}},
		TrumpCard:     12,
		TrumpSuit:     0,
		Phase:         phaseBidding,
		Bids:          map[int]int{0: noCard, 1: noCard, 2: noCard},
		BiddingPlayer: 0,
		TimePerMove:   30,
	})
	g := &Game{}
	g.SetGameState(saved)
	scheduler := &fakeScheduler{}

	g.Initialize(scheduler)
	err := g.MakeMove(0, json.RawMessage(`{"action": "bid", "bid": 1}`))

	if err != nil {
		t.Fatalf("bid: %v", err)
	}
	if !slices.Equal(scheduler.scheduled, []string{"turn-1", "turn-2"}) {
		t.Errorf("scheduled = %v, want [turn-1 turn-2]", scheduler.scheduled)
	}
	if !slices.Equal(scheduler.cancelled, []string{"turn-0", "turn-1"}) {
		t.Errorf("cancelled = %v, want [turn-0 turn-1]", scheduler.cancelled)
	}
	if !slices.Equal(scheduler.delays, []time.Duration{30 * time.Second, 30 * time.Second}) {
		t.Errorf("delays = %v, want 30s each", scheduler.delays)
	}
	if deadline := g.buildState(noCard).TurnDeadlineUnix; deadline < time.Now().Unix()+29 {
		t.Errorf("turn_deadline_unix = %d, want about 30s from now", deadline)
	}
}

func TestHandleTimedEvent(t *testing.T) {
	tests := []struct {
		name            string
		phase           string
		trumpToBeSet    bool
		eventID         string
		wantErr         bool
		wantTrumpChosen bool
		wantBidMade     bool
		wantHandSize    int
		wantScheduled   []string
	}{
		{name: "dealer out of time gets a random trump colour", phase: phaseBidding, trumpToBeSet: true, eventID: "turn-1",
			wantTrumpChosen: true, wantHandSize: 2, wantScheduled: []string{"turn-1", "turn-2"}},
		{name: "bidder out of time gets a random valid bid", phase: phaseBidding, eventID: "turn-1",
			wantBidMade: true, wantHandSize: 2, wantScheduled: []string{"turn-1", "turn-2"}},
		{name: "player out of time plays a random playable card", phase: phaseTrick, eventID: "turn-1",
			wantHandSize: 1, wantScheduled: []string{"turn-1", "turn-2"}},
		{name: "timer from an earlier turn is ignored", phase: phaseBidding, eventID: "turn-0",
			wantErr: true, wantHandSize: 2, wantScheduled: []string{"turn-1"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Player 0 acts first; player 2 deals. Trump is already Red unless the dealer must choose.
			trumpSuit := 0
			if tc.trumpToBeSet {
				trumpSuit = noSuit
			}
			saved, _ := json.Marshal(saveState{
				NumPlayers:        3,
				CurrentRound:      2,
				PlayerHands:       map[int][]int{0: {0, 1}, 1: {2, 3}, 2: {4, 5}},
				TrumpCard:         wizardStart,
				TrumpSuit:         trumpSuit,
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
			scheduler := &fakeScheduler{}
			g.Initialize(scheduler)

			err := g.HandleTimedEvent(tc.eventID)

			if (err != nil) != tc.wantErr {
				t.Errorf("HandleTimedEvent(%s) error = %v, wantErr %v", tc.eventID, err, tc.wantErr)
			}
			trumpSuitChosen := tc.trumpToBeSet && !g.w.round.bidding.trumpToBeSet && g.w.round.trumpSuit >= 0 && g.w.round.trumpSuit <= 3
			if trumpSuitChosen != tc.wantTrumpChosen {
				t.Errorf("trump chosen = %v (suit %d), want %v", trumpSuitChosen, g.w.round.trumpSuit, tc.wantTrumpChosen)
			}
			if bidMade := g.w.round.bidding.bids[0] != noCard; bidMade != tc.wantBidMade {
				t.Errorf("player 0 bid = %d, want a bid made: %v", g.w.round.bidding.bids[0], tc.wantBidMade)
			}
			if handSize := len(g.w.round.playerHands[0]); handSize != tc.wantHandSize {
				t.Errorf("player 0 hand size = %d, want %d", handSize, tc.wantHandSize)
			}
			if !slices.Equal(scheduler.scheduled, tc.wantScheduled) {
				t.Errorf("scheduled = %v, want %v", scheduler.scheduled, tc.wantScheduled)
			}
		})
	}
}

func TestTimedBidInHiddenRoundMovesTimerToNextRound(t *testing.T) {
	// Round 1, hidden: player 2 is the last bidder. Their timed bid plays the round out automatically.
	saved, _ := json.Marshal(saveState{
		NumPlayers:    3,
		CurrentRound:  1,
		PlayerHands:   map[int][]int{0: {0}, 1: {14}, 2: {28}},
		TrumpCard:     12,
		TrumpSuit:     0,
		Phase:         phaseBidding,
		Bids:          map[int]int{0: 0, 1: 0, 2: noCard},
		BiddingPlayer: 2,
		BiddingStart:  0,
		Rules:         houseRules{HiddenFirstRound: true},
		TimePerMove:   30,
	})
	g := &Game{}
	g.SetGameState(saved)
	scheduler := &fakeScheduler{}
	g.Initialize(scheduler)

	err := g.HandleTimedEvent("turn-1")

	if err != nil {
		t.Fatalf("HandleTimedEvent: %v", err)
	}
	if g.w.currentRound != 2 {
		t.Errorf("round = %d, want 2", g.w.currentRound)
	}
	if !slices.Equal(scheduler.scheduled, []string{"turn-1", "turn-2"}) {
		t.Errorf("scheduled = %v, want [turn-1 turn-2]", scheduler.scheduled)
	}
}

func TestNoTimerOnceGameIsOver(t *testing.T) {
	// Last trick of the last round for 6 players (round 10), with player 5 still to play.
	saved, _ := json.Marshal(saveState{
		NumPlayers:        6,
		CurrentRound:      10,
		PlayerHands:       map[int][]int{0: {}, 1: {}, 2: {}, 3: {}, 4: {}, 5: {5}},
		TrumpCard:         noCard,
		TrumpSuit:         noSuit,
		Phase:             phaseTrick,
		Bids:              map[int]int{0: 0, 1: 0, 2: 0, 3: 0, 4: 0, 5: 0},
		TrickRecords:      make([]trickRecord, 9),
		CurrentTrickCards: map[int]int{0: 0, 1: 1, 2: 2, 3: 3, 4: 4, 5: noCard},
		TrickLeader:       0,
		TrickCurrent:      5,
		LeadingSuit:       0,
		LeadingSuitOpen:   false,
		TimePerMove:       30,
	})
	g := &Game{}
	g.SetGameState(saved)
	scheduler := &fakeScheduler{}
	g.Initialize(scheduler)

	err := g.MakeMove(5, json.RawMessage(`{"action": "play_card", "card": 5}`))

	if err != nil {
		t.Fatalf("play_card: %v", err)
	}
	if !g.w.isGameOver() {
		t.Fatalf("game not over after the last card")
	}
	if !slices.Equal(scheduler.scheduled, []string{"turn-1"}) {
		t.Errorf("scheduled = %v, want only the timer from before the last card", scheduler.scheduled)
	}
	if deadline := g.buildState(noCard).TurnDeadlineUnix; deadline != 0 {
		t.Errorf("turn_deadline_unix = %d, want 0", deadline)
	}
}

func TestRollbackKeepsATimerForTheRestoredTurn(t *testing.T) {
	saved, _ := json.Marshal(saveState{
		NumPlayers:    3,
		CurrentRound:  2,
		PlayerHands:   map[int][]int{0: {0, 1}, 1: {2, 3}, 2: {4, 5}},
		TrumpCard:     12,
		TrumpSuit:     0,
		Phase:         phaseBidding,
		Bids:          map[int]int{0: noCard, 1: noCard, 2: noCard},
		BiddingPlayer: 0,
		TimePerMove:   30,
	})
	g := &Game{}
	g.SetGameState(saved)
	scheduler := &fakeScheduler{}
	g.Initialize(scheduler)
	checkpoint := g.GetSaveState()
	if err := g.MakeMove(0, json.RawMessage(`{"action": "bid", "bid": 1}`)); err != nil {
		t.Fatalf("bid: %v", err)
	}

	g.SetGameState(checkpoint)

	if err := g.HandleTimedEvent(scheduler.scheduled[len(scheduler.scheduled)-1]); err != nil {
		t.Errorf("the latest scheduled timer was rejected after rollback: %v", err)
	}
}

func TestStateCarriesServerClock(t *testing.T) {
	w, _ := newWizardLogic(3, defaultHouseRules(), rand.New(rand.NewSource(1)))
	g := &Game{w: w, timePerMove: 30}
	before := time.Now().Unix()

	got := g.buildState(noCard).ServerNowUnix

	if got < before || got > time.Now().Unix() {
		t.Errorf("server_now_unix = %d, want the current time", got)
	}
}
