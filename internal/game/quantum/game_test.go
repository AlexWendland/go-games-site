package quantum

import (
	"encoding/json"
	"testing"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

func newGame(t *testing.T, players int) *Game {
	t.Helper()
	raw, _ := json.Marshal(settingsData{MaxPlayers: players, MaxHintLevel: hintFull})
	g, err := NewGame(raw)
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}
	return g
}

func makeMove(t *testing.T, g *Game, player int, m moveData) error {
	t.Helper()
	raw, _ := json.Marshal(m)
	return g.MakeMove(domain.PlayerPositionNumber(player), raw) //nolint:wrapcheck
}

// setSuit sets a suit name for a player, failing the test if it errors.
func setSuit(t *testing.T, g *Game, player int, name string) {
	t.Helper()
	if err := makeMove(t, g, player, moveData{Action: "set_suit_name", SuitName: name}); err != nil {
		t.Fatalf("setSuit p%d %q: %v", player, name, err)
	}
}

func TestNewGameCreatesCorrectNumberOfPlayers(t *testing.T) {
	for _, n := range []int{3, 4, 5, 6} {
		g := newGame(t, n)
		if g.logic.numberOfPlayers != n {
			t.Errorf("players=%d: got %d", n, g.logic.numberOfPlayers)
		}
	}
}

func TestNewGameRejectsInvalidPlayerCount(t *testing.T) {
	cases := []int{0, 1, 2, 7, 10}
	for _, n := range cases {
		raw, _ := json.Marshal(settingsData{MaxPlayers: n, MaxHintLevel: hintFull})
		if _, err := NewGame(raw); err == nil {
			t.Errorf("expected error for %d players", n)
		}
	}
}

func TestSetSuitNameRequiredBeforeGameMoves(t *testing.T) {
	g := newGame(t, 3)
	err := makeMove(t, g, 0, moveData{Action: "target_player", TargetedPlayer: 1, Suit: 0})
	if err == nil {
		t.Error("expected error without suit name set")
	}
}

func TestSetSuitNameDuplicateRejected(t *testing.T) {
	g := newGame(t, 3)
	setSuit(t, g, 0, "Dragons")
	err := makeMove(t, g, 1, moveData{Action: "set_suit_name", SuitName: "Dragons"})
	if err == nil {
		t.Error("expected error for duplicate suit name")
	}
}

func TestSetSuitNameCannotSetTwice(t *testing.T) {
	g := newGame(t, 3)
	setSuit(t, g, 0, "Dragons")
	err := makeMove(t, g, 0, moveData{Action: "set_suit_name", SuitName: "Unicorns"})
	if err == nil {
		t.Error("expected error when setting suit name twice")
	}
}

func TestTargetPlayerWrongTurn(t *testing.T) {
	g := newGame(t, 3)
	setSuit(t, g, 0, "Dragons")
	setSuit(t, g, 1, "Unicorns")
	err := makeMove(t, g, 1, moveData{Action: "target_player", TargetedPlayer: 0, Suit: 0})
	if err == nil {
		t.Error("expected error when targeting out of turn")
	}
}

func TestTargetSelf(t *testing.T) {
	g := newGame(t, 3)
	setSuit(t, g, 0, "Dragons")
	err := makeMove(t, g, 0, moveData{Action: "target_player", TargetedPlayer: 0, Suit: 0})
	if err == nil {
		t.Error("expected error when targeting self")
	}
}

func TestBasicTargetAndResponseYes(t *testing.T) {
	g := newGame(t, 3)
	setSuit(t, g, 0, "Dragons")
	setSuit(t, g, 1, "Unicorns")
	setSuit(t, g, 2, "Robots")

	// Player 0 targets player 1 for suit 0.
	if err := makeMove(t, g, 0, moveData{Action: "target_player", TargetedPlayer: 1, Suit: 0}); err != nil {
		t.Fatalf("target_player: %v", err)
	}
	if g.logic.phase != phaseResponse {
		t.Fatalf("expected response phase, got %s", g.logic.phase)
	}

	yes := true
	if err := makeMove(t, g, 1, moveData{Action: "respond_to_target", Response: &yes}); err != nil {
		t.Fatalf("respond_to_target: %v", err)
	}
	if g.logic.phase != phaseClaimWin {
		t.Fatalf("expected claim_win phase, got %s", g.logic.phase)
	}
}

