package wizard

import (
	"encoding/json"
	"math/rand"
	"sort"
	"time"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

// moveData is the JSON payload for a player move.
type moveData struct {
	Action  string `json:"action"`   // "bid" or "play_card"
	Bid     int    `json:"bid"`      // used when action == "bid"
	SetSuit *int   `json:"set_suit"` // nil = not provided; pointer distinguishes suit 0 from absent
	Card    int    `json:"card"`     // used when action == "play_card"
}

// publicState is serialised for spectators and as the base for player states.
type publicState struct {
	ScoreSheet         map[int]map[int]roundResult `json:"score_sheet"`
	Winners            []int                       `json:"winners"`
	Scores             map[int]int                 `json:"scores"`
	RoundNumber        int                         `json:"round_number"`
	MaxRoundNumber     int                         `json:"max_round_number"`
	RoundState         string                      `json:"round_state"`
	RoundBids          map[int]int                 `json:"round_bids"`
	TrickCount         map[int]int                 `json:"trick_count"`
	TrickRecords       []trickRecord               `json:"trick_records"`
	TrumpCard          int                         `json:"trump_card"`
	TrumpSuit          int                         `json:"trump_suit"`
	TrumpToBeSet       bool                        `json:"trump_to_be_set"`
	CurrentPlayer      int                         `json:"current_player"`
	CurrentTrick       map[int]int                 `json:"current_trick"`
	CurrentTrickNumber int                         `json:"current_trick_number"`
	CurrentLeadPlayer  int                         `json:"current_leading_player"`
	// Per-player fields — empty in the public view.
	VisibleCards  map[int][]int `json:"visible_cards"`
	PlayableCards []int         `json:"playable_cards"`
	ValidBids     []int         `json:"valid_bids"`
}

// saveState is the full serialised state for database persistence.
type saveState struct {
	NumPlayers           int                         `json:"num_players"`
	CurrentRound         int                         `json:"current_round"`
	StartingPlayer       int                         `json:"starting_player"`
	ScoreSheet           map[int]map[int]roundResult `json:"score_sheet"`
	PlayerHands          map[int][]int               `json:"player_hands"`
	TrumpCard            int                         `json:"trump_card"`
	TrumpSuit            int                         `json:"trump_suit"`
	Phase                string                      `json:"phase"`
	Bids                 map[int]int                 `json:"bids"`
	BiddingPlayer        int                         `json:"bidding_player"`
	BiddingStart         int                         `json:"bidding_start"`
	TrumpToBeSet         bool                        `json:"trump_to_be_set"`
	TrickRecords         []trickRecord               `json:"trick_records"`
	CurrentTrickCards    map[int]int                 `json:"current_trick_cards"`
	TrickLeader          int                         `json:"trick_leader"`
	TrickCurrent         int                         `json:"trick_current"`
	LeadingSuit          int                         `json:"leading_suit"`
	LeadingSuitStillPlay bool                        `json:"leading_suit_still_play"`
	PlayerStartTricks    int                         `json:"player_start_tricks"`
}

// Game implements match.Game for Wizard.
type Game struct {
	w *wizardLogic
}

func NewGame(settingsJSON json.RawMessage) (*Game, error) {
	var s settingsData
	if err := json.Unmarshal(settingsJSON, &s); err != nil {
		return nil, domain.ErrUserError
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	w, err := newWizardLogic(s.MaxPlayers, rng)
	if err != nil {
		return nil, domain.ErrUserError
	}
	return &Game{w: w}, nil
}

func (g *Game) Initialize(_ domain.EventScheduler) {}

func (g *Game) MakeMove(playerPosition domain.PlayerPositionNumber, moveJSON json.RawMessage) error {
	var m moveData
	if err := json.Unmarshal(moveJSON, &m); err != nil {
		return domain.ErrUserError
	}
	player := int(playerPosition)
	switch m.Action {
	case "bid":
		setSuit := 5 // 5 = "do not set suit" sentinel (matches Python default)
		if m.SetSuit != nil {
			setSuit = *m.SetSuit
		}
		return g.w.setBid(player, m.Bid, setSuit)
	case "play_card":
		return g.w.playCard(player, m.Card)
	default:
		return domain.ErrUserError
	}
}

func (g *Game) HandleTimedEvent(_ string) error { return nil }

func (g *Game) GetPublicState() json.RawMessage {
	state := g.buildState(noCard)
	data, _ := json.Marshal(state)
	return data
}

func (g *Game) GetPlayerState(position domain.PlayerPositionNumber) json.RawMessage {
	state := g.buildState(int(position))
	data, _ := json.Marshal(state)
	return data
}

func (g *Game) buildState(player int) *publicState {
	w := g.w

	// Trick records: show only last completed trick to keep the payload small.
	trickRecs := make([]trickRecord, 0)
	if len(w.round.trickRecords) > 0 {
		trickRecs = append(trickRecs, w.round.trickRecords[len(w.round.trickRecords)-1])
	}

	// Current trick cards (-1 = not yet played).
	currentTrick := w.round.currentTrickCards()
	if currentTrick == nil {
		currentTrick = make(map[int]int, w.numPlayers)
		for i := range w.numPlayers {
			currentTrick[i] = noCard
		}
	}

	// Round 1 special view: show all cards in current_trick (before anyone plays).
	if w.currentRound == 1 && w.round.phase == phaseBidding {
		ct := make(map[int]int, w.numPlayers)
		for i := range w.numPlayers {
			if i == player {
				// Show own card only after the requesting player has bid.
				if player != noCard && w.round.bidding.bids[player] != noCard {
					ct[i] = w.round.playerHands[i][0]
				} else {
					ct[i] = noCard
				}
			} else {
				ct[i] = w.round.playerHands[i][0]
			}
		}
		currentTrick = ct
	}

	// Per-player fields.
	visibleCards := map[int][]int{}
	var playableCards []int
	var validBids []int
	if player != noCard && w.currentRound > 1 {
		visibleCards = map[int][]int{player: w.round.sortedHand(player)}
		playableCards = sortedInts(w.round.playableCards(player))
		validBids = w.round.validBids(player)
	} else if player != noCard && w.currentRound == 1 {
		validBids = w.round.validBids(player)
	}

	scores := w.currentScores()
	return &publicState{
		ScoreSheet:         w.sheet.results,
		Winners:            nilOrSlice(w.winners()),
		Scores:             scores,
		RoundNumber:        w.currentRound,
		MaxRoundNumber:     w.numRounds(),
		RoundState:         w.round.phase,
		RoundBids:          w.round.bids(),
		TrickCount:         w.round.trickCount(),
		TrickRecords:       trickRecs,
		TrumpCard:          w.round.trumpCard,
		TrumpSuit:          w.round.bidding.trumpSuit,
		TrumpToBeSet:       w.round.bidding.trumpToBeSet,
		CurrentPlayer:      w.round.currentPlayer(),
		CurrentTrick:       currentTrick,
		CurrentTrickNumber: w.round.currentTrickNumber(),
		CurrentLeadPlayer:  w.round.currentLeadingPlayer(),
		VisibleCards:       visibleCards,
		PlayableCards:      playableCards,
		ValidBids:          validBids,
	}
}

func (g *Game) GetSaveState() json.RawMessage {
	w := g.w
	r := w.round
	bids := make(map[int]int, w.numPlayers)
	for k, v := range r.bidding.bids {
		bids[k] = v
	}
	hands := make(map[int][]int, w.numPlayers)
	for k, v := range r.playerHands {
		hands[k] = append([]int(nil), v...)
	}

	var currentTrickCards map[int]int
	var trickLeader, trickCurrent, leadingSuit int
	var leadingSuitStillPlay bool
	trickLeader, trickCurrent, leadingSuit = r.playerStartTricks, r.currentPlayer(), noSuit
	if r.currentTrick != nil {
		currentTrickCards = make(map[int]int, w.numPlayers)
		for k, v := range r.currentTrick.cardsPlayed {
			currentTrickCards[k] = v
		}
		trickLeader = r.currentTrick.leadingPlayer
		trickCurrent = r.currentTrick.currentPlayer
		leadingSuit = r.currentTrick.leadingSuit
		leadingSuitStillPlay = r.currentTrick.leadingSuitStillPlay
	}

	scoreSheet := make(map[int]map[int]roundResult, w.numPlayers)
	for player, rounds := range w.sheet.results {
		scoreSheet[player] = make(map[int]roundResult, len(rounds))
		for round, result := range rounds {
			scoreSheet[player][round] = result
		}
	}

	trickRecs := append([]trickRecord(nil), r.trickRecords...)

	state := saveState{
		NumPlayers:           w.numPlayers,
		CurrentRound:         w.currentRound,
		StartingPlayer:       w.startingPlayer,
		ScoreSheet:           scoreSheet,
		PlayerHands:          hands,
		TrumpCard:            r.trumpCard,
		TrumpSuit:            r.trumpSuit,
		Phase:                r.phase,
		Bids:                 bids,
		BiddingPlayer:        r.bidding.currentPlayer,
		BiddingStart:         r.bidding.startingPlayer,
		TrumpToBeSet:         r.bidding.trumpToBeSet,
		TrickRecords:         trickRecs,
		CurrentTrickCards:    currentTrickCards,
		TrickLeader:          trickLeader,
		TrickCurrent:         trickCurrent,
		LeadingSuit:          leadingSuit,
		LeadingSuitStillPlay: leadingSuitStillPlay,
		PlayerStartTricks:    r.playerStartTricks,
	}
	data, _ := json.Marshal(state)
	return data
}

func (g *Game) SetGameState(raw json.RawMessage) {
	var s saveState
	if err := json.Unmarshal(raw, &s); err != nil {
		return
	}
	if s.NumPlayers < minPlayers || s.NumPlayers > maxPlayers {
		return
	}
	if s.CurrentRound < 1 || s.CurrentRound > 60/s.NumPlayers+1 {
		return
	}

	w := &wizardLogic{
		numPlayers:     s.NumPlayers,
		currentRound:   s.CurrentRound,
		startingPlayer: s.StartingPlayer,
		sheet:          newScoreSheet(s.NumPlayers),
		rng:            rand.New(rand.NewSource(time.Now().UnixNano())),
	}
	for player, rounds := range s.ScoreSheet {
		for round, result := range rounds {
			w.sheet.results[player][round] = result
		}
	}

	// Restore the current round without dealing new cards.
	r := &gameRound{
		numPlayers:        s.NumPlayers,
		roundNumber:       s.CurrentRound,
		playerHands:       make(map[int][]int, s.NumPlayers),
		trumpCard:         s.TrumpCard,
		trumpSuit:         s.TrumpSuit,
		phase:             s.Phase,
		playerStartTricks: s.PlayerStartTricks,
		trickRecords:      s.TrickRecords,
	}
	for k, v := range s.PlayerHands {
		r.playerHands[k] = append([]int(nil), v...)
	}

	bids := make(map[int]int, s.NumPlayers)
	for k, v := range s.Bids {
		bids[k] = v
	}
	r.bidding = &biddingRound{
		numPlayers:     s.NumPlayers,
		roundNumber:    s.CurrentRound,
		currentPlayer:  s.BiddingPlayer,
		startingPlayer: s.BiddingStart,
		trumpSuit:      s.TrumpSuit,
		trumpToBeSet:   s.TrumpToBeSet,
		bids:           bids,
	}

	if s.Phase == phaseTrick && s.CurrentTrickCards != nil {
		t := newTrick(s.NumPlayers, s.TrickLeader, s.TrumpSuit)
		t.currentPlayer = s.TrickCurrent
		t.leadingSuit = s.LeadingSuit
		t.leadingSuitStillPlay = s.LeadingSuitStillPlay
		for k, v := range s.CurrentTrickCards {
			t.cardsPlayed[k] = v
		}
		r.currentTrick = t
	}

	w.round = r
	g.w = w
}

func (g *Game) GetGameStatus() string {
	if g.w.isGameOver() {
		return domain.FinishedGameStatus
	}
	return domain.OpenGameStatus
}

func sortedInts(s []int) []int {
	if s == nil {
		return nil
	}
	out := append([]int(nil), s...)
	sort.Ints(out)
	return out
}

func nilOrSlice(s []int) []int {
	if s == nil {
		return []int{}
	}
	return s
}
