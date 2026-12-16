package quantum

import "fmt"

const (
	unknownSuit     = -1
	cardsPerSuit    = 4
	defaultHandSize = 4

	hintNone  = 0
	hintTrack = 1
	hintFull  = 2
)

// HandState is the serialisable view of a player's hand at a given hint level.
type HandState struct {
	TotalCards      int         `json:"total_cards"`
	Suits           map[int]int `json:"suits"`
	DoesNotHaveSuit []int       `json:"does_not_have_suit"`
}

// QuantumHand tracks card knowledge for one player.
//
// declaredCards holds what the player has explicitly revealed through their
// own actions (requesting, receiving, giving). inferredCards holds what can
// be deduced from all players' actions via constraint propagation.
type QuantumHand struct {
	numberOfPlayers int
	// What the player has explicitly revealed through their own actions.
	declaredCards map[int]int // includes unknownSuit = -1
	// What can be deduced from everyone's actions.
	inferredCards   map[int]int // includes unknownSuit = -1
	doesNotHaveSuit map[int]bool
}

func newQuantumHand(numberOfPlayers int) *QuantumHand {
	declared := make(map[int]int, numberOfPlayers+1)
	inferred := make(map[int]int, numberOfPlayers+1)
	for s := 0; s < numberOfPlayers; s++ {
		declared[s] = 0
		inferred[s] = 0
	}
	declared[unknownSuit] = defaultHandSize
	inferred[unknownSuit] = defaultHandSize
	return &QuantumHand{
		numberOfPlayers: numberOfPlayers,
		declaredCards:   declared,
		inferredCards:   inferred,
		doesNotHaveSuit: make(map[int]bool),
	}
}

func (h *QuantumHand) totalCards() int {
	total := 0
	for _, count := range h.declaredCards {
		total += count
	}
	return total
}

// bounds returns [lower, upper] for suit s, based on inferred state.
func (h *QuantumHand) bounds(suit int) (int, int) {
	if h.doesNotHaveSuit[suit] {
		return 0, 0
	}
	lb := h.inferredCards[suit]
	ub := lb + max(0, h.inferredCards[unknownSuit])
	if ub > cardsPerSuit {
		ub = cardsPerSuit
	}
	return lb, ub
}

func (h *QuantumHand) deepCopy() *QuantumHand {
	dc := make(map[int]int, len(h.declaredCards))
	for k, v := range h.declaredCards {
		dc[k] = v
	}
	ic := make(map[int]int, len(h.inferredCards))
	for k, v := range h.inferredCards {
		ic[k] = v
	}
	dns := make(map[int]bool, len(h.doesNotHaveSuit))
	for k, v := range h.doesNotHaveSuit {
		dns[k] = v
	}
	return &QuantumHand{
		numberOfPlayers: h.numberOfPlayers,
		declaredCards:   dc,
		inferredCards:   ic,
		doesNotHaveSuit: dns,
	}
}

// addCard records receiving a card of the given suit.
func (h *QuantumHand) addCard(suit int) error {
	if suit < 0 || suit >= h.numberOfPlayers {
		return errGame("invalid suit")
	}
	h.declaredCards[suit]++
	h.inferredCards[suit]++
	return nil
}

// removeCard records giving away a card of the given suit.
func (h *QuantumHand) removeCard(suit int) error {
	if suit < 0 || suit >= h.numberOfPlayers {
		return errGame("invalid suit")
	}
	if h.doesNotHaveSuit[suit] {
		return fmt.Errorf("cannot remove suit %d: %w", suit, errContradiction)
	}
	// Remove from inferred first.
	if h.inferredCards[suit] > 0 {
		h.inferredCards[suit]--
	} else if h.inferredCards[unknownSuit] > 0 {
		h.inferredCards[unknownSuit]--
	} else {
		return fmt.Errorf("no cards available for suit %d: %w", suit, errContradiction)
	}
	// Remove from declared.
	if h.declaredCards[suit] > 0 {
		h.declaredCards[suit]--
	} else {
		h.declaredCards[unknownSuit]--
	}
	h.refreshDoesNotHave()
	return nil
}