func TestBasicTargetAndResponseNo(t *testing.T) {
	g := newGame(t, 3)
	setSuit(t, g, 0, "Dragons")
	setSuit(t, g, 1, "Unicorns")
	setSuit(t, g, 2, "Robots")

	if err := makeMove(t, g, 0, moveData{Action: "target_player", TargetedPlayer: 1, Suit: 0}); err != nil {
		t.Fatalf("target_player: %v", err)
	}
	no := false
	if err := makeMove(t, g, 1, moveData{Action: "respond_to_target", Response: &no}); err != nil {
		t.Fatalf("respond_to_target: %v", err)
	}
	// Player 1 should now have doesNotHaveSuit[0] set.
	if !g.logic.currentHands[1].doesNotHaveSuit[0] {
		t.Error("expected player 1 to have doesNotHaveSuit[0] after no response")
	}
}

func TestClaimNoWinAdvancesTurn(t *testing.T) {
	g := newGame(t, 3)
	setSuit(t, g, 0, "Dragons")
	setSuit(t, g, 1, "Unicorns")
	setSuit(t, g, 2, "Robots")

	// Get to claim_win phase.
	if err := makeMove(t, g, 0, moveData{Action: "target_player", TargetedPlayer: 1, Suit: 0}); err != nil {
		t.Fatalf("target_player: %v", err)
	}
	no := false
	if err := makeMove(t, g, 1, moveData{Action: "respond_to_target", Response: &no}); err != nil {
		t.Fatalf("respond_to_target: %v", err)
	}
	if err := makeMove(t, g, 0, moveData{Action: "claim_no_win"}); err != nil {
		t.Fatalf("claim_no_win: %v", err)
	}
	if g.logic.currentPlayer != 1 {
		t.Errorf("expected current player=1, got %d", g.logic.currentPlayer)
	}
	if g.logic.phase != phaseTargetPlayer {
		t.Errorf("expected target_player phase, got %s", g.logic.phase)
	}
}

func TestClaimNoWinWrongPlayer(t *testing.T) {
	g := newGame(t, 3)
	setSuit(t, g, 0, "Dragons")
	setSuit(t, g, 1, "Unicorns")
	setSuit(t, g, 2, "Robots")

	if err := makeMove(t, g, 0, moveData{Action: "target_player", TargetedPlayer: 1, Suit: 0}); err != nil {
		t.Fatalf("target_player: %v", err)
	}
	no := false
	if err := makeMove(t, g, 1, moveData{Action: "respond_to_target", Response: &no}); err != nil {
		t.Fatalf("respond_to_target: %v", err)
	}
	// Player 1 tries to claim_no_win but it's player 0's turn.
	err := makeMove(t, g, 1, moveData{Action: "claim_no_win"})
	if err == nil {
		t.Error("expected error when wrong player claims no win")
	}
}

func TestSaveAndRestoreState(t *testing.T) {
	g := newGame(t, 3)
	setSuit(t, g, 0, "Dragons")
	setSuit(t, g, 1, "Unicorns")
	setSuit(t, g, 2, "Robots")

	// Make one move.
	if err := makeMove(t, g, 0, moveData{Action: "target_player", TargetedPlayer: 1, Suit: 0}); err != nil {
		t.Fatalf("target_player: %v", err)
	}

	saved := g.GetSaveState()

	g2 := newGame(t, 3)
	g2.SetGameState(saved)

	if g2.logic.phase != g.logic.phase {
		t.Errorf("phase mismatch: %s vs %s", g2.logic.phase, g.logic.phase)
	}
	if g2.suitNames[0] != "Dragons" {
		t.Errorf("suit name not restored")
	}
	if *g2.logic.currentTargetPlayer != 1 {
		t.Errorf("target player not restored")
	}
	if *g2.logic.currentTargetSuit != 0 {
		t.Errorf("target suit not restored")
	}
}

func TestSolverFeasibility(t *testing.T) {
	hands := map[int]*QuantumHand{
		0: newQuantumHand(3),
		1: newQuantumHand(3),
		2: newQuantumHand(3),
	}
	result := getHandSolution(hands)
	if !result.hasSolution {
		t.Error("expected feasible initial state")
	}
}

