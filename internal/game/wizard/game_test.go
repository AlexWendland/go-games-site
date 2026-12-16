package wizard

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

// deterministicGame creates a game with a fixed seed so tests are reproducible.
func deterministicGame(t *testing.T, numPlayers int, seed int64) *Game {
	t.Helper()
	rng := rand.New(rand.NewSource(seed))
	w, err := newWizardLogic(numPlayers, rng)
	if err != nil {
		t.Fatalf("newWizardLogic: %v", err)
	}
	return &Game{w: w}
}

func bid(t *testing.T, g *Game, player, amount int) {
	t.Helper()
	payload, _ := json.Marshal(moveData{Action: "bid", Bid: amount})
	if err := g.MakeMove(domain.PlayerPositionNumber(player), payload); err != nil {
		t.Fatalf("bid player=%d amount=%d: %v", player, amount, err)
	}
}

func playCard(t *testing.T, g *Game, player, card int) {
	t.Helper()
	payload, _ := json.Marshal(moveData{Action: "play_card", Card: card})
	if err := g.MakeMove(domain.PlayerPositionNumber(player), payload); err != nil {
		t.Fatalf("playCard player=%d card=%d: %v", player, card, err)
	}
}

func getState(t *testing.T, g *Game) *publicState {
	t.Helper()
	var state publicState
	_ = json.Unmarshal(g.GetPublicState(), &state)
	return &state
}

func getPlayerState(t *testing.T, g *Game, player int) *publicState {
	t.Helper()
	var state publicState
	_ = json.Unmarshal(g.GetPlayerState(domain.PlayerPositionNumber(player)), &state)
	return &state
}

func TestNewGameIsOpen(t *testing.T) {
	g := deterministicGame(t, 3, 42)
	if g.GetGameStatus() != domain.OpenGameStatus {
		t.Errorf("new game status = %s, want open", g.GetGameStatus())
	}
	state := getState(t, g)
	if state.RoundNumber != 1 {
		t.Errorf("round_number = %d, want 1", state.RoundNumber)
	}
	if state.MaxRoundNumber != 20 { // 60/3
		t.Errorf("max_round_number = %d, want 20", state.MaxRoundNumber)
	}
	if state.RoundState != phaseBidding {
		t.Errorf("round_state = %s, want %s", state.RoundState, phaseBidding)
	}
}

func TestWrongPlayerCantBid(t *testing.T) {
	g := deterministicGame(t, 3, 42)
	startingPlayer := getState(t, g).CurrentPlayer
	wrongPlayer := (startingPlayer + 1) % 3
	payload, _ := json.Marshal(moveData{Action: "bid", Bid: 0})
	err := g.MakeMove(domain.PlayerPositionNumber(wrongPlayer), payload)
	if err == nil {
		t.Error("expected error when wrong player bids")
	}
}

func TestInvalidBidOutOfRange(t *testing.T) {
	g := deterministicGame(t, 3, 42)
	startingPlayer := getState(t, g).CurrentPlayer
	payload, _ := json.Marshal(moveData{Action: "bid", Bid: 999})
	err := g.MakeMove(domain.PlayerPositionNumber(startingPlayer), payload)
	if err == nil {
		t.Error("expected error for bid out of range")
	}
}

func TestBiddingPhaseAdvancesPlayer(t *testing.T) {
	g := deterministicGame(t, 3, 42)
	initial := getState(t, g).CurrentPlayer
	bid(t, g, initial, 0)
	next := getState(t, g).CurrentPlayer
	if next == initial {
		t.Error("current player did not advance after bidding")
	}
	if next != (initial+1)%3 {
		t.Errorf("next player = %d, want %d", next, (initial+1)%3)
	}
}

// playOutRoundOneBidding completes the bidding phase for round 1 (3 players).
// Round 1 auto-plays cards, so after all 3 bids the game moves to round 2.
func playOutRoundOneBidding(t *testing.T, g *Game) {
	t.Helper()
	state := getState(t, g)
	startP := state.CurrentPlayer
	for i := range 3 {
		p := (startP + i) % 3
		bid(t, g, p, 0)
	}
}

