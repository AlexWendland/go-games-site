package wizard

import (
	"encoding/json"
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"testing"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

func TestNewGameStartsInRoundOneBidding(t *testing.T) {
	tests := []struct {
		numPlayers    int
		wantMaxRounds int
	}{
		{numPlayers: 3, wantMaxRounds: 20},
		{numPlayers: 4, wantMaxRounds: 15},
		{numPlayers: 5, wantMaxRounds: 12},
		{numPlayers: 6, wantMaxRounds: 10},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%d players", tc.numPlayers), func(t *testing.T) {
			settings := json.RawMessage(fmt.Sprintf(`{"max_players": %d}`, tc.numPlayers))

			game, err := NewGame(settings)

			if err != nil {
				t.Fatalf("NewGame: %v", err)
			}
			var state publicState
			_ = json.Unmarshal(game.GetPublicState(), &state)
			if game.GetGameStatus() != domain.OpenGameStatus || state.RoundNumber != 1 || state.RoundState != phaseBidding {
				t.Errorf("status %s, round %d, phase %s, want open round 1 bidding", game.GetGameStatus(), state.RoundNumber, state.RoundState)
			}
			if state.MaxRoundNumber != tc.wantMaxRounds {
				t.Errorf("max_round_number = %d, want %d", state.MaxRoundNumber, tc.wantMaxRounds)
			}
			for player, hand := range game.w.round.playerHands {
				if len(hand) != 1 {
					t.Errorf("player %d holds %d cards, want 1", player, len(hand))
				}
			}
		})
	}
}

func TestBidding(t *testing.T) {
	tests := []struct {
		name           string
		player         int
		bid            int
		wantErr        bool
		wantNextBidder int
	}{
		{name: "current bidder bids and play passes on", player: 1, bid: 1, wantNextBidder: 2},
		{name: "another player cannot bid", player: 2, bid: 1, wantErr: true, wantNextBidder: 1},
		{name: "bid above the number of tricks", player: 1, bid: 3, wantErr: true, wantNextBidder: 1},
		{name: "negative bid", player: 1, bid: -1, wantErr: true, wantNextBidder: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			saved, _ := json.Marshal(saveState{
				NumPlayers:    3,
				CurrentRound:  2,
				PlayerHands:   map[int][]int{0: {0, 1}, 1: {2, 3}, 2: {4, 5}},
				TrumpCard:     12,
				TrumpSuit:     0,
				Phase:         phaseBidding,
				Bids:          map[int]int{0: 0, 1: noCard, 2: noCard},
				BiddingPlayer: 1,
				TimePerMove:   30,
			})
			game := &Game{}
			game.SetGameState(saved)
			move := json.RawMessage(fmt.Sprintf(`{"action": "bid", "bid": %d}`, tc.bid))

			err := game.MakeMove(domain.PlayerPositionNumber(tc.player), move)

			if (err != nil) != tc.wantErr {
				t.Errorf("bid error = %v, wantErr %v", err, tc.wantErr)
			}
			if next := game.w.round.currentPlayer(); next != tc.wantNextBidder {
				t.Errorf("next bidder = %d, want %d", next, tc.wantNextBidder)
			}
		})
	}
}

func TestUnknownOrMalformedMoveIsRejected(t *testing.T) {
	tests := []struct {
		name string
		move string
	}{
		{name: "unknown action", move: `{"action": "fly"}`},
		{name: "not JSON", move: `{`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logic, _ := newWizardLogic(3, defaultHouseRules(), rand.New(rand.NewSource(1)))
			game := &Game{w: logic, timePerMove: 30}

			err := game.MakeMove(domain.PlayerPositionNumber(logic.round.currentPlayer()), json.RawMessage(tc.move))

			if err == nil {
				t.Errorf("MakeMove(%s) succeeded, want an error", tc.move)
			}
		})
	}
}

