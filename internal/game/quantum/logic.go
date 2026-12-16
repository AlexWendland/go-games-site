package quantum

import "fmt"

const (
	phaseTargetPlayer = "target_player"
	phaseResponse     = "response"
	phaseClaimWin     = "claim_win"
	phaseFinished     = "finished"
)

type logOutcome string

const (
	outcomeSuccess               logOutcome = "success"
	outcomeWon                   logOutcome = "won"
	outcomeContradictionContinue logOutcome = "contradiction_continue"
	outcomeContradictionReverted logOutcome = "contradiction_reverted"
)

// LogEntry records one player action.
type LogEntry struct {
	Player       int        `json:"player"`
	FunctionCall string     `json:"function_call"`
	Parameters   any        `json:"parameters"`
	Outcome      logOutcome `json:"outcome"`
	MoveNumber   int        `json:"move_number"`
}

// quantumLogic runs the core state machine for Quantum Go Fish.
type quantumLogic struct {
	numberOfPlayers     int
	currentHands        map[int]*QuantumHand
	winner              *int
	currentTargetPlayer *int
	currentTargetSuit   *int
	phase               string
	moveNumber          int
	currentPlayer       int
	playersOut          map[int]bool
	contradictionCount  map[int]int
}

func newQuantumLogic(numberOfPlayers int) *quantumLogic {
	hands := make(map[int]*QuantumHand, numberOfPlayers)
	for p := 0; p < numberOfPlayers; p++ {
		hands[p] = newQuantumHand(numberOfPlayers)
	}
	return &quantumLogic{
		numberOfPlayers:    numberOfPlayers,
		currentHands:       hands,
		phase:              phaseTargetPlayer,
		moveNumber:         1,
		currentPlayer:      0,
		playersOut:         make(map[int]bool),
		contradictionCount: make(map[int]int),
	}
}

func (l *quantumLogic) validatePlayer(player int) error {
	if player < 0 || player >= l.numberOfPlayers {
		return errGame(fmt.Sprintf("invalid player %d", player))
	}
	return nil
}

func (l *quantumLogic) validateSuit(suit int) error {
	if suit < 0 || suit >= l.numberOfPlayers {
		return errGame(fmt.Sprintf("invalid suit %d", suit))
	}
	return nil
}

// checkChangedState runs the solver on a hypothetical hand change.
func (l *quantumLogic) checkChangedState(changes map[int]*QuantumHand) (solutionResult, error) {
	testHands := make(map[int]*QuantumHand, l.numberOfPlayers)
	for p := 0; p < l.numberOfPlayers; p++ {
		if changed, ok := changes[p]; ok {
			testHands[p] = changed
		} else {
			testHands[p] = l.currentHands[p]
		}
	}
	result := getHandSolution(testHands)
	if !result.hasSolution {
		return solutionResult{}, fmt.Errorf("no valid solution: %w", errContradiction)
	}
	return result, nil
}

// applyStateWithSolution commits hand changes and propagates minimums.
func (l *quantumLogic) applyStateWithSolution(changes map[int]*QuantumHand, sol solutionResult) {
	for p, hand := range changes {
		l.currentHands[p] = hand
	}
	for p, reqs := range sol.minimumRequirements {
		hand := l.currentHands[p]
		inferred := make(map[int]int, l.numberOfPlayers+1)
		for s := 0; s < l.numberOfPlayers; s++ {
			inferred[s] = reqs[s]
		}
		inferred[unknownSuit] = hand.totalCards() - sumInts(reqs)
		if inferred[unknownSuit] < 0 {
			inferred[unknownSuit] = 0
		}
		hand.updateInferred(inferred)
	}
}

func sumInts(m map[int]int) int {
	total := 0
	for _, v := range m {
		total += v
	}
	return total
}

// targetPlayer is called when the active player asks another for a suit.
func (l *quantumLogic) targetPlayer(actingPlayer, targetedPlayer, suit int) error {
	if err := l.validatePlayer(actingPlayer); err != nil {
		return err
	}
	if err := l.validatePlayer(targetedPlayer); err != nil {
		return err
	}
	if err := l.validateSuit(suit); err != nil {
		return err
	}
	if l.phase != phaseTargetPlayer {
		return errGame("not in target_player phase")
	}
	if l.currentPlayer != actingPlayer {
		return errGame("not your turn")
	}
	if targetedPlayer == actingPlayer {
		return errGame("cannot target yourself")
	}
	if l.playersOut[actingPlayer] {
		return errGame("you are out of cards")
	}
	if l.playersOut[targetedPlayer] {
		return fmt.Errorf("targeted player is out: %w", errContradiction)
	}

	newHand := l.currentHands[actingPlayer].deepCopy()
	if err := newHand.requestSuit(suit); err != nil {
		if isContradiction(err) {
			return err
		}
		return errGame(err.Error())
	}

	sol, err := l.checkChangedState(map[int]*QuantumHand{actingPlayer: newHand})
	if err != nil {
		return fmt.Errorf("targeting leads to contradiction: %w", errContradiction)
	}

	l.currentTargetPlayer = &targetedPlayer
	l.currentTargetSuit = &suit
	l.applyStateWithSolution(map[int]*QuantumHand{actingPlayer: newHand}, sol)
	l.phase = phaseResponse
	return nil
}