func TestRoundOneAutoPlaysAndAdvances(t *testing.T) {
	g := deterministicGame(t, 3, 42)
	playOutRoundOneBidding(t, g)
	state := getState(t, g)
	// After round 1 auto-play, we should be in round 2.
	if state.RoundNumber != 2 {
		t.Errorf("round_number after round 1 = %d, want 2", state.RoundNumber)
	}
	if state.RoundState != phaseBidding {
		t.Errorf("round_state after round 1 = %s, want %s", state.RoundState, phaseBidding)
	}
}

func TestPlayerStateShowsHand(t *testing.T) {
	g := deterministicGame(t, 3, 42)
	playOutRoundOneBidding(t, g) // move to round 2
	// In round 2 each player has 2 cards; visible_cards should show them.
	for p := range 3 {
		state := getPlayerState(t, g, p)
		hand, ok := state.VisibleCards[p]
		if !ok || len(hand) != 2 {
			t.Errorf("player %d hand length = %d, want 2", p, len(hand))
		}
	}
}

func TestPublicStateHidesHands(t *testing.T) {
	g := deterministicGame(t, 3, 42)
	playOutRoundOneBidding(t, g) // move to round 2
	state := getState(t, g)
	if len(state.VisibleCards) != 0 {
		t.Errorf("public state visible_cards should be empty, got %v", state.VisibleCards)
	}
	if len(state.PlayableCards) != 0 {
		t.Errorf("public state playable_cards should be empty, got %v", state.PlayableCards)
	}
}

// completeRoundTwoBidding bids 0 for all players in round 2.
func completeRoundTwoBidding(t *testing.T, g *Game) {
	t.Helper()
	state := getState(t, g)
	startP := state.CurrentPlayer
	for i := range 3 {
		p := (startP + i) % 3
		bid(t, g, p, 0)
	}
}

func TestTrickPhaseAfterBidding(t *testing.T) {
	g := deterministicGame(t, 3, 42)
	playOutRoundOneBidding(t, g)
	completeRoundTwoBidding(t, g)
	state := getState(t, g)
	if state.RoundState != phaseTrick {
		t.Errorf("round_state = %s, want %s", state.RoundState, phaseTrick)
	}
}

// playOneTrick plays one full trick in round 2 for 3 players.
// Each player plays their first playable card.
func playOneTrick(t *testing.T, g *Game) {
	t.Helper()
	for range 3 {
		state := getState(t, g)
		if state.RoundState != phaseTrick {
			break
		}
		currentPlayer := state.CurrentPlayer
		pState := getPlayerState(t, g, currentPlayer)
		playable := pState.PlayableCards
		if len(playable) == 0 {
			t.Fatal("no playable cards for current player")
		}
		playCard(t, g, currentPlayer, playable[0])
	}
}

func TestRoundTwoTrickPlayable(t *testing.T) {
	g := deterministicGame(t, 3, 42)
	playOutRoundOneBidding(t, g)
	completeRoundTwoBidding(t, g)
	playOneTrick(t, g)
	state := getState(t, g)
	// After round 2 trick 1 of 2, we should be in trick phase of round 2.
	if state.RoundNumber != 2 {
		t.Errorf("round_number = %d, want 2", state.RoundNumber)
	}
	if state.RoundState != phaseBidding && state.RoundState != phaseTrick {
		t.Errorf("unexpected round_state = %s", state.RoundState)
	}
}

func TestWrongActionReturnsError(t *testing.T) {
	g := deterministicGame(t, 3, 42)
	payload, _ := json.Marshal(moveData{Action: "fly"})
	err := g.MakeMove(0, payload)
	if err == nil {
		t.Error("expected error for unknown action")
	}
}

