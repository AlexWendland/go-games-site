package quantum

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

// moveData is the JSON payload for a player action.
type moveData struct {
	Action         string                    `json:"action"`
	SuitName       string                    `json:"suit_name"`
	HintLevel      int                       `json:"hint_level"`
	TargetedPlayer int                       `json:"targeted_player"`
	Suit           int                       `json:"suit"`
	Response       *bool                     `json:"response"` // pointer: false ≠ absent
	SuitAllocation map[string]map[string]int `json:"suit_allocation"`
}

// publicState is the full game state serialised for all players.
type publicState struct {
	GameLog             []LogEntry        `json:"game_log"`
	SuitNames           map[int]string    `json:"suit_names"`
	HintLevels          map[int]int       `json:"hint_levels"`
	ContradictionCount  map[int]int       `json:"contradiction_count"`
	Winner              *int              `json:"winner"`
	GameState           string            `json:"game_state"`
	CurrentPlayer       int               `json:"current_player"`
	MoveNumber          int               `json:"move_number"`
	CurrentTargetPlayer *int              `json:"current_target_player"`
	CurrentTargetSuit   *int              `json:"current_target_suit"`
	CurrentHands        map[int]HandState `json:"current_hands"`
	AvailableMoves      []any             `json:"available_moves"`
	PlayersAreOut       []int             `json:"players_are_out"`
	MaxHintLevel        int               `json:"max_hint_level"`
}

// handSave is the serialisable form of a QuantumHand.
type handSave struct {
	DeclaredCards   map[int]int `json:"declared_cards"`
	InferredCards   map[int]int `json:"inferred_cards"`
	DoesNotHaveSuit []int       `json:"does_not_have_suit"`
}

// saveState is the full state for database persistence.
type saveState struct {
	NumberOfPlayers     int              `json:"number_of_players"`
	Hands               map[int]handSave `json:"hands"`
	Phase               string           `json:"phase"`
	CurrentPlayer       int              `json:"current_player"`
	CurrentTargetPlayer *int             `json:"current_target_player"`
	CurrentTargetSuit   *int             `json:"current_target_suit"`
	Winner              *int             `json:"winner"`
	MoveNumber          int              `json:"move_number"`
	PlayersOut          []int            `json:"players_out"`
	SuitNames           map[int]string   `json:"suit_names"`
	HintLevels          map[int]int      `json:"hint_levels"`
	ContradictionCount  map[int]int      `json:"contradiction_count"`
	GameLog             []LogEntry       `json:"game_log"`
	MaxHintLevel        int              `json:"max_hint_level"`
}

// Game implements match.Game for Quantum Go Fish.
type Game struct {
	logic        *quantumLogic
	suitNames    map[int]string
	hintLevels   map[int]int
	maxHintLevel int
	gameLog      []LogEntry
}

func NewGame(settingsJSON json.RawMessage) (*Game, error) {
	var s settingsData
	if err := json.Unmarshal(settingsJSON, &s); err != nil {
		return nil, domain.ErrUserError
	}
	if s.MaxPlayers < minPlayers || s.MaxPlayers > maxPlayers {
		return nil, domain.ErrUserError
	}
	hintLevels := make(map[int]int, s.MaxPlayers)
	suitNames := make(map[int]string, s.MaxPlayers)
	for p := 0; p < s.MaxPlayers; p++ {
		hintLevels[p] = hintNone
	}
	return &Game{
		logic:        newQuantumLogic(s.MaxPlayers),
		suitNames:    suitNames,
		hintLevels:   hintLevels,
		maxHintLevel: s.MaxHintLevel,
		gameLog:      []LogEntry{},
	}, nil
}

func (g *Game) Initialize(_ domain.EventScheduler) {}