func TestSolverInfeasibleAfterContradiction(t *testing.T) {
	// 3 players, 3 suits. Force player 0 to have all 4 of suit 0 AND suit 1,
	// but player 0 only has 4 total cards. This is a contradiction.
	hand0 := newQuantumHand(3)
	hand0.inferredCards[0] = 4
	hand0.inferredCards[1] = 4
	hand0.inferredCards[unknownSuit] = -4 // invalid but tests the solver

	hand1 := newQuantumHand(3)
	hand2 := newQuantumHand(3)

	hands := map[int]*QuantumHand{0: hand0, 1: hand1, 2: hand2}
	result := getHandSolution(hands)
	if result.hasSolution {
		t.Error("expected infeasible state")
	}
}

func TestHandAddAndRemove(t *testing.T) {
	h := newQuantumHand(3)

	if err := h.addCard(0); err != nil {
		t.Fatalf("addCard: %v", err)
	}
	if h.declaredCards[0] != 1 {
		t.Errorf("expected declared[0]=1, got %d", h.declaredCards[0])
	}

	if err := h.removeCard(0); err != nil {
		t.Fatalf("removeCard: %v", err)
	}
	if h.declaredCards[0] != 0 {
		t.Errorf("expected declared[0]=0 after remove, got %d", h.declaredCards[0])
	}
}

func TestHandMarkDoesNotHaveBlocksRequest(t *testing.T) {
	h := newQuantumHand(3)
	if err := h.markDoesNotHave(1); err != nil {
		t.Fatalf("markDoesNotHave: %v", err)
	}
	err := h.requestSuit(1)
	if !isContradiction(err) {
		t.Error("expected contradiction when requesting suit marked unavailable")
	}
}

func TestSetHintLevelCannotDecrease(t *testing.T) {
	g := newGame(t, 3)
	if err := makeMove(t, g, 0, moveData{Action: "set_hint_level", HintLevel: 2}); err != nil {
		t.Fatalf("set hint level 2: %v", err)
	}
	err := makeMove(t, g, 0, moveData{Action: "set_hint_level", HintLevel: 1})
	if err == nil {
		t.Error("expected error when decreasing hint level")
	}
}

// advanceToClaimWin gets the 3-player game to phaseClaimWin with player 0 to act.
func advanceToClaimWin(t *testing.T, g *Game) {
	t.Helper()
	setSuit(t, g, 0, "Dragons")
	setSuit(t, g, 1, "Unicorns")
	setSuit(t, g, 2, "Robots")
	if err := makeMove(t, g, 0, moveData{Action: "target_player", TargetedPlayer: 1, Suit: 0}); err != nil {
		t.Fatalf("target_player: %v", err)
	}
	no := false
	if err := makeMove(t, g, 1, moveData{Action: "respond_to_target", Response: &no}); err != nil {
		t.Fatalf("respond_to_target: %v", err)
	}
	if g.logic.phase != phaseClaimWin {
		t.Fatalf("expected claim_win phase, got %s", g.logic.phase)
	}
}

func TestClaimOwnSuitWins(t *testing.T) {
	g := newGame(t, 3)
	advanceToClaimWin(t, g)

	// Force player 0 to have all 4 of suit 0.
	hand := g.logic.currentHands[0]
	hand.declaredCards[0] = 4
	hand.declaredCards[unknownSuit] = 0
	hand.inferredCards[0] = 4
	hand.inferredCards[unknownSuit] = 0

	if err := makeMove(t, g, 0, moveData{Action: "claim_own_suit", Suit: 0}); err != nil {
		t.Fatalf("claim_own_suit: %v", err)
	}
	if g.logic.winner == nil || *g.logic.winner != 0 {
		t.Errorf("expected player 0 to win, got winner=%v", g.logic.winner)
	}
	if g.logic.phase != phaseFinished {
		t.Errorf("expected finished phase, got %s", g.logic.phase)
	}
	if g.GetGameStatus() != domain.FinishedGameStatus {
		t.Errorf("expected FinishedGameStatus, got %q", g.GetGameStatus())
	}
}

func TestClaimOwnSuitContradiction(t *testing.T) {
	g := newGame(t, 3)
	advanceToClaimWin(t, g)

	// Player 0 has only 1 inferred card of suit 0, claiming all 4 is a contradiction.
	before := g.logic.contradictionCount[0]
	if err := makeMove(t, g, 0, moveData{Action: "claim_own_suit", Suit: 0}); err != nil {
		t.Fatalf("claim_own_suit: %v", err)
	}
	if g.logic.contradictionCount[0] != before+1 {
		t.Errorf("expected contradiction count to increase")
	}
	// Game continues — it's player 1's turn now.
	if g.logic.phase != phaseTargetPlayer {
		t.Errorf("expected target_player phase after contradiction, got %s", g.logic.phase)
	}
	if g.logic.currentPlayer != 1 {
		t.Errorf("expected current player=1, got %d", g.logic.currentPlayer)
	}
}