func TestCardHelpers(t *testing.T) {
	tests := []struct {
		card         int
		hasSuit      bool
		suit         int
		value        int
		isNaraCard   bool
		isWizardCard bool
	}{
		{0, true, 0, 0, false, false},            // Red 0
		{12, true, 0, 12, false, false},          // Red 12
		{13, true, 1, 0, false, false},           // Blue 0
		{51, true, 3, 12, false, false},          // Yellow 12
		{52, false, noSuit, noSuit, true, false}, // Nara
		{55, false, noSuit, noSuit, true, false}, // Nara
		{56, false, noSuit, noSuit, false, true}, // Wizard
		{59, false, noSuit, noSuit, false, true}, // Wizard
	}
	for _, tc := range tests {
		if got := cardHasSuit(tc.card); got != tc.hasSuit {
			t.Errorf("card %d: cardHasSuit=%v, want %v", tc.card, got, tc.hasSuit)
		}
		if got := getCardSuit(tc.card); got != tc.suit {
			t.Errorf("card %d: getCardSuit=%v, want %v", tc.card, got, tc.suit)
		}
		if got := getCardValue(tc.card); got != tc.value {
			t.Errorf("card %d: getCardValue=%v, want %v", tc.card, got, tc.value)
		}
		if got := isNara(tc.card); got != tc.isNaraCard {
			t.Errorf("card %d: isNara=%v, want %v", tc.card, got, tc.isNaraCard)
		}
		if got := isWizard(tc.card); got != tc.isWizardCard {
			t.Errorf("card %d: isWizard=%v, want %v", tc.card, got, tc.isWizardCard)
		}
	}
}

func TestTrickWinnerWizardFirst(t *testing.T) {
	// Two players, first plays a wizard, second plays another wizard.
	// First wizard played wins (index order from leading player).
	tr := newTrick(2, 0, 0)
	hand0 := []int{56} // Wizard
	hand1 := []int{57} // Wizard
	if err := tr.playCard(0, 56, hand0); err != nil {
		t.Fatal(err)
	}
	if err := tr.playCard(1, 57, hand1); err != nil {
		t.Fatal(err)
	}
	if tr.winner != 0 {
		t.Errorf("winner = %d, want 0 (first wizard played)", tr.winner)
	}
}

func TestTrickWinnerHighTrump(t *testing.T) {
	// 3 players, trump suit = 0 (Red). Player 0 leads with Red 5, player 1 plays Red 10, player 2 plays Nara.
	tr := newTrick(3, 0, 0)
	hand0 := []int{5}  // Red 5
	hand1 := []int{10} // Red 10
	hand2 := []int{52} // Nara
	if err := tr.playCard(0, 5, hand0); err != nil {
		t.Fatal(err)
	}
	if err := tr.playCard(1, 10, hand1); err != nil {
		t.Fatal(err)
	}
	if err := tr.playCard(2, 52, hand2); err != nil {
		t.Fatal(err)
	}
	if tr.winner != 1 {
		t.Errorf("winner = %d, want 1 (highest trump Red 10)", tr.winner)
	}
}

func TestTrickAllNaraLeaderWins(t *testing.T) {
	// All Naras played → leading player wins.
	tr := newTrick(2, 1, 0) // leader = player 1
	if err := tr.playCard(1, 52, []int{52}); err != nil {
		t.Fatal(err)
	}
	if err := tr.playCard(0, 53, []int{53}); err != nil {
		t.Fatal(err)
	}
	if tr.winner != 1 {
		t.Errorf("winner = %d, want 1 (leading player when all Nara)", tr.winner)
	}
}

func TestSaveAndRestoreState(t *testing.T) {
	g := deterministicGame(t, 3, 99)
	playOutRoundOneBidding(t, g)
	completeRoundTwoBidding(t, g)

	saved := g.GetSaveState()

	g2 := deterministicGame(t, 3, 0) // different seed — seed doesn't matter
	g2.SetGameState(saved)

	var s1, s2 publicState
	_ = json.Unmarshal(g.GetPublicState(), &s1)
	_ = json.Unmarshal(g2.GetPublicState(), &s2)

	if s1.RoundNumber != s2.RoundNumber {
		t.Errorf("round_number mismatch: %d vs %d", s1.RoundNumber, s2.RoundNumber)
	}
	if s1.RoundState != s2.RoundState {
		t.Errorf("round_state mismatch: %s vs %s", s1.RoundState, s2.RoundState)
	}
	if s1.TrumpSuit != s2.TrumpSuit {
		t.Errorf("trump_suit mismatch: %d vs %d", s1.TrumpSuit, s2.TrumpSuit)
	}
	if s1.CurrentPlayer != s2.CurrentPlayer {
		t.Errorf("current_player mismatch: %d vs %d", s1.CurrentPlayer, s2.CurrentPlayer)
	}
}