func TestPlayerSeesOnlyTheirOwnHand(t *testing.T) {
	tests := []struct {
		name             string
		viewer           int
		wantVisibleCards map[int][]int
		wantPlayable     []int
	}{
		{name: "player sees their hand and what they may play", viewer: 0,
			wantVisibleCards: map[int][]int{0: {0, 14}}, wantPlayable: []int{0, 14}},
		{name: "spectator sees no hands", viewer: noCard,
			wantVisibleCards: map[int][]int{}, wantPlayable: []int{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			saved, _ := json.Marshal(saveState{
				NumPlayers:        3,
				CurrentRound:      2,
				PlayerHands:       map[int][]int{0: {14, 0}, 1: {2, 3}, 2: {4, 5}},
				TrumpCard:         12,
				TrumpSuit:         0,
				Phase:             phaseTrick,
				Bids:              map[int]int{0: 0, 1: 0, 2: 0},
				CurrentTrickCards: map[int]int{0: noCard, 1: noCard, 2: noCard},
				TrickLeader:       0,
				TrickCurrent:      0,
				LeadingSuit:       noSuit,
				LeadingSuitOpen:   true,
				TimePerMove:       30,
			})
			game := &Game{}
			game.SetGameState(saved)

			state := game.buildState(tc.viewer)

			if !maps.EqualFunc(state.VisibleCards, tc.wantVisibleCards, slices.Equal) {
				t.Errorf("visible_cards = %v, want %v", state.VisibleCards, tc.wantVisibleCards)
			}
			if state.PlayableCards == nil || !slices.Equal(state.PlayableCards, tc.wantPlayable) {
				t.Errorf("playable_cards = %v, want %v", state.PlayableCards, tc.wantPlayable)
			}
		})
	}
}

func TestFullGamePlaysToTheEnd(t *testing.T) {
	tests := []struct {
		name       string
		numPlayers int
		rules      houseRules
	}{
		{name: "6 players with every house rule", numPlayers: 6, rules: defaultHouseRules()},
		{name: "3 players with the official rules", numPlayers: 3, rules: houseRules{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			logic, _ := newWizardLogic(tc.numPlayers, tc.rules, rand.New(rand.NewSource(1)))
			game := &Game{w: logic, timePerMove: 30}

			// Every player makes the first move the game offers them until the game ends.
			for moves := 0; game.GetGameStatus() == domain.OpenGameStatus; moves++ {
				if moves > 2000 {
					t.Fatal("game did not finish")
				}
				var state publicState
				_ = json.Unmarshal(game.GetPlayerState(domain.PlayerPositionNumber(game.w.round.currentPlayer())), &state)
				move := `{"action": "set_trump", "set_suit": 0}`
				if !state.TrumpToBeSet && state.RoundState == phaseBidding {
					move = fmt.Sprintf(`{"action": "bid", "bid": %d}`, state.ValidBids[0])
				}
				if state.RoundState == phaseTrick {
					move = fmt.Sprintf(`{"action": "play_card", "card": %d}`, state.PlayableCards[0])
				}
				if err := game.MakeMove(domain.PlayerPositionNumber(state.CurrentPlayer), json.RawMessage(move)); err != nil {
					t.Fatalf("move %d (%s): %v", moves, move, err)
				}
			}

			var final publicState
			_ = json.Unmarshal(game.GetPublicState(), &final)
			for player := range tc.numPlayers {
				if len(final.ScoreSheet[player]) != numRounds(tc.numPlayers) {
					t.Errorf("player %d has %d rounds scored, want %d", player, len(final.ScoreSheet[player]), numRounds(tc.numPlayers))
				}
			}
			best := slices.Max(slices.Collect(maps.Values(final.Scores)))
			if len(final.Winners) == 0 || final.Scores[final.Winners[0]] != best {
				t.Errorf("winners = %v with scores %v, want the players on %d", final.Winners, final.Scores, best)
			}
		})
	}
}

func TestCardHelpers(t *testing.T) {
	tests := []struct {
		name         string
		card         int
		wantHasSuit  bool
		wantSuit     int
		wantValue    int
		wantIsJester bool
		wantIsWizard bool
	}{
		{name: "lowest red", card: 0, wantHasSuit: true, wantSuit: 0, wantValue: 0},
		{name: "highest red", card: 12, wantHasSuit: true, wantSuit: 0, wantValue: 12},
		{name: "lowest blue", card: 13, wantHasSuit: true, wantSuit: 1, wantValue: 0},
		{name: "highest yellow", card: 51, wantHasSuit: true, wantSuit: 3, wantValue: 12},
		{name: "first jester", card: 52, wantSuit: noSuit, wantValue: noSuit, wantIsJester: true},
		{name: "last jester", card: 55, wantSuit: noSuit, wantValue: noSuit, wantIsJester: true},
		{name: "first wizard", card: 56, wantSuit: noSuit, wantValue: noSuit, wantIsWizard: true},
		{name: "last wizard", card: 59, wantSuit: noSuit, wantValue: noSuit, wantIsWizard: true},
		{name: "no card", card: noCard, wantSuit: noSuit, wantValue: noSuit},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := []any{cardHasSuit(tc.card), getCardSuit(tc.card), getCardValue(tc.card), isJester(tc.card), isWizard(tc.card)}

			want := []any{tc.wantHasSuit, tc.wantSuit, tc.wantValue, tc.wantIsJester, tc.wantIsWizard}
			if !slices.Equal(got, want) {
				t.Errorf("card %d: has suit, suit, value, jester, wizard = %v, want %v", tc.card, got, want)
			}
		})
	}
}