func TestPlayerRunsOutOfCardsIsSkipped(t *testing.T) {
	// Test advanceTurn → updatePlayersOut → advanceCurrentPlayer at the logic level.
	// We bypass the solver by directly manipulating the hand state and calling advanceTurn.
	l := newQuantumLogic(3)

	// Zero player 1's cards directly (they "gave away" all their cards).
	for k := range l.currentHands[1].declaredCards {
		l.currentHands[1].declaredCards[k] = 0
	}
	for k := range l.currentHands[1].inferredCards {
		l.currentHands[1].inferredCards[k] = 0
	}

	// Place the game at claim_win for player 0, then advance.
	l.phase = phaseClaimWin
	l.currentPlayer = 0
	l.advanceTurn()

	if !l.playersOut[1] {
		t.Error("expected player 1 to be out")
	}
	// advanceTurn from player 0 → next non-out player is 2 (1 is skipped).
	if l.currentPlayer != 2 {
		t.Errorf("expected current player=2, got %d", l.currentPlayer)
	}
	if l.phase != phaseTargetPlayer {
		t.Errorf("expected target_player phase, got %s", l.phase)
	}
}

func TestTargetPlayerWithoutSuitNameRejected(t *testing.T) {
	g := newGame(t, 3)
	setSuit(t, g, 0, "Dragons")
	// Player 1 has not set a suit name yet.
	setSuit(t, g, 2, "Robots")

	err := makeMove(t, g, 0, moveData{Action: "target_player", TargetedPlayer: 1, Suit: 0})
	if err == nil {
		t.Error("expected error when targeting player without suit name")
	}
}

func TestRespondToTargetContradictionLogged(t *testing.T) {
	g := newGame(t, 3)
	setSuit(t, g, 0, "Dragons")
	setSuit(t, g, 1, "Unicorns")
	setSuit(t, g, 2, "Robots")

	// Player 0 targets player 1 for suit 0.
	if err := makeMove(t, g, 0, moveData{Action: "target_player", TargetedPlayer: 1, Suit: 0}); err != nil {
		t.Fatalf("target_player: %v", err)
	}

	// Mark player 1 as definitely not having suit 0 (create the contradiction condition).
	g.logic.currentHands[1].inferredCards[0] = 0
	g.logic.currentHands[1].doesNotHaveSuit[0] = true

	// Player 1 says "yes" — but they can't have suit 0: contradiction.
	yes := true
	if err := makeMove(t, g, 1, moveData{Action: "respond_to_target", Response: &yes}); err != nil {
		t.Fatalf("respond_to_target should not error (contradiction is handled): %v", err)
	}

	// The last log entry should record the contradiction, not success.
	last := g.gameLog[len(g.gameLog)-1]
	if last.Outcome != outcomeContradictionContinue {
		t.Errorf("expected contradiction_continue outcome, got %q", last.Outcome)
	}
}

func TestGetPublicStateDoesNotLeakPlayerHands(t *testing.T) {
	g := newGame(t, 3)
	setSuit(t, g, 0, "Dragons")
	setSuit(t, g, 1, "Unicorns")
	setSuit(t, g, 2, "Robots")

	raw := g.GetPublicState()
	var state publicState
	if err := json.Unmarshal(raw, &state); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	// Without hint (public view uses hintNone), hands should only show total_cards.
	for p := 0; p < 3; p++ {
		hand := state.CurrentHands[p]
		if hand.TotalCards != 4 {
			t.Errorf("player %d: expected 4 total cards, got %d", p, hand.TotalCards)
		}
		if _, hasUnknown := hand.Suits[unknownSuit]; !hasUnknown {
			t.Errorf("player %d: expected only unknown suit in public view", p)
		}
		for s := 0; s < 3; s++ {
			if _, hasSuit := hand.Suits[s]; hasSuit {
				t.Errorf("player %d suit %d: should not appear in public view", p, s)
			}
		}
	}
}