// respondToTarget is called by the targeted player to say yes/no.
func (l *quantumLogic) respondToTarget(actingPlayer int, response bool) error {
	if err := l.validatePlayer(actingPlayer); err != nil {
		return err
	}
	if l.phase != phaseResponse {
		return errGame("not in response phase")
	}
	if l.currentTargetPlayer == nil || *l.currentTargetPlayer != actingPlayer {
		return errGame("not your turn to respond")
	}
	if l.currentTargetSuit == nil {
		return errGame("no suit targeted")
	}
	suit := *l.currentTargetSuit

	var changes map[int]*QuantumHand
	if response {
		newTargetHand := l.currentHands[actingPlayer].deepCopy()
		if err := newTargetHand.removeCard(suit); err != nil {
			if isContradiction(err) {
				l.contradictionCount[actingPlayer]++
				l.phase = phaseClaimWin
				l.currentTargetPlayer = nil
				l.currentTargetSuit = nil
				return fmt.Errorf("response contradicts state: %w", errContradiction)
			}
			return errGame(err.Error())
		}
		newDestHand := l.currentHands[l.currentPlayer].deepCopy()
		if err := newDestHand.addCard(suit); err != nil {
			return errGame(err.Error())
		}
		changes = map[int]*QuantumHand{actingPlayer: newTargetHand, l.currentPlayer: newDestHand}
	} else {
		newHand := l.currentHands[actingPlayer].deepCopy()
		if err := newHand.markDoesNotHave(suit); err != nil {
			if isContradiction(err) {
				l.contradictionCount[actingPlayer]++
				l.phase = phaseClaimWin
				l.currentTargetPlayer = nil
				l.currentTargetSuit = nil
				return fmt.Errorf("response contradicts state: %w", errContradiction)
			}
			return errGame(err.Error())
		}
		changes = map[int]*QuantumHand{actingPlayer: newHand}
	}

	sol, err := l.checkChangedState(changes)
	if err != nil {
		l.contradictionCount[actingPlayer]++
		l.phase = phaseClaimWin
		l.currentTargetPlayer = nil
		l.currentTargetSuit = nil
		return fmt.Errorf("response contradicts global state: %w", errContradiction)
	}

	l.applyStateWithSolution(changes, sol)
	l.phase = phaseClaimWin
	l.currentTargetPlayer = nil
	l.currentTargetSuit = nil
	return nil
}

// claimNoWin passes on the opportunity to claim victory.
func (l *quantumLogic) claimNoWin(actingPlayer int) error {
	if err := l.validatePlayer(actingPlayer); err != nil {
		return err
	}
	if l.phase != phaseClaimWin {
		return errGame("not in claim_win phase")
	}
	if l.currentPlayer != actingPlayer {
		return errGame("not your turn")
	}
	if l.playersOut[actingPlayer] {
		return errGame("you are out of cards")
	}
	l.advanceTurn()
	return nil
}

// claimOwnSuit claims you own all 4 of a suit.
func (l *quantumLogic) claimOwnSuit(actingPlayer, suit int) error {
	if err := l.validatePlayer(actingPlayer); err != nil {
		return err
	}
	if err := l.validateSuit(suit); err != nil {
		return err
	}
	if l.phase != phaseClaimWin {
		return errGame("not in claim_win phase")
	}
	if l.currentPlayer != actingPlayer {
		return errGame("not your turn")
	}
	if l.playersOut[actingPlayer] {
		return errGame("you are out of cards")
	}

	winning := l.currentHands[actingPlayer].winningSuits()
	for _, ws := range winning {
		if ws == suit {
			l.winner = &actingPlayer
			l.advanceTurn()
			return nil
		}
	}
	// Invalid claim — advance turn as a penalty but mark it as a contradiction.
	l.contradictionCount[actingPlayer]++
	l.advanceTurn()
	return fmt.Errorf("not a winning suit: %w", errContradiction)
}

