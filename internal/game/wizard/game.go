package wizard

import (
	"encoding/json"
	"log/slog"
	"maps"
	"math/rand"
	"slices"
	"time"

	"github.com/AlexWendland/go-games-site/internal/domain"
	"github.com/AlexWendland/go-games-site/internal/game/turnclock"
)

// moveData is the JSON payload for a player move. Its values are pointers so a missing value
// is rejected rather than read as 0.
type moveData struct {
	Action  string `json:"action"`   // "set_trump", "bid" or "play_card"
	Bid     *int   `json:"bid"`      // used when action == "bid"
	SetSuit *int   `json:"set_suit"` // used when action == "set_trump"
	Card    *int   `json:"card"`     // used when action == "play_card"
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
	// Only filled in for the player the state is built for; empty in the public view.
	VisibleCards  map[int][]int `json:"visible_cards"`
	PlayableCards []int         `json:"playable_cards"`
	ValidBids     []int         `json:"valid_bids"`
	// The server's clock is sent so clients can count down to the deadline even when their own clock is wrong.
	TurnDeadlineUnix int64 `json:"turn_deadline_unix"`
	TimePerMove      int   `json:"time_per_move"`
	ServerNowUnix    int64 `json:"server_now_unix"`
}

// saveState is the full serialised state for database persistence.
type saveState struct {
	NumPlayers        int                         `json:"num_players"`
	CurrentRound      int                         `json:"current_round"`
	StartingPlayer    int                         `json:"starting_player"`
	ScoreSheet        map[int]map[int]roundResult `json:"score_sheet"`
	PlayerHands       map[int][]int               `json:"player_hands"`
	TrumpCard         int                         `json:"trump_card"`
	TrumpSuit         int                         `json:"trump_suit"`
	Phase             string                      `json:"phase"`
	Bids              map[int]int                 `json:"bids"`
	BiddingPlayer     int                         `json:"bidding_player"`
	BiddingStart      int                         `json:"bidding_start"`
	TrumpToBeSet      bool                        `json:"trump_to_be_set"`
	TrickRecords      []trickRecord               `json:"trick_records"`
	CurrentTrickCards map[int]int                 `json:"current_trick_cards"`
	TrickLeader       int                         `json:"trick_leader"`
	TrickCurrent      int                         `json:"trick_current"`
	LeadingSuit       int                         `json:"leading_suit"`
	LeadingSuitOpen   bool                        `json:"leading_suit_still_play"`
	FirstTrickLeader  int                         `json:"player_start_tricks"`
	Rules             houseRules                  `json:"rules"`
	TimePerMove       int                         `json:"time_per_move"`
}

// Game implements match.Game for Wizard.
type Game struct {
	w           *wizardLogic
	timePerMove int // seconds
	clock       turnclock.Clock
}

func NewGame(settingsJSON json.RawMessage) (*Game, error) {
	settings := defaultSettings()
	if err := json.Unmarshal(settingsJSON, &settings); err != nil {
		return nil, domain.ErrUserError
	}
	if settings.TimePerMove < minTimePerMove || settings.TimePerMove > maxTimePerMove {
		return nil, domain.ErrUserError
	}
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	logic, err := newWizardLogic(settings.MaxPlayers, settings.houseRules, rng)
	if err != nil {
		return nil, domain.ErrUserError
	}
	return &Game{w: logic, timePerMove: settings.TimePerMove}, nil
}

// Initialize starts the move timer for whoever is to act; the match calls it once the game is running.
func (g *Game) Initialize(scheduler domain.EventScheduler) {
	g.clock.Attach(scheduler)
	g.startNextTurn()
}

func (g *Game) MakeMove(playerPosition domain.PlayerPositionNumber, moveJSON json.RawMessage) error {
	var move moveData
	if err := json.Unmarshal(moveJSON, &move); err != nil {
		return domain.ErrUserError
	}
	if err := g.applyMove(int(playerPosition), move); err != nil {
		return err
	}
	g.startNextTurn()
	return nil
}

func (g *Game) applyMove(player int, move moveData) error {
	switch move.Action {
	case "set_trump":
		if move.SetSuit == nil {
			return domain.ErrUserError
		}
		return g.w.setTrump(player, *move.SetSuit)
	case "bid":
		if move.Bid == nil {
			return domain.ErrUserError
		}
		return g.w.setBid(player, *move.Bid)
	case "play_card":
		if move.Card == nil {
			return domain.ErrUserError
		}
		return g.w.playCard(player, *move.Card)
	default:
		return domain.ErrUserError
	}
}

