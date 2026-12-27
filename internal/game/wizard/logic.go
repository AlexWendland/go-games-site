package wizard

import (
	"maps"
	"math/rand"
	"slices"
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
	for player := range numPlayers {
		results[player] = make(map[int]roundResult)
	}
	return &scoreSheet{results: results}
}

func (s *scoreSheet) addRoundResult(player, roundNumber, bid, tricksWon int) {
	s.results[player][roundNumber] = roundResult{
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

// roundSetup describes who starts a round and which house rules affect it.
type roundSetup struct {
	numPlayers         int
	roundNumber        int
	firstTrickLeader   int
	firstBidder        int
	bidTotalRestricted bool
}

// biddingRound manages the bidding phase of a round.
type biddingRound struct {
	numPlayers         int
	roundNumber        int
	currentPlayer      int
	startingPlayer     int
	trumpToBeSet       bool
	bidTotalRestricted bool
	bids               map[int]int // noCard until the player has bid
}

// newBiddingRound starts bidding for a round. trumpToBeSet means the dealer must choose
// the trump suit before anyone bids.
func newBiddingRound(setup roundSetup, trumpToBeSet bool) *biddingRound {
	bids := make(map[int]int, setup.numPlayers)
	for player := range setup.numPlayers {
		bids[player] = noCard
	}
	return &biddingRound{
		numPlayers:         setup.numPlayers,
		roundNumber:        setup.roundNumber,
		currentPlayer:      setup.firstBidder,
		startingPlayer:     setup.firstBidder,
		trumpToBeSet:       trumpToBeSet,
		bidTotalRestricted: setup.bidTotalRestricted,
		bids:               bids,
	}
}

// dealer is the player to the right of the first bidder.
func (b *biddingRound) dealer() int {
	return (b.startingPlayer - 1 + b.numPlayers) % b.numPlayers
}

// playerToAct is the dealer while they still have to choose trump, otherwise the next bidder.
func (b *biddingRound) playerToAct() int {
	if b.trumpToBeSet {
		return b.dealer()
	}
	return b.currentPlayer
}

// forbiddenLastBid returns the bid the last bidder may not make under the bid-total house rule,
// and false when no bid is forbidden.
func (b *biddingRound) forbiddenLastBid() (int, bool) {
	if !b.bidTotalRestricted || b.roundNumber <= 3 || !b.isLastPlayerToBid() {
		return 0, false
	}
	return b.roundNumber - b.biddingTotal(), true
}

func (b *biddingRound) isBiddingOver() bool {
	return b.numBidsDone() == b.numPlayers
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
	if b.isBiddingOver() || b.trumpToBeSet || player != b.currentPlayer {
		return nil
	}
	forbidden, hasForbidden := b.forbiddenLastBid()
	bids := make([]int, 0, b.roundNumber+1)
	for bid := range b.roundNumber + 1 {
		if hasForbidden && bid == forbidden {
			continue
		}
		bids = append(bids, bid)
	}
	return bids
}

func (b *biddingRound) setBid(player, bid int) error {
	if b.isBiddingOver() {
		return errGame("bidding phase is already complete")
	}
	if b.trumpToBeSet {
		return errGame("the dealer must choose the trump suit before bidding")
	}
	if player != b.currentPlayer {
		return errGame("not this player's turn to bid")
	}
	if bid < 0 || bid > b.roundNumber {
		return errGame("invalid bid: must be between 0 and round number")
	}
	if forbidden, hasForbidden := b.forbiddenLastBid(); hasForbidden && bid == forbidden {
		return errGame("total bids cannot sum to the round number after round 3")
	}
	b.bids[player] = bid
	b.currentPlayer = (b.currentPlayer + 1) % b.numPlayers
	return nil
}

// markTrumpChosen records that the dealer has chosen trump, so bidding can start.
func (b *biddingRound) markTrumpChosen(player int) error {
	if !b.trumpToBeSet {
		return errGame("the trump suit does not need choosing")
	}
	if player != b.dealer() {
		return errGame("only the dealer can choose the trump suit")
	}
	b.trumpToBeSet = false
	return nil
}

// trick manages a single trick being played.
type trick struct {
	numPlayers      int
	cardsPlayed     map[int]int // noCard until the player has played
	leadingPlayer   int
	currentPlayer   int
	trumpSuit       int
	leadingSuit     int
	leadingSuitOpen bool // true until a number card or Wizard decides what must be followed
	winner          int  // noCard until the trick is complete
}

func newTrick(numPlayers, leadingPlayer, trumpSuit int) *trick {
	cards := make(map[int]int, numPlayers)
	for player := range numPlayers {
		cards[player] = noCard
	}
	return &trick{
		numPlayers:      numPlayers,
		cardsPlayed:     cards,
		leadingPlayer:   leadingPlayer,
		currentPlayer:   leadingPlayer,
		trumpSuit:       trumpSuit,
		leadingSuit:     noSuit,
		leadingSuitOpen: true,
		winner:          noCard,
	}
}

func (t *trick) playableCards(hand []int, player int) []int {
	if t.cardsPlayed[player] != noCard {
		return nil
	}
	followsSuit := func(card int) bool { return getCardSuit(card) == t.leadingSuit }
	if t.leadingSuit == noSuit || !slices.ContainsFunc(hand, followsSuit) {
		return slices.Clone(hand)
	}
	var playable []int
	for _, card := range hand {
		if !cardHasSuit(card) || followsSuit(card) {
			playable = append(playable, card)
		}
	}
	return playable
}

func (t *trick) playCard(player, card int, hand []int) error {
	if player != t.currentPlayer {
		return errGame("not this player's turn to play a card")
	}
	if t.winner != noCard {
		return errGame("trick is already over")
	}
	if !slices.Contains(hand, card) {
		return errGame("player does not have that card")
	}
	if !slices.Contains(t.playableCards(hand, player), card) {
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

// updateLeadingSuit sets the suit to follow from the first number card. A Jester leaves it
// open for the next card; a Wizard closes it with no suit, so anything may be played.
func (t *trick) updateLeadingSuit(card int) {
	if !t.leadingSuitOpen || isJester(card) {
		return
	}
	t.leadingSuit = getCardSuit(card)
	t.leadingSuitOpen = false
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
		return t.firstInTurnOrder(wizards)
	}
	if len(trumps) > 0 {
		return highestCard(trumps, t.cardsPlayed)
	}
	if len(leadingSuits) > 0 {
		return highestCard(leadingSuits, t.cardsPlayed)
	}
	return t.leadingPlayer
}

// firstInTurnOrder returns whichever of players played earliest in this trick.
func (t *trick) firstInTurnOrder(players []int) int {
	turnsAfterLeader := func(player int) int {
		return (player - t.leadingPlayer + t.numPlayers) % t.numPlayers
	}
	return slices.MinFunc(players, func(first, second int) int {
		return turnsAfterLeader(first) - turnsAfterLeader(second)
	})
}

func highestCard(players []int, cards map[int]int) int {
	return slices.MaxFunc(players, func(first, second int) int {
		return getCardValue(cards[first]) - getCardValue(cards[second])
	})
}

func (t *trick) record() trickRecord {
	return trickRecord{
		CardsPlayed:   maps.Clone(t.cardsPlayed),
		LeadingPlayer: t.leadingPlayer,
		LeadingSuit:   t.leadingSuit,
		Winner:        t.winner,
	}
}

// gameRound manages one full round: dealing, bidding, and tricks.
type gameRound struct {
	numPlayers       int
	roundNumber      int
	playerHands      map[int][]int
	trumpCard        int
	trumpSuit        int
	phase            string
	bidding          *biddingRound
	trickRecords     []trickRecord
	currentTrick     *trick
	firstTrickLeader int
}

func newGameRound(setup roundSetup, rng *rand.Rand) *gameRound {
	r := &gameRound{
		numPlayers:       setup.numPlayers,
		roundNumber:      setup.roundNumber,
		playerHands:      make(map[int][]int, setup.numPlayers),
		trumpCard:        noCard,
		trumpSuit:        noSuit,
		phase:            phaseBidding,
		firstTrickLeader: setup.firstTrickLeader,
	}
	r.dealCards(rng)
	r.bidding = newBiddingRound(setup, isWizard(r.trumpCard))
	return r
}

// dealCards deals each player roundNumber cards and turns up the next card to decide trump.
// In the last round no cards are left, so there is no trump.
func (r *gameRound) dealCards(rng *rand.Rand) {
	deck := make([]int, totalCards)
	for card := range deck {
		deck[card] = card
	}
	rng.Shuffle(len(deck), func(first, second int) { deck[first], deck[second] = deck[second], deck[first] })
	for player := range r.numPlayers {
		r.playerHands[player] = slices.Clone(deck[player*r.roundNumber : (player+1)*r.roundNumber])
	}
	dealtCards := r.numPlayers * r.roundNumber
	if dealtCards < totalCards {
		r.trumpCard = deck[dealtCards]
		r.trumpSuit = getCardSuit(r.trumpCard)
	}
}

func (r *gameRound) trumpToBeSet() bool {
	return r.bidding.trumpToBeSet
}

func (r *gameRound) setTrump(player, suit int) error {
	if r.phase != phaseBidding {
		return errGame("not in bidding phase")
	}
	if suit < 0 || suit >= numSuits {
		return errGame("invalid suit: must be between 0 and 3")
	}
	if err := r.bidding.markTrumpChosen(player); err != nil {
		return err
	}
	r.trumpSuit = suit
	return nil
}

func (r *gameRound) setBid(player, bid int) error {
	if r.phase != phaseBidding {
		return errGame("not in bidding phase")
	}
	if err := r.bidding.setBid(player, bid); err != nil {
		return err
	}
	if r.bidding.isBiddingOver() {
		r.currentTrick = newTrick(r.numPlayers, r.firstTrickLeader, r.trumpSuit)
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
	if r.currentTrick.winner == noCard {
		return nil
	}
	r.trickRecords = append(r.trickRecords, r.currentTrick.record())
	if len(r.trickRecords) == r.roundNumber {
		r.phase = phaseRoundOver
		return nil
	}
	r.currentTrick = newTrick(r.numPlayers, r.currentTrick.winner, r.trumpSuit)
	return nil
}

func (r *gameRound) removeCardFromHand(player, card int) {
	hand := r.playerHands[player]
	position := slices.Index(hand, card)
	r.playerHands[player] = slices.Delete(hand, position, position+1)
}

func (r *gameRound) sortedHand(player int) []int {
	return slices.Sorted(slices.Values(r.playerHands[player]))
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
		return r.bidding.playerToAct()
	case phaseTrick:
		return r.currentTrick.currentPlayer
	}
	return noCard
}

func (r *gameRound) currentTrickNumber() int {
	return len(r.trickRecords) + 1
}

func (r *gameRound) currentLeadingPlayer() int {
	switch r.phase {
	case phaseBidding:
		return r.firstTrickLeader
	case phaseTrick:
		return r.currentTrick.leadingPlayer
	}
	return noCard
}

func (r *gameRound) trickCount() map[int]int {
	count := make(map[int]int, r.numPlayers)
	for player := range r.numPlayers {
		count[player] = 0
	}
	for _, record := range r.trickRecords {
		count[record.Winner]++
	}
	return count
}

func (r *gameRound) currentTrickCards() map[int]int {
	if r.phase != phaseTrick {
		return nil
	}
	return r.currentTrick.cardsPlayed
}

func (r *gameRound) bids() map[int]int {
	return r.bidding.bids
}

func (r *gameRound) lastTrickWinner() int {
	if len(r.trickRecords) == 0 {
		return r.firstTrickLeader
	}
	return r.trickRecords[len(r.trickRecords)-1].Winner
}

// wizardLogic is the top-level game logic.
type wizardLogic struct {
	numPlayers     int
	currentRound   int
	startingPlayer int
	rules          houseRules
	sheet          *scoreSheet
	round          *gameRound
	rng            *rand.Rand
}

func newWizardLogic(numPlayers int, rules houseRules, rng *rand.Rand) (*wizardLogic, error) {
	if numPlayers < minPlayers || numPlayers > maxPlayers {
		return nil, errGame("number of players must be between 3 and 6")
	}
	startingPlayer := rng.Intn(numPlayers)
	w := &wizardLogic{
		numPlayers:     numPlayers,
		currentRound:   1,
		startingPlayer: startingPlayer,
		rules:          rules,
		sheet:          newScoreSheet(numPlayers),
		rng:            rng,
	}
	w.round = newGameRound(roundSetup{
		numPlayers:         numPlayers,
		roundNumber:        1,
		firstTrickLeader:   startingPlayer,
		firstBidder:        startingPlayer,
		bidTotalRestricted: rules.BidTotalRestricted,
	}, rng)
	return w, nil
}

func numRounds(numPlayers int) int { return totalCards / numPlayers }

func (w *wizardLogic) numRounds() int { return numRounds(w.numPlayers) }

func (w *wizardLogic) isGameOver() bool { return w.currentRound > w.numRounds() }

// winners lists the players with the highest score once the game is over, and is empty before then.
func (w *wizardLogic) winners() []int {
	if !w.isGameOver() {
		return []int{}
	}
	scores := w.currentScores()
	best := slices.Max(slices.Collect(maps.Values(scores)))
	winners := []int{}
	for _, player := range slices.Sorted(maps.Keys(scores)) {
		if scores[player] == best {
			winners = append(winners, player)
		}
	}
	return winners
}

func (w *wizardLogic) currentScores() map[int]int {
	scores := make(map[int]int, w.numPlayers)
	for player := range w.numPlayers {
		scores[player] = w.sheet.playerScore(player)
	}
	return scores
}

func (w *wizardLogic) setTrump(player, suit int) error {
	return w.round.setTrump(player, suit)
}

// isHiddenRound reports whether players currently cannot see their own cards.
func (w *wizardLogic) isHiddenRound() bool {
	return w.rules.HiddenFirstRound && w.currentRound == 1
}

func (w *wizardLogic) setBid(player, bid int) error {
	if err := w.round.setBid(player, bid); err != nil {
		return err
	}
	if w.round.phase == phaseTrick && w.isHiddenRound() {
		return w.playHiddenRound()
	}
	return nil
}

// playHiddenRound plays out a round whose players cannot see their own cards,
// as there is no choice to make, then moves on to the next round.
func (w *wizardLogic) playHiddenRound() error {
	for w.round.phase == phaseTrick {
		player := w.round.currentPlayer()
		if err := w.round.playCard(player, w.round.playerHands[player][0]); err != nil {
			return err
		}
	}
	w.completeRound()
	return nil
}

// makeAutomaticMove makes a random legal move for the player whose turn it is,
// for when they run out of time.
func (w *wizardLogic) makeAutomaticMove() error {
	player := w.round.currentPlayer()
	if w.round.phase == phaseBidding && w.round.trumpToBeSet() {
		return w.setTrump(player, w.rng.Intn(numSuits))
	}
	if w.round.phase == phaseBidding {
		bids := w.round.validBids(player)
		if len(bids) == 0 {
			return errGame("no valid bid to make automatically")
		}
		return w.setBid(player, bids[w.rng.Intn(len(bids))])
	}
	cards := w.round.playableCards(player)
	if len(cards) == 0 {
		return errGame("no playable card to play automatically")
	}
	return w.playCard(player, cards[w.rng.Intn(len(cards))])
}

func (w *wizardLogic) playCard(player, card int) error {
	if err := w.round.playCard(player, card); err != nil {
		return err
	}
	if w.round.phase == phaseRoundOver {
		w.completeRound()
	}
	return nil
}

// completeRound scores the finished round and deals the next one, unless that was the last round.
func (w *wizardLogic) completeRound() {
	bids := w.round.bids()
	tricks := w.round.trickCount()
	for player := range w.numPlayers {
		w.sheet.addRoundResult(player, w.currentRound, bids[player], tricks[player])
	}
	w.currentRound++
	if w.isGameOver() {
		return
	}
	firstBidder := (w.startingPlayer + w.currentRound - 1) % w.numPlayers
	firstTrickLeader := firstBidder
	if w.rules.LastWinnerLeads {
		firstTrickLeader = w.round.lastTrickWinner()
	}
	w.round = newGameRound(roundSetup{
		numPlayers:         w.numPlayers,
		roundNumber:        w.currentRound,
		firstTrickLeader:   firstTrickLeader,
		firstBidder:        firstBidder,
		bidTotalRestricted: w.rules.BidTotalRestricted,
	}, w.rng)
}