// claimAllSuitsDetermined claims you know the full allocation.
func (l *quantumLogic) claimAllSuitsDetermined(actingPlayer int, allocation map[int]map[int]int) error {
	if err := l.validatePlayer(actingPlayer); err != nil {
		return err
	}
	if l.phase != phaseClaimWin {
		return errGame("not in claim_win phase")
	}
	if l.currentPlayer != actingPlayer {
		return errGame("not your turn")
	}
	if l.playersOut[actingPlayer] {
		return errGame("you are out of cards")
	}

	for p := 0; p < l.numberOfPlayers; p++ {
		if !l.currentHands[p].isCorrectClaim(allocation[p]) {
			l.contradictionCount[actingPlayer]++
			l.advanceTurn()
			return fmt.Errorf("claim does not match state: %w", errContradiction)
		}
	}

	l.winner = &actingPlayer
	l.advanceTurn()
	return nil
}

// advanceTurn progresses past the claim_win phase to the next turn.
func (l *quantumLogic) advanceTurn() {
	l.moveNumber++
	l.updatePlayersOut()
	if l.phase == phaseFinished {
		return
	}
	l.phase = phaseTargetPlayer
	l.advanceCurrentPlayer()
}

func (l *quantumLogic) updatePlayersOut() {
	for p := 0; p < l.numberOfPlayers; p++ {
		if l.currentHands[p].totalCards() == 0 {
			l.playersOut[p] = true
		}
	}
	remaining := 0
	var lastPlayer int
	for p := 0; p < l.numberOfPlayers; p++ {
		if !l.playersOut[p] {
			remaining++
			lastPlayer = p
		}
	}
	if remaining <= 1 {
		l.phase = phaseFinished
		if remaining == 1 {
			l.winner = &lastPlayer
		}
	}
	if l.winner != nil {
		l.phase = phaseFinished
	}
}

func (l *quantumLogic) advanceCurrentPlayer() {
	start := l.currentPlayer
	for {
		l.currentPlayer = (l.currentPlayer + 1) % l.numberOfPlayers
		if !l.playersOut[l.currentPlayer] {
			break
		}
		if l.currentPlayer == start {
			// All players are out — should have been caught by updatePlayersOut.
			l.phase = phaseFinished
			break
		}
	}
}

// availableMoves returns the moves available for the given player/state/hintLevel.
func (l *quantumLogic) availableMoves(hintLevel int) []any {
	switch l.phase {
	case phaseTargetPlayer:
		hand := l.currentHands[l.currentPlayer].export(hintLevel)
		var suits []any
		for s := 0; s < l.numberOfPlayers; s++ {
			if !contains(hand.DoesNotHaveSuit, s) {
				suits = append(suits, s)
			}
		}
		return suits
	case phaseResponse:
		if l.currentTargetPlayer == nil || l.currentTargetSuit == nil {
			return nil
		}
		hand := l.currentHands[*l.currentTargetPlayer].export(hintLevel)
		suit := *l.currentTargetSuit
		if hand.Suits[suit] > 0 {
			return []any{true}
		}
		canHave := !contains(hand.DoesNotHaveSuit, suit) && hand.Suits[unknownSuit] > 0
		if canHave {
			return []any{true, false}
		}
		return []any{false}
	case phaseClaimWin:
		// doesNotHaveSuit is public knowledge derived from observed actions,
		// so it must be excluded regardless of hint level.
		hand := l.currentHands[l.currentPlayer]
		var suits []any
		for s := 0; s < l.numberOfPlayers; s++ {
			if !hand.doesNotHaveSuit[s] {
				suits = append(suits, s)
			}
		}
		return suits
	}
	return nil
}

func contains(slice []int, val int) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}

// partialState returns the view of the game at a given hint level.
func (l *quantumLogic) partialState(hintLevel int) map[string]any {
	currentHands := make(map[int]HandState, l.numberOfPlayers)
	for p := 0; p < l.numberOfPlayers; p++ {
		currentHands[p] = l.currentHands[p].export(hintLevel)
	}

	playersOut := make([]int, 0)
	for p, out := range l.playersOut {
		if out {
			playersOut = append(playersOut, p)
		}
	}

	return map[string]any{
		"winner":                l.winner,
		"game_state":            l.phase,
		"current_player":        l.currentPlayer,
		"move_number":           l.moveNumber,
		"current_target_player": l.currentTargetPlayer,
		"current_target_suit":   l.currentTargetSuit,
		"current_hands":         currentHands,
		"available_moves":       l.availableMoves(hintLevel),
		"players_are_out":       playersOut,
	}
}