// HandleTimedEvent makes a random legal move for a player who ran out of time.
// Timers from turns that have already ended are rejected.
func (g *Game) HandleTimedEvent(eventID string) error {
	if g.w.isGameOver() || !g.clock.IsCurrentTurn(eventID) {
		return domain.ErrUserError
	}
	err := g.w.makeAutomaticMove()
	// Start the next turn even if the automatic move failed, so the game keeps a timer.
	g.startNextTurn()
	return err
}

// startNextTurn times whoever acts next, or stops timing once the game is over.
func (g *Game) startNextTurn() {
	if g.w.isGameOver() {
		g.clock.Stop()
		return
	}
	g.clock.StartTurn(time.Duration(g.timePerMove) * time.Second)
}

func (g *Game) GetPublicState() json.RawMessage {
	data, _ := json.Marshal(g.buildState(noCard))
	return data
}

func (g *Game) GetPlayerState(position domain.PlayerPositionNumber) json.RawMessage {
	data, _ := json.Marshal(g.buildState(int(position)))
	return data
}

// buildState is the state shown to viewer, a player position, or noCard for spectators.
func (g *Game) buildState(viewer int) *publicState {
	round := g.w.round
	state := &publicState{
		ScoreSheet:         g.w.sheet.results,
		Winners:            g.w.winners(),
		Scores:             g.w.currentScores(),
		RoundNumber:        g.w.currentRound,
		MaxRoundNumber:     g.w.numRounds(),
		RoundState:         round.phase,
		RoundBids:          round.bids(),
		TrickCount:         round.trickCount(),
		TrickRecords:       lastTrickRecord(round.trickRecords),
		TrumpCard:          round.trumpCard,
		TrumpSuit:          round.trumpSuit,
		TrumpToBeSet:       round.trumpToBeSet(),
		CurrentPlayer:      round.currentPlayer(),
		CurrentTrick:       g.visibleTrick(viewer),
		CurrentTrickNumber: round.currentTrickNumber(),
		CurrentLeadPlayer:  round.currentLeadingPlayer(),
		VisibleCards:       map[int][]int{},
		PlayableCards:      []int{},
		ValidBids:          []int{},
		TurnDeadlineUnix:   g.clock.DeadlineUnix(),
		TimePerMove:        g.timePerMove,
		ServerNowUnix:      time.Now().Unix(),
	}
	if viewer == noCard {
		return state
	}
	state.ValidBids = append(state.ValidBids, round.validBids(viewer)...)
	if !g.w.isHiddenRound() {
		state.VisibleCards = map[int][]int{viewer: round.sortedHand(viewer)}
		state.PlayableCards = append(state.PlayableCards, slices.Sorted(slices.Values(round.playableCards(viewer)))...)
	}
	return state
}

// lastTrickRecord keeps only the most recently completed trick, to keep the payload small.
func lastTrickRecord(records []trickRecord) []trickRecord {
	if len(records) == 0 {
		return []trickRecord{}
	}
	return records[len(records)-1:]
}

// visibleTrick is the current trick as viewer may see it.
func (g *Game) visibleTrick(viewer int) map[int]int {
	round := g.w.round
	if g.w.isHiddenRound() && round.phase == phaseBidding {
		return g.hiddenRoundTrick(viewer)
	}
	if cards := round.currentTrickCards(); cards != nil {
		return cards
	}
	return emptyTrick(g.w.numPlayers)
}

// hiddenRoundTrick shows a player everyone else's card, and their own once they have bid.
// Spectators see no cards, so a player cannot learn their own card by spectating.
func (g *Game) hiddenRoundTrick(viewer int) map[int]int {
	trick := emptyTrick(g.w.numPlayers)
	if viewer == noCard {
		return trick
	}
	viewerHasBid := g.w.round.bids()[viewer] != noCard
	for player, hand := range g.w.round.playerHands {
		if player != viewer || viewerHasBid {
			trick[player] = hand[0]
		}
	}
	return trick
}

func emptyTrick(numPlayers int) map[int]int {
	trick := make(map[int]int, numPlayers)
	for player := range numPlayers {
		trick[player] = noCard
	}
	return trick
}