func TestValidateSettings(t *testing.T) {
	tests := []struct {
		name    string
		players int
		wantErr bool
	}{
		{"valid 3", 3, false},
		{"valid 6", 6, false},
		{"too few", 2, true},
		{"too many", 7, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSettings()
			raw, _ := json.Marshal(settingsData{MaxPlayers: tc.players})
			err := s.ValidateSettings(raw)
			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateSettings error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestApplySettings(t *testing.T) {
	s := NewSettings()
	raw, _ := json.Marshal(settingsData{MaxPlayers: 5})
	s.ApplySettings(raw)
	if int(s.GetMaxPlayers()) != 5 {
		t.Errorf("GetMaxPlayers() = %d, want 5", s.GetMaxPlayers())
	}
}

func TestSetGameStateInvalidInput(t *testing.T) {
	g := deterministicGame(t, 3, 42)
	// Should not panic on invalid JSON
	g.SetGameState(json.RawMessage(`{"num_players": 0}`))
	// Game state should be unchanged
	if g.GetGameStatus() != domain.OpenGameStatus {
		t.Error("game state changed after invalid SetGameState")
	}
}

func TestScoreCalculation(t *testing.T) {
	tests := []struct {
		bid, won, want int
	}{
		{0, 0, 20}, // bid 0, won 0 → 20 + 0 = 20
		{2, 2, 40}, // bid 2, won 2 → 20 + 20 = 40
		{1, 0, -10},
		{0, 1, -10},
		{3, 1, -20},
	}
	for _, tc := range tests {
		if got := calculateScore(tc.bid, tc.won); got != tc.want {
			t.Errorf("calculateScore(%d,%d) = %d, want %d", tc.bid, tc.won, got, tc.want)
		}
	}
}

// trumpBiddingGame injects a save state where round 2 has a Wizard as trump card,
// requiring the first bidder to set the suit.
func trumpBiddingGame(t *testing.T, numPlayers int) *Game {
	t.Helper()
	// Hands: player 0 gets Red 0, player 1 gets Red 1, player 2 gets Red 2 (and so on).
	hands := make(map[int][]int, numPlayers)
	for i := range numPlayers {
		hands[i] = []int{i}
	}
	bids := map[int]int{0: noCard, 1: noCard, 2: noCard}
	state := saveState{
		NumPlayers:        numPlayers,
		CurrentRound:      2,
		StartingPlayer:    0,
		ScoreSheet:        map[int]map[int]roundResult{},
		PlayerHands:       hands,
		TrumpCard:         56, // Wizard
		TrumpSuit:         noSuit,
		Phase:             phaseBidding,
		Bids:              bids,
		BiddingPlayer:     0,
		BiddingStart:      0,
		TrumpToBeSet:      true,
		TrickRecords:      nil,
		CurrentTrickCards: nil,
		TrickLeader:       0,
		TrickCurrent:      0,
		LeadingSuit:       noSuit,
		PlayerStartTricks: 0,
	}
	raw, _ := json.Marshal(state)
	g := deterministicGame(t, numPlayers, 0)
	g.SetGameState(raw)
	return g
}

func TestTrumpToBeSetAcceptsValidSuit(t *testing.T) {
	g := trumpBiddingGame(t, 3)
	state := getState(t, g)
	if !state.TrumpToBeSet {
		t.Fatal("expected trump_to_be_set = true before bidding")
	}

	// First bidder sets suit = 1 (Purple) while bidding 0.
	suit := 1
	payload, _ := json.Marshal(moveData{Action: "bid", Bid: 0, SetSuit: &suit})
	if err := g.MakeMove(0, payload); err != nil {
		t.Fatalf("bid with set_suit failed: %v", err)
	}

	state = getState(t, g)
	if state.TrumpToBeSet {
		t.Error("trump_to_be_set should be false after suit was set")
	}
	if state.TrumpSuit != 1 {
		t.Errorf("trump_suit = %d, want 1 (Purple)", state.TrumpSuit)
	}
}

func TestTrumpToBeSetRejectsInvalidSuit(t *testing.T) {
	g := trumpBiddingGame(t, 3)

	// Sentinel 5 = "not setting suit" — should be rejected when trump needs setting.
	payload, _ := json.Marshal(moveData{Action: "bid", Bid: 0}) // set_suit absent → sentinel 5
	if err := g.MakeMove(0, payload); err == nil {
		t.Error("expected error when set_suit absent but trump needs setting")
	}
}

func TestLastBidderExclusionConstraint(t *testing.T) {
	// Round 4, 3 players. First two bid 1 each (total = 2).
	// Last bidder (player 2) cannot bid 2 (would make total = round 4).
	bids := map[int]int{0: 1, 1: 1, 2: noCard}
	hands := map[int][]int{0: {0, 1, 2, 3}, 1: {4, 5, 6, 7}, 2: {8, 9, 10, 11}}
	state := saveState{
		NumPlayers:     3,
		CurrentRound:   4,
		StartingPlayer: 0,
		ScoreSheet:     map[int]map[int]roundResult{},
		PlayerHands:    hands,
		TrumpCard:      12,
		TrumpSuit:      0,
		Phase:          phaseBidding,
		Bids:           bids,
		BiddingPlayer:  2,
		BiddingStart:   0,
		TrumpToBeSet:   false,
	}
	raw, _ := json.Marshal(state)
	g := deterministicGame(t, 3, 0)
	g.SetGameState(raw)

	// valid_bids should NOT include 2.
	pstate := getPlayerState(t, g, 2)
	for _, b := range pstate.ValidBids {
		if b == 2 {
			t.Error("valid_bids should not include 2 (would make total = round 4)")
		}
	}

	// Attempting to bid 2 should fail.
	payload, _ := json.Marshal(moveData{Action: "bid", Bid: 2})
	if err := g.MakeMove(2, payload); err == nil {
		t.Error("expected error when last bidder makes total = round number")
	}

	// Bidding 1 should succeed.
	payload, _ = json.Marshal(moveData{Action: "bid", Bid: 1})
	if err := g.MakeMove(2, payload); err != nil {
		t.Fatalf("expected bid of 1 to succeed: %v", err)
	}
}

func TestSaveRestoreMidTrickWizardLead(t *testing.T) {
	// Round 3, 3 players. Player 0 leads with a Wizard, then we save/restore.
	// After restore, leadingSuitStillPlay must be false.
	hands := map[int][]int{0: {56, 0, 1}, 1: {2, 3, 4}, 2: {5, 6, 7}}
	bids := map[int]int{0: 1, 1: 1, 2: 1}

	// Trick in progress: P0 played Wizard (card 56), P1 and P2 haven't played.
	currentTrickCards := map[int]int{0: 56, 1: noCard, 2: noCard}
	state := saveState{
		NumPlayers:           3,
		CurrentRound:         3,
		StartingPlayer:       0,
		ScoreSheet:           map[int]map[int]roundResult{},
		PlayerHands:          hands,
		TrumpCard:            13,
		TrumpSuit:            1,
		Phase:                phaseTrick,
		Bids:                 bids,
		BiddingPlayer:        0,
		BiddingStart:         0,
		TrumpToBeSet:         false,
		CurrentTrickCards:    currentTrickCards,
		TrickLeader:          0,
		TrickCurrent:         1,
		LeadingSuit:          noSuit,
		LeadingSuitStillPlay: false, // Wizard lead: suit determined (no suit = Wizard wins)
		PlayerStartTricks:    0,
	}
	raw, _ := json.Marshal(state)
	g := deterministicGame(t, 3, 0)
	g.SetGameState(raw)

	// Players 1 and 2 each play a card.
	playCard(t, g, 1, 2) // Red 2
	playCard(t, g, 2, 5) // Red 5

	gs := getState(t, g)
	// After trick completes, P0 (Wizard lead) wins.
	lastRecord := gs.TrickRecords
	if len(lastRecord) == 0 {
		t.Fatal("expected at least one trick record after trick completes")
	}
	if lastRecord[0].Winner != 0 {
		t.Errorf("trick winner = %d, want 0 (Wizard always wins)", lastRecord[0].Winner)
	}
}

func TestApplySettingsRejectsInvalidZero(t *testing.T) {
	s := NewSettings()
	// {} unmarshals with MaxPlayers=0 (zero value) — should be rejected.
	s.ApplySettings(json.RawMessage(`{}`))
	if int(s.GetMaxPlayers()) != defaultPlayers {
		t.Errorf("ApplySettings({}) changed max_players to %d, want %d (default)", s.GetMaxPlayers(), defaultPlayers)
	}
}
