package wizard

import (
	"math/rand"
	"sort"
)

const (
	phaseBidding   = "bidding"
	phaseTrick     = "trick"
	phaseRoundOver = "round_over"
)

// roundResult holds the outcome for one player in one round.
type roundResult struct {
	Bid       int `json:"bid"`
	TricksWon int `json:"tricks_won"`
	Score     int `json:"score"`
}

// trickRecord holds the outcome of a completed trick.
type trickRecord struct {
	CardsPlayed   map[int]int `json:"cards_played"`
	LeadingPlayer int         `json:"leading_player"`
	LeadingSuit   int         `json:"leading_suit"`
	Winner        int         `json:"winner"`
}

func calculateScore(bid, tricksWon int) int {
	if bid == tricksWon {
		return 20 + 10*tricksWon
	}
	return -10 * abs(bid-tricksWon)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// scoreSheet tracks cumulative round results for all players.
type scoreSheet struct {
	results map[int]map[int]roundResult // results[player][round]
}

func newScoreSheet(numPlayers int) *scoreSheet {
	results := make(map[int]map[int]roundResult, numPlayers)
	for i := range numPlayers {
		results[i] = make(map[int]roundResult)
	}
	return &scoreSheet{results: results}
}

func (s *scoreSheet) addRoundResult(player, roundNum, bid, tricksWon int) {
	s.results[player][roundNum] = roundResult{
		Bid:       bid,
		TricksWon: tricksWon,
		Score:     calculateScore(bid, tricksWon),
	}
}

func (s *scoreSheet) playerScore(player int) int {
	total := 0
	for _, result := range s.results[player] {
		total += result.Score
	}
	return total
}

// biddingRound manages the bidding phase of a round.
type biddingRound struct {
	numPlayers     int
	roundNumber    int
	currentPlayer  int
	startingPlayer int
	trumpSuit      int
	trumpToBeSet   bool
	bids           map[int]int // -1 for no bid yet
}

func newBiddingRound(numPlayers, roundNumber, startingPlayer, trumpSuit int, trumpToBeSet bool) *biddingRound {
	bids := make(map[int]int, numPlayers)
	for i := range numPlayers {
		bids[i] = noCard // noCard (-1) = not yet bid
	}
	return &biddingRound{
		numPlayers:     numPlayers,
		roundNumber:    roundNumber,
		currentPlayer:  startingPlayer,
		startingPlayer: startingPlayer,
		trumpSuit:      trumpSuit,
		trumpToBeSet:   trumpToBeSet,
		bids:           bids,
	}
}

func (b *biddingRound) isBiddingOver() bool {
	for _, bid := range b.bids {
		if bid == noCard {
			return false
		}
	}
	return true
}

func (b *biddingRound) biddingTotal() int {
	total := 0
	for _, bid := range b.bids {
		if bid != noCard {
			total += bid
		}
	}
	return total
}

func (b *biddingRound) numBidsDone() int {
	count := 0
	for _, bid := range b.bids {
		if bid != noCard {
			count++
		}
	}
	return count
}

func (b *biddingRound) isLastPlayerToBid() bool {
	return b.numBidsDone() == b.numPlayers-1
}

func (b *biddingRound) validBids(player int) []int {
	if b.isBiddingOver() || player != b.currentPlayer {
		return nil
	}
	bids := make([]int, b.roundNumber+1)
	for i := range bids {
		bids[i] = i
	}
	if b.roundNumber <= 3 {
		return bids
	}
	if !b.isLastPlayerToBid() {
		return bids
	}
	excluded := b.roundNumber - b.biddingTotal()
	if excluded < 0 || excluded > b.roundNumber {
		return bids
	}
	filtered := make([]int, 0, len(bids))
	for _, bid := range bids {
		if bid != excluded {
			filtered = append(filtered, bid)
		}
	}
	return filtered
}

func (b *biddingRound) setBid(player, bid, setSuit int) error {
	if b.isBiddingOver() {
		return errGame("bidding phase is already complete")
	}
	if player != b.currentPlayer {
		return errGame("not this player's turn to bid")
	}
	if bid < 0 || bid > b.roundNumber {
		return errGame("invalid bid: must be between 0 and round number")
	}
	if b.trumpToBeSet {
		if setSuit < -1 || setSuit > 3 {
			return errGame("invalid suit: must be between -1 and 3")
		}
		b.trumpSuit = setSuit
		b.trumpToBeSet = false
	} else if setSuit != 5 {
		return errGame("player cannot set suit at this time")
	}
	if b.isLastPlayerToBid() && b.roundNumber > 3 {
		if b.biddingTotal()+bid == b.roundNumber {
			return errGame("total bids cannot sum to the round number after round 3")
		}
	}
	b.bids[player] = bid
	b.currentPlayer = (b.currentPlayer + 1) % b.numPlayers
	return nil
}

// trick manages a single trick being played.
type trick struct {
	numPlayers           int
	cardsPlayed          map[int]int // -1 = not played yet
	leadingPlayer        int
	currentPlayer        int
	trumpSuit            int
	leadingSuit          int
	leadingSuitStillPlay bool // true until a suited card sets the leading suit
	winner               int  // -1 until trick is complete
}

func newTrick(numPlayers, leadingPlayer, trumpSuit int) *trick {
	cards := make(map[int]int, numPlayers)
	for i := range numPlayers {
		cards[i] = noCard
	}
	return &trick{
		numPlayers:           numPlayers,
		cardsPlayed:          cards,
		leadingPlayer:        leadingPlayer,
		currentPlayer:        leadingPlayer,
		trumpSuit:            trumpSuit,
		leadingSuit:          noSuit,
		leadingSuitStillPlay: true,
		winner:               noCard,
	}
}

func (t *trick) playableCards(hand []int, player int) []int {
	if t.cardsPlayed[player] != noCard {
		return nil
	}
	if t.leadingSuit == noSuit {
		return append([]int(nil), hand...)
	}
	hasLeadingSuit := false
	for _, card := range hand {
		if cardHasSuit(card) && getCardSuit(card) == t.leadingSuit {
			hasLeadingSuit = true
			break
		}
	}
	if !hasLeadingSuit {
		return append([]int(nil), hand...)
	}
	var result []int
	for _, card := range hand {
		if !cardHasSuit(card) || getCardSuit(card) == t.leadingSuit {
			result = append(result, card)
		}
	}
	return result
}

func (t *trick) playCard(player, card int, hand []int) error {
	if player != t.currentPlayer {
		return errGame("not this player's turn to play a card")
	}
	if t.winner != noCard {
		return errGame("trick is already over")
	}
	inHand := false
	for _, c := range hand {
		if c == card {
			inHand = true
			break
		}
	}
	if !inHand {
		return errGame("player does not have that card")
	}
	playable := t.playableCards(hand, player)
	cardOK := false
	for _, c := range playable {
		if c == card {
			cardOK = true
			break
		}
	}
	if !cardOK {
		return errGame("card is not playable")
	}
	t.cardsPlayed[player] = card
	t.currentPlayer = (t.currentPlayer + 1) % t.numPlayers
	t.updateLeadingSuit(card)
	if t.currentPlayer == t.leadingPlayer {
		t.winner = t.determineWinner()
	}
	return nil
}

func (t *trick) updateLeadingSuit(card int) {
	if !t.leadingSuitStillPlay {
		return
	}
	if cardHasSuit(card) {
		t.leadingSuit = getCardSuit(card)
		t.leadingSuitStillPlay = false
	} else if isWizard(card) {
		t.leadingSuit = noSuit
		t.leadingSuitStillPlay = false
	}
	// Nara: leading suit still to be determined
}

func (t *trick) determineWinner() int {
	var wizards, trumps, leadingSuits []int
	for player, card := range t.cardsPlayed {
		switch {
		case isWizard(card):
			wizards = append(wizards, player)
		case cardHasSuit(card) && getCardSuit(card) == t.trumpSuit:
			trumps = append(trumps, player)
		case cardHasSuit(card) && getCardSuit(card) == t.leadingSuit:
			leadingSuits = append(leadingSuits, player)
		}
	}
	if len(wizards) > 0 {
		// First wizard played wins (player closest to leading player in turn order)
		best := wizards[0]
		for _, p := range wizards[1:] {
			if relPos(p, t.leadingPlayer, t.numPlayers) < relPos(best, t.leadingPlayer, t.numPlayers) {
				best = p
			}
		}
		return best
	}
	if len(trumps) > 0 {
		return highestCard(trumps, t.cardsPlayed)
	}
	if len(leadingSuits) > 0 {
		return highestCard(leadingSuits, t.cardsPlayed)
	}
	return t.leadingPlayer
}

func relPos(player, leadingPlayer, numPlayers int) int {
	return (player - leadingPlayer + numPlayers) % numPlayers
}

func highestCard(players []int, cards map[int]int) int {
	best := players[0]
	for _, p := range players[1:] {
		if getCardValue(cards[p]) > getCardValue(cards[best]) {
			best = p
		}
	}
	return best
}

func (t *trick) getRecord() trickRecord {
	played := make(map[int]int, len(t.cardsPlayed))
	for k, v := range t.cardsPlayed {
		played[k] = v
	}
	return trickRecord{
		CardsPlayed:   played,
		LeadingPlayer: t.leadingPlayer,
		LeadingSuit:   t.leadingSuit,
		Winner:        t.winner,
	}
}

// gameRound manages one full round: dealing, bidding, and tricks.
type gameRound struct {
	numPlayers        int
	roundNumber       int
	playerHands       map[int][]int
	trumpCard         int
	trumpSuit         int
	phase             string
	bidding           *biddingRound
	trickRecords      []trickRecord
	currentTrick      *trick
	playerStartTricks int
}

func newGameRound(numPlayers, roundNumber, playerStartingTricks, firstBiddingPlayer int, rng *rand.Rand) *gameRound {
	r := &gameRound{
		numPlayers:        numPlayers,
		roundNumber:       roundNumber,
		playerHands:       make(map[int][]int, numPlayers),
		trumpCard:         noCard,
		trumpSuit:         noSuit,
		phase:             phaseBidding,
		playerStartTricks: playerStartingTricks,
	}
	r.dealCards(rng)
	r.bidding = newBiddingRound(numPlayers, roundNumber, firstBiddingPlayer, r.trumpSuit, isWizard(r.trumpCard))
	return r
}

func (r *gameRound) dealCards(rng *rand.Rand) {
	all := make([]int, totalCards)
	for i := range all {
		all[i] = i
	}
	rng.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	pos := 0
	for i := range r.numPlayers {
		r.playerHands[i] = append([]int(nil), all[pos:pos+r.roundNumber]...)
		pos += r.roundNumber
	}
	if pos < totalCards {
		r.trumpCard = all[pos]
		r.trumpSuit = getCardSuit(r.trumpCard)
		if r.trumpSuit == noSuit {
			r.trumpSuit = noSuit
		}
	}
}

func (r *gameRound) setBid(player, bid, setSuit int) error {
	if r.phase != phaseBidding {
		return errGame("not in bidding phase")
	}
	if err := r.bidding.setBid(player, bid, setSuit); err != nil {
		return err
	}
	if r.bidding.isBiddingOver() {
		r.trumpSuit = r.bidding.trumpSuit
		r.currentTrick = newTrick(r.numPlayers, r.playerStartTricks, r.trumpSuit)
		r.phase = phaseTrick
	}
	return nil
}

func (r *gameRound) playCard(player, card int) error {
	if r.phase != phaseTrick || r.currentTrick == nil {
		return errGame("not in trick phase")
	}
	if err := r.currentTrick.playCard(player, card, r.playerHands[player]); err != nil {
		return err
	}
	r.removeCardFromHand(player, card)
	if r.currentTrick.winner != noCard {
		r.trickRecords = append(r.trickRecords, r.currentTrick.getRecord())
		if len(r.trickRecords) == r.roundNumber {
			r.phase = phaseRoundOver
			return nil
		}
		winner := r.trickRecords[len(r.trickRecords)-1].Winner
		r.currentTrick = newTrick(r.numPlayers, winner, r.trumpSuit)
	}
	return nil
}

func (r *gameRound) removeCardFromHand(player, card int) {
	hand := r.playerHands[player]
	for i, c := range hand {
		if c == card {
			r.playerHands[player] = append(hand[:i], hand[i+1:]...)
			return
		}
	}
}

func (r *gameRound) sortedHand(player int) []int {
	hand := append([]int(nil), r.playerHands[player]...)
	sort.Ints(hand)
	return hand
}

func (r *gameRound) playableCards(player int) []int {
	if r.phase != phaseTrick || r.currentTrick == nil {
		return nil
	}
	return r.currentTrick.playableCards(r.playerHands[player], player)
}

func (r *gameRound) validBids(player int) []int {
	return r.bidding.validBids(player)
}

func (r *gameRound) currentPlayer() int {
	switch r.phase {
	case phaseBidding:
		return r.bidding.currentPlayer
	case phaseTrick:
		if r.currentTrick != nil {
			return r.currentTrick.currentPlayer
		}
	}
	return noCard
}

func (r *gameRound) currentTrickNumber() int {
	return len(r.trickRecords) + 1
}

func (r *gameRound) currentLeadingPlayer() int {
	switch r.phase {
	case phaseBidding:
		return r.playerStartTricks
	case phaseTrick:
		if r.currentTrick != nil {
			return r.currentTrick.leadingPlayer
		}
	}
	return noCard
}

func (r *gameRound) trickCount() map[int]int {
	count := make(map[int]int, r.numPlayers)
	for i := range r.numPlayers {
		count[i] = 0
	}
	for _, rec := range r.trickRecords {
		count[rec.Winner]++
	}
	return count
}

func (r *gameRound) currentTrickCards() map[int]int {
	if r.phase != phaseTrick || r.currentTrick == nil {
		return nil
	}
	return r.currentTrick.cardsPlayed
}

func (r *gameRound) bids() map[int]int {
	return r.bidding.bids
}

func (r *gameRound) nextStartingPlayer() int {
	if len(r.trickRecords) == 0 {
		return r.playerStartTricks
	}
	return r.trickRecords[len(r.trickRecords)-1].Winner
}

// wizardLogic is the top-level game logic.
type wizardLogic struct {
	numPlayers     int
	currentRound   int
	startingPlayer int
	sheet          *scoreSheet
	round          *gameRound
	rng            *rand.Rand
}

func newWizardLogic(numPlayers int, rng *rand.Rand) (*wizardLogic, error) {
	if numPlayers < 3 || numPlayers > 6 {
		return nil, errGame("number of players must be between 3 and 6")
	}
	startingPlayer := rng.Intn(numPlayers)
	w := &wizardLogic{
		numPlayers:     numPlayers,
		currentRound:   1,
		startingPlayer: startingPlayer,
		sheet:          newScoreSheet(numPlayers),
		rng:            rng,
	}
	w.round = newGameRound(numPlayers, 1, startingPlayer, startingPlayer, rng)
	return w, nil
}

func (w *wizardLogic) numRounds() int { return 60 / w.numPlayers }

func (w *wizardLogic) isGameOver() bool { return w.currentRound > w.numRounds() }

func (w *wizardLogic) winners() []int {
	if !w.isGameOver() {
		return nil
	}
	scores := w.currentScores()
	best := noCard
	for _, score := range scores {
		if score > best {
			best = score
		}
	}
	var result []int
	for player, score := range scores {
		if score == best {
			result = append(result, player)
		}
	}
	sort.Ints(result)
	return result
}

func (w *wizardLogic) currentScores() map[int]int {
	scores := make(map[int]int, w.numPlayers)
	for i := range w.numPlayers {
		scores[i] = w.sheet.playerScore(i)
	}
	return scores
}

func (w *wizardLogic) setBid(player, bid, setSuit int) error {
	if err := w.round.setBid(player, bid, setSuit); err != nil {
		return err
	}
	// Round 1 special case: players can't see their own card, play is automatic.
	if w.round.phase == phaseTrick && w.currentRound == 1 {
		w.playRoundOne()
	}
	return nil
}

func (w *wizardLogic) playRoundOne() {
	for range w.numPlayers {
		player := w.round.currentPlayer()
		hand := w.round.playerHands[player]
		if len(hand) == 0 {
			break
		}
		if err := w.round.playCard(player, hand[0]); err != nil {
			break
		}
	}
	if w.round.phase == phaseRoundOver {
		w.finaliseRound()
		w.startNewRound()
	}
}

func (w *wizardLogic) playCard(player, card int) error {
	if err := w.round.playCard(player, card); err != nil {
		return err
	}
	if w.round.phase == phaseRoundOver {
		w.finaliseRound()
		w.startNewRound()
	}
	return nil
}

func (w *wizardLogic) finaliseRound() {
	bids := w.round.bids()
	tricks := w.round.trickCount()
	for i := range w.numPlayers {
		w.sheet.addRoundResult(i, w.currentRound, bids[i], tricks[i])
	}
}

func (w *wizardLogic) startNewRound() {
	w.currentRound++
	if w.isGameOver() {
		return
	}
	nextTrickStarter := w.round.nextStartingPlayer()
	firstBidder := (w.startingPlayer + w.currentRound - 1) % w.numPlayers
	w.round = newGameRound(w.numPlayers, w.currentRound, nextTrickStarter, firstBidder, w.rng)
}