func (g *Game) MakeMove(playerPosition domain.PlayerPositionNumber, moveJSON json.RawMessage) error {
	var m moveData
	if err := json.Unmarshal(moveJSON, &m); err != nil {
		return domain.ErrUserError
	}
	player := int(playerPosition)
	if err := g.logic.validatePlayer(player); err != nil {
		return err
	}

	switch m.Action {
	case "set_suit_name":
		return g.setSuitName(player, m.SuitName)
	case "set_hint_level":
		return g.setHintLevel(player, m.HintLevel)
	case "target_player":
		return g.targetPlayer(player, m.TargetedPlayer, m.Suit)
	case "respond_to_target":
		if m.Response == nil {
			return domain.ErrUserError
		}
		return g.respondToTarget(player, *m.Response)
	case "claim_no_win":
		return g.claimNoWin(player)
	case "claim_own_suit":
		return g.claimOwnSuit(player, m.Suit)
	case "claim_all_suits_determined":
		allocation, err := parseSuitAllocation(m.SuitAllocation)
		if err != nil {
			return domain.ErrUserError
		}
		return g.claimAllSuitsDetermined(player, allocation)
	default:
		return domain.ErrUserError
	}
}

func (g *Game) setSuitName(player int, name string) error {
	name = strings.TrimSpace(name)
	if len(name) == 0 || len(name) > 20 {
		return errGame("suit name must be 1-20 characters")
	}
	if g.suitNames[player] != "" {
		return errGame("suit name already set")
	}
	for _, existing := range g.suitNames {
		if existing == name {
			return errGame("suit name already taken")
		}
	}
	g.suitNames[player] = name
	g.gameLog = append(g.gameLog, LogEntry{
		Player:       player,
		FunctionCall: "set_suit_name",
		Parameters:   map[string]any{"suit_name": name},
		Outcome:      outcomeSuccess,
		MoveNumber:   0,
	})
	return nil
}

func (g *Game) setHintLevel(player int, level int) error {
	if level < hintNone || level > g.maxHintLevel {
		return errGame("invalid hint level")
	}
	if level < g.hintLevels[player] {
		return errGame("cannot lower hint level")
	}
	g.hintLevels[player] = level
	return nil
}

func (g *Game) requiresSuitName(player int) error {
	if g.suitNames[player] == "" {
		return errGame("must set suit name before playing")
	}
	return nil
}

func (g *Game) targetPlayer(player, targeted, suit int) error {
	if err := g.requiresSuitName(player); err != nil {
		return err
	}
	if g.suitNames[targeted] == "" {
		return errGame("targeted player has not set a suit name yet")
	}
	err := g.logic.targetPlayer(player, targeted, suit)
	if err != nil {
		if isContradiction(err) {
			g.logic.contradictionCount[player]++
			g.gameLog = append(g.gameLog, LogEntry{
				Player:       player,
				FunctionCall: "target_player",
				Parameters:   map[string]any{"targeted_player": targeted, "suit": suit},
				Outcome:      outcomeContradictionReverted,
				MoveNumber:   g.logic.moveNumber,
			})
			return nil
		}
		return err
	}
	g.gameLog = append(g.gameLog, LogEntry{
		Player:       player,
		FunctionCall: "target_player",
		Parameters:   map[string]any{"targeted_player": targeted, "suit": suit},
		Outcome:      outcomeSuccess,
		MoveNumber:   g.logic.moveNumber,
	})
	return nil
}

func (g *Game) respondToTarget(player int, response bool) error {
	if err := g.requiresSuitName(player); err != nil {
		return err
	}
	err := g.logic.respondToTarget(player, response)
	outcome := outcomeSuccess
	if isContradiction(err) {
		outcome = outcomeContradictionContinue
		err = nil
	}
	if err != nil {
		return err
	}
	g.gameLog = append(g.gameLog, LogEntry{
		Player:       player,
		FunctionCall: "respond_to_target",
		Parameters:   map[string]any{"response": response},
		Outcome:      outcome,
		MoveNumber:   g.logic.moveNumber,
	})
	return nil
}

func (g *Game) claimNoWin(player int) error {
	if err := g.requiresSuitName(player); err != nil {
		return err
	}
	if err := g.logic.claimNoWin(player); err != nil {
		return err
	}
	g.gameLog = append(g.gameLog, LogEntry{
		Player:       player,
		FunctionCall: "claim_no_win",
		Parameters:   map[string]any{},
		Outcome:      outcomeSuccess,
		MoveNumber:   g.logic.moveNumber,
	})
	return nil
}