func (g *Game) GetSaveState() json.RawMessage {
	data, _ := json.Marshal(g.saveState())
	return data
}

// saveState shares maps with the live game, so marshal it straight away rather than keeping it.
func (g *Game) saveState() saveState {
	round := g.w.round
	state := saveState{
		NumPlayers:       g.w.numPlayers,
		CurrentRound:     g.w.currentRound,
		StartingPlayer:   g.w.startingPlayer,
		ScoreSheet:       g.w.sheet.results,
		PlayerHands:      round.playerHands,
		TrumpCard:        round.trumpCard,
		TrumpSuit:        round.trumpSuit,
		Phase:            round.phase,
		Bids:             round.bids(),
		BiddingPlayer:    round.bidding.currentPlayer,
		BiddingStart:     round.bidding.startingPlayer,
		TrumpToBeSet:     round.trumpToBeSet(),
		TrickRecords:     round.trickRecords,
		LeadingSuit:      noSuit,
		FirstTrickLeader: round.firstTrickLeader,
		Rules:            g.w.rules,
		TimePerMove:      g.timePerMove,
	}
	if round.currentTrick != nil {
		state.CurrentTrickCards = round.currentTrick.cardsPlayed
		state.TrickLeader = round.currentTrick.leadingPlayer
		state.TrickCurrent = round.currentTrick.currentPlayer
		state.LeadingSuit = round.currentTrick.leadingSuit
		state.LeadingSuitOpen = round.currentTrick.leadingSuitOpen
	}
	return state
}

// SetGameState restores a saved game. Saves that fail validation are ignored and the game is left unchanged.
func (g *Game) SetGameState(raw json.RawMessage) {
	// Saves from before house rules and timers existed leave those fields out; fill them with the defaults.
	state := saveState{Rules: defaultHouseRules(), TimePerMove: defaultTimePerMove}
	if err := json.Unmarshal(raw, &state); err != nil {
		return
	}
	if err := validateSaveState(state); err != nil {
		slog.Error("ignoring invalid wizard save", "err", err)
		return
	}
	g.w = restoreLogic(state)
	g.timePerMove = state.TimePerMove
	// When the match rolls back to a checkpoint, the timer must follow the restored turn.
	g.startNextTurn()
}

func restoreLogic(state saveState) *wizardLogic {
	sheet := newScoreSheet(state.NumPlayers)
	for player, rounds := range state.ScoreSheet {
		maps.Copy(sheet.results[player], rounds)
	}
	return &wizardLogic{
		numPlayers:     state.NumPlayers,
		currentRound:   state.CurrentRound,
		startingPlayer: state.StartingPlayer,
		rules:          state.Rules,
		sheet:          sheet,
		round:          restoreRound(state),
		rng:            rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func restoreRound(state saveState) *gameRound {
	round := &gameRound{
		numPlayers:       state.NumPlayers,
		roundNumber:      state.CurrentRound,
		playerHands:      state.PlayerHands,
		trumpCard:        state.TrumpCard,
		trumpSuit:        state.TrumpSuit,
		phase:            state.Phase,
		trickRecords:     state.TrickRecords,
		firstTrickLeader: state.FirstTrickLeader,
		bidding: &biddingRound{
			numPlayers:         state.NumPlayers,
			roundNumber:        state.CurrentRound,
			currentPlayer:      state.BiddingPlayer,
			startingPlayer:     state.BiddingStart,
			trumpToBeSet:       state.TrumpToBeSet,
			bidTotalRestricted: state.Rules.BidTotalRestricted,
			bids:               state.Bids,
		},
	}
	if state.Phase == phaseTrick {
		round.currentTrick = restoreTrick(state)
	}
	return round
}

func restoreTrick(state saveState) *trick {
	return &trick{
		numPlayers:      state.NumPlayers,
		cardsPlayed:     state.CurrentTrickCards,
		leadingPlayer:   state.TrickLeader,
		currentPlayer:   state.TrickCurrent,
		trumpSuit:       state.TrumpSuit,
		leadingSuit:     state.LeadingSuit,
		leadingSuitOpen: state.LeadingSuitOpen,
		winner:          noCard,
	}
}

func (g *Game) GetGameStatus() string {
	if g.w.isGameOver() {
		return domain.FinishedGameStatus
	}
	return domain.OpenGameStatus
}