// requestSuit records that the player asked for a suit (must have ≥1).
func (h *QuantumHand) requestSuit(suit int) error {
	if suit < 0 || suit >= h.numberOfPlayers {
		return errGame("invalid suit")
	}
	if h.doesNotHaveSuit[suit] {
		return fmt.Errorf("cannot request suit %d: %w", suit, errContradiction)
	}
	if h.inferredCards[suit] == 0 {
		if h.inferredCards[unknownSuit] == 0 {
			return fmt.Errorf("no capacity to request suit %d: %w", suit, errContradiction)
		}
		h.inferredCards[suit] = 1
		h.inferredCards[unknownSuit]--
	}
	if h.declaredCards[suit] == 0 {
		h.declaredCards[suit] = 1
		h.declaredCards[unknownSuit]--
	}
	h.refreshDoesNotHave()
	return nil
}

// markDoesNotHave records that the player has no cards of this suit.
func (h *QuantumHand) markDoesNotHave(suit int) error {
	if suit < 0 || suit >= h.numberOfPlayers {
		return errGame("invalid suit")
	}
	if h.doesNotHaveSuit[suit] {
		return nil
	}
	if h.inferredCards[suit] > 0 {
		return fmt.Errorf("player has inferred cards for suit %d: %w", suit, errContradiction)
	}
	h.doesNotHaveSuit[suit] = true
	return nil
}

// updateInferred propagates new minimum requirements from the solver.
func (h *QuantumHand) updateInferred(inferred map[int]int) {
	for k, v := range inferred {
		h.inferredCards[k] = v
	}
}

// winningSuits returns suits where this player has all 4 cards.
func (h *QuantumHand) winningSuits() []int {
	var out []int
	for s := 0; s < h.numberOfPlayers; s++ {
		if h.inferredCards[s] >= cardsPerSuit {
			out = append(out, s)
		}
	}
	return out
}

func (h *QuantumHand) isFullyDetermined() bool {
	return h.inferredCards[unknownSuit] == 0
}

// isCorrectClaim checks if claimed matches the fully-determined inferred state.
func (h *QuantumHand) isCorrectClaim(claimed map[int]int) bool {
	if !h.isFullyDetermined() {
		return false
	}
	for s := 0; s < h.numberOfPlayers; s++ {
		if claimed[s] != h.inferredCards[s] {
			return false
		}
	}
	return true
}

// export returns the hand state at the given hint level.
func (h *QuantumHand) export(hintLevel int) HandState {
	switch hintLevel {
	case hintTrack:
		suits := make(map[int]int, h.numberOfPlayers+1)
		for k, v := range h.declaredCards {
			suits[k] = v
		}
		return HandState{
			TotalCards:      h.totalCards(),
			Suits:           suits,
			DoesNotHaveSuit: suitSet(h.doesNotHaveSuit),
		}
	case hintFull:
		suits := make(map[int]int, h.numberOfPlayers+1)
		for k, v := range h.inferredCards {
			suits[k] = v
		}
		return HandState{
			TotalCards:      h.totalCards(),
			Suits:           suits,
			DoesNotHaveSuit: suitSet(h.doesNotHaveSuit),
		}
	default: // hintNone
		return HandState{
			TotalCards:      h.totalCards(),
			Suits:           map[int]int{unknownSuit: h.totalCards()},
			DoesNotHaveSuit: []int{},
		}
	}
}

// refreshDoesNotHave updates doesNotHaveSuit when declaredCards has no unknowns.
func (h *QuantumHand) refreshDoesNotHave() {
	if h.declaredCards[unknownSuit] != 0 {
		return
	}
	for s := 0; s < h.numberOfPlayers; s++ {
		if h.declaredCards[s] == 0 {
			h.doesNotHaveSuit[s] = true
		}
	}
}

func suitSet(m map[int]bool) []int {
	var out []int
	for k, v := range m {
		if v {
			out = append(out, k)
		}
	}
	return out
}