func (g *Game) claimOwnSuit(player, suit int) error {
	if err := g.requiresSuitName(player); err != nil {
		return err
	}
	err := g.logic.claimOwnSuit(player, suit)
	outcome := outcomeWon
	if isContradiction(err) {
		outcome = outcomeContradictionContinue
		err = nil
	}
	g.gameLog = append(g.gameLog, LogEntry{
		Player:       player,
		FunctionCall: "claim_own_suit",
		Parameters:   map[string]any{"suit": suit},
		Outcome:      outcome,
		MoveNumber:   g.logic.moveNumber,
	})
	return err
}

func (g *Game) claimAllSuitsDetermined(player int, allocation map[int]map[int]int) error {
	if err := g.requiresSuitName(player); err != nil {
		return err
	}
	err := g.logic.claimAllSuitsDetermined(player, allocation)
	outcome := outcomeWon
	if isContradiction(err) {
		outcome = outcomeContradictionContinue
		err = nil
	}
	g.gameLog = append(g.gameLog, LogEntry{
		Player:       player,
		FunctionCall: "claim_all_suits_determined",
		Parameters:   map[string]any{"suit_allocation": allocation},
		Outcome:      outcome,
		MoveNumber:   g.logic.moveNumber,
	})
	return err
}

func (g *Game) HandleTimedEvent(_ string) error { return nil }

func (g *Game) GetPublicState() json.RawMessage {
	state := g.buildState(nil)
	data, _ := json.Marshal(state)
	return data
}

func (g *Game) GetPlayerState(position domain.PlayerPositionNumber) json.RawMessage {
	player := int(position)
	state := g.buildState(&player)
	data, _ := json.Marshal(state)
	return data
}

func (g *Game) buildState(player *int) *publicState {
	hintLevel := hintNone
	if player != nil {
		hintLevel = g.hintLevels[*player]
	}

	partial := g.logic.partialState(hintLevel)
	currentHands, _ := partial["current_hands"].(map[int]HandState)
	availableMoves := partial["available_moves"].([]any)
	if availableMoves == nil {
		availableMoves = []any{}
	}
	playersAreOut, _ := partial["players_are_out"].([]int)
	if playersAreOut == nil {
		playersAreOut = []int{}
	}

	suitNamesCopy := make(map[int]string, len(g.suitNames))
	for k, v := range g.suitNames {
		suitNamesCopy[k] = v
	}
	hintLevelsCopy := make(map[int]int, len(g.hintLevels))
	for k, v := range g.hintLevels {
		hintLevelsCopy[k] = v
	}
	contradictionCopy := make(map[int]int, len(g.logic.contradictionCount))
	for k, v := range g.logic.contradictionCount {
		contradictionCopy[k] = v
	}

	return &publicState{
		GameLog:             g.gameLog,
		SuitNames:           suitNamesCopy,
		HintLevels:          hintLevelsCopy,
		ContradictionCount:  contradictionCopy,
		Winner:              g.logic.winner,
		GameState:           g.logic.phase,
		CurrentPlayer:       g.logic.currentPlayer,
		MoveNumber:          g.logic.moveNumber,
		CurrentTargetPlayer: g.logic.currentTargetPlayer,
		CurrentTargetSuit:   g.logic.currentTargetSuit,
		CurrentHands:        currentHands,
		AvailableMoves:      availableMoves,
		PlayersAreOut:       playersAreOut,
		MaxHintLevel:        g.maxHintLevel,
	}
}