func TestTrickWinner(t *testing.T) {
	tests := []struct {
		name       string
		leader     int
		trumpSuit  int
		cards      []int // in the order played, starting with the leader
		wantWinner int
	}{
		{name: "first wizard wins", leader: 0, trumpSuit: 0, cards: []int{56, 57, 12}, wantWinner: 0},
		{name: "first wizard wins even when played later", leader: 1, trumpSuit: 0, cards: []int{12, 57, 56}, wantWinner: 2},
		{name: "highest trump beats the led suit", leader: 0, trumpSuit: 0, cards: []int{25, 3, 10}, wantWinner: 2},
		{name: "highest card of the led suit wins without trumps", leader: 0, trumpSuit: 0, cards: []int{14, 20, 51}, wantWinner: 1},
		{name: "off-suit cards cannot win", leader: 0, trumpSuit: noSuit, cards: []int{14, 30, 51}, wantWinner: 0},
		{name: "after a jester lead the first number card sets the suit", leader: 0, trumpSuit: noSuit, cards: []int{52, 14, 20}, wantWinner: 2},
		{name: "all jesters: the first jester wins", leader: 2, trumpSuit: 0, cards: []int{52, 53, 54}, wantWinner: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			played := newTrick(3, tc.leader, tc.trumpSuit)

			for turn, card := range tc.cards {
				player := (tc.leader + turn) % 3
				if err := played.playCard(player, card, []int{card}); err != nil {
					t.Fatalf("player %d playing %d: %v", player, card, err)
				}
			}

			if played.winner != tc.wantWinner {
				t.Errorf("winner = %d, want %d", played.winner, tc.wantWinner)
			}
		})
	}
}

func TestPlayableCards(t *testing.T) {
	tests := []struct {
		name         string
		cardsBefore  []int // played by the players before, starting with the leader
		hand         []int
		wantPlayable []int
	}{
		{name: "leader may play anything", hand: []int{0, 14, 52}, wantPlayable: []int{0, 14, 52}},
		{name: "must follow suit, but wizards and jesters are always allowed", cardsBefore: []int{3},
			hand: []int{0, 14, 52, 56}, wantPlayable: []int{0, 52, 56}},
		{name: "without the led suit anything goes", cardsBefore: []int{3}, hand: []int{14, 27}, wantPlayable: []int{14, 27}},
		{name: "a wizard lead frees everyone", cardsBefore: []int{56}, hand: []int{0, 14}, wantPlayable: []int{0, 14}},
		{name: "a jester lead leaves the suit open", cardsBefore: []int{52}, hand: []int{0, 14}, wantPlayable: []int{0, 14}},
		{name: "a jester then a number card sets the suit", cardsBefore: []int{52, 3}, hand: []int{0, 14}, wantPlayable: []int{0}},
		{name: "a jester then a wizard frees everyone", cardsBefore: []int{52, 56}, hand: []int{0, 14}, wantPlayable: []int{0, 14}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			current := newTrick(4, 0, noSuit)
			for player, card := range tc.cardsBefore {
				if err := current.playCard(player, card, []int{card}); err != nil {
					t.Fatalf("player %d playing %d: %v", player, card, err)
				}
			}

			got := current.playableCards(tc.hand, len(tc.cardsBefore))

			if !slices.Equal(got, tc.wantPlayable) {
				t.Errorf("playable = %v, want %v", got, tc.wantPlayable)
			}
		})
	}
}

func TestScoreCalculation(t *testing.T) {
	tests := []struct {
		name      string
		bid       int
		tricksWon int
		want      int
	}{
		{name: "exact zero", bid: 0, tricksWon: 0, want: 20},
		{name: "exact two", bid: 2, tricksWon: 2, want: 40},
		{name: "one under", bid: 1, tricksWon: 0, want: -10},
		{name: "one over", bid: 0, tricksWon: 1, want: -10},
		{name: "two under", bid: 3, tricksWon: 1, want: -20},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := calculateScore(tc.bid, tc.tricksWon)

			if got != tc.want {
				t.Errorf("calculateScore(%d, %d) = %d, want %d", tc.bid, tc.tricksWon, got, tc.want)
			}
		})
	}
}

func TestSaveRestoreRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		state saveState
	}{
		{name: "dealer still to choose trump", state: saveState{
			NumPlayers: 3, CurrentRound: 2, StartingPlayer: 2,
			ScoreSheet:  map[int]map[int]roundResult{0: {1: {Bid: 0, TricksWon: 0, Score: 20}}, 1: {}, 2: {}},
			PlayerHands: map[int][]int{0: {0, 1}, 1: {2, 3}, 2: {4, 5}},
			TrumpCard:   wizardStart, TrumpSuit: noSuit, Phase: phaseBidding,
			Bids:         map[int]int{0: noCard, 1: noCard, 2: noCard},
			BiddingStart: 0, TrumpToBeSet: true, TrickRecords: []trickRecord{}, LeadingSuit: noSuit,
			Rules: defaultHouseRules(), TimePerMove: 60,
		}},
		{name: "part way through a trick led by a jester", state: saveState{
			NumPlayers: 3, CurrentRound: 3,
			ScoreSheet:  map[int]map[int]roundResult{0: {}, 1: {}, 2: {}},
			PlayerHands: map[int][]int{0: {1, 2}, 1: {3, 4, 5}, 2: {6, 7, 8}},
			TrumpCard:   13, TrumpSuit: 1, Phase: phaseTrick,
			Bids:              map[int]int{0: 1, 1: 1, 2: 0},
			TrickRecords:      []trickRecord{},
			CurrentTrickCards: map[int]int{0: 52, 1: noCard, 2: noCard},
			TrickLeader:       0, TrickCurrent: 1, LeadingSuit: noSuit, LeadingSuitOpen: true,
			Rules: houseRules{}, TimePerMove: 15,
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			saved, _ := json.Marshal(tc.state)
			game := &Game{}

			game.SetGameState(saved)

			if got := string(game.GetSaveState()); got != string(saved) {
				t.Errorf("round trip changed the save:\n got %s\nwant %s", got, saved)
			}
		})
	}
}

func TestValidateSaveState(t *testing.T) {
	tests := []struct {
		name    string
		change  func(state *saveState)
		wantErr bool
	}{
		{name: "valid save", change: func(state *saveState) {}},
		{name: "too many players", change: func(state *saveState) { state.NumPlayers = 7 }, wantErr: true},
		{name: "round past the end of the game", change: func(state *saveState) { state.CurrentRound = 22 }, wantErr: true},
		{name: "unknown phase", change: func(state *saveState) { state.Phase = "dancing" }, wantErr: true},
		{name: "bidder out of range", change: func(state *saveState) { state.BiddingPlayer = 3 }, wantErr: true},
		{name: "missing hand", change: func(state *saveState) { delete(state.PlayerHands, 2) }, wantErr: true},
		{name: "missing bid", change: func(state *saveState) { delete(state.Bids, 0) }, wantErr: true},
		{name: "score for an unknown player", change: func(state *saveState) {
			state.ScoreSheet = map[int]map[int]roundResult{5: {}}
		}, wantErr: true},
		{name: "hand of the wrong size while bidding", change: func(state *saveState) { state.PlayerHands[1] = []int{2} }, wantErr: true},
		{name: "trick phase without the current trick", change: func(state *saveState) { state.Phase = phaseTrick }, wantErr: true},
		{name: "time per move of zero", change: func(state *saveState) { state.TimePerMove = 0 }, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			state := saveState{
				NumPlayers:   3,
				CurrentRound: 2,
				PlayerHands:  map[int][]int{0: {0, 1}, 1: {2, 3}, 2: {4, 5}},
				Phase:        phaseBidding,
				Bids:         map[int]int{0: noCard, 1: noCard, 2: noCard},
				TimePerMove:  30,
			}
			tc.change(&state)

			err := validateSaveState(state)

			if (err != nil) != tc.wantErr {
				t.Errorf("validateSaveState error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestSetGameStateIgnoresInvalidSave(t *testing.T) {
	logic, _ := newWizardLogic(3, defaultHouseRules(), rand.New(rand.NewSource(1)))
	game := &Game{w: logic, timePerMove: 30}
	before := string(game.GetSaveState())

	game.SetGameState(json.RawMessage(`{"num_players": 3, "current_round": 2, "phase": "bidding"}`))

	if after := string(game.GetSaveState()); after != before {
		t.Errorf("an invalid save changed the game")
	}
}