func (g *Game) GetSaveState() json.RawMessage {
	l := g.logic
	hands := make(map[int]handSave, l.numberOfPlayers)
	for p := 0; p < l.numberOfPlayers; p++ {
		hand := l.currentHands[p]
		declared := make(map[int]int, len(hand.declaredCards))
		for k, v := range hand.declaredCards {
			declared[k] = v
		}
		inferred := make(map[int]int, len(hand.inferredCards))
		for k, v := range hand.inferredCards {
			inferred[k] = v
		}
		hands[p] = handSave{
			DeclaredCards:   declared,
			InferredCards:   inferred,
			DoesNotHaveSuit: suitSet(hand.doesNotHaveSuit),
		}
	}

	playersOut := suitSet(l.playersOut)

	suitNames := make(map[int]string, len(g.suitNames))
	for k, v := range g.suitNames {
		suitNames[k] = v
	}
	hintLevels := make(map[int]int, len(g.hintLevels))
	for k, v := range g.hintLevels {
		hintLevels[k] = v
	}
	contradictionCount := make(map[int]int, len(l.contradictionCount))
	for k, v := range l.contradictionCount {
		contradictionCount[k] = v
	}

	state := saveState{
		NumberOfPlayers:     l.numberOfPlayers,
		Hands:               hands,
		Phase:               l.phase,
		CurrentPlayer:       l.currentPlayer,
		CurrentTargetPlayer: l.currentTargetPlayer,
		CurrentTargetSuit:   l.currentTargetSuit,
		Winner:              l.winner,
		MoveNumber:          l.moveNumber,
		PlayersOut:          playersOut,
		SuitNames:           suitNames,
		HintLevels:          hintLevels,
		ContradictionCount:  contradictionCount,
		GameLog:             g.gameLog,
		MaxHintLevel:        g.maxHintLevel,
	}
	data, _ := json.Marshal(state)
	return data
}

var validPhases = map[string]bool{
	phaseTargetPlayer: true,
	phaseResponse:     true,
	phaseClaimWin:     true,
	phaseFinished:     true,
}

func (g *Game) SetGameState(raw json.RawMessage) {
	var s saveState
	if err := json.Unmarshal(raw, &s); err != nil {
		return
	}
	if s.NumberOfPlayers < minPlayers || s.NumberOfPlayers > maxPlayers {
		return
	}
	if !validPhases[s.Phase] {
		return
	}
	if s.CurrentPlayer < 0 || s.CurrentPlayer >= s.NumberOfPlayers {
		return
	}
	if s.CurrentTargetPlayer != nil && (*s.CurrentTargetPlayer < 0 || *s.CurrentTargetPlayer >= s.NumberOfPlayers) {
		return
	}
	if s.CurrentTargetSuit != nil && (*s.CurrentTargetSuit < 0 || *s.CurrentTargetSuit >= s.NumberOfPlayers) {
		return
	}

	l := newQuantumLogic(s.NumberOfPlayers)
	for p, hs := range s.Hands {
		hand := newQuantumHand(s.NumberOfPlayers)
		hand.declaredCards = hs.DeclaredCards
		hand.inferredCards = hs.InferredCards
		for _, suit := range hs.DoesNotHaveSuit {
			hand.doesNotHaveSuit[suit] = true
		}
		l.currentHands[p] = hand
	}
	l.phase = s.Phase
	l.currentPlayer = s.CurrentPlayer
	l.currentTargetPlayer = s.CurrentTargetPlayer
	l.currentTargetSuit = s.CurrentTargetSuit
	l.winner = s.Winner
	l.moveNumber = s.MoveNumber
	for _, p := range s.PlayersOut {
		l.playersOut[p] = true
	}
	for p, v := range s.ContradictionCount {
		l.contradictionCount[p] = v
	}

	hintLevels := make(map[int]int, s.NumberOfPlayers)
	for k, v := range s.HintLevels {
		hintLevels[k] = v
	}
	suitNames := make(map[int]string, s.NumberOfPlayers)
	for k, v := range s.SuitNames {
		suitNames[k] = v
	}

	gameLog := s.GameLog
	if gameLog == nil {
		gameLog = []LogEntry{}
	}

	g.logic = l
	g.suitNames = suitNames
	g.hintLevels = hintLevels
	g.maxHintLevel = s.MaxHintLevel
	g.gameLog = gameLog
}

func (g *Game) GetGameStatus() string {
	if g.logic.phase == phaseFinished {
		return domain.FinishedGameStatus
	}
	return domain.OpenGameStatus
}

// parseSuitAllocation converts JSON string-keyed maps to int-keyed maps.
func parseSuitAllocation(raw map[string]map[string]int) (map[int]map[int]int, error) {
	result := make(map[int]map[int]int, len(raw))
	for pStr, suitMap := range raw {
		p, err := strconv.Atoi(pStr)
		if err != nil {
			return nil, err
		}
		result[p] = make(map[int]int, len(suitMap))
		for sStr, count := range suitMap {
			s, err := strconv.Atoi(sStr)
			if err != nil {
				return nil, err
			}
			result[p][s] = count
		}
	}
	return result, nil
}
