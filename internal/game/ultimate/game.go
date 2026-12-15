package ultimate

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

var winLines = [8][3]int{
	{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
	{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
	{0, 4, 8}, {2, 4, 6},
}

// gameState is the full serialisable state sent to clients.
//
// Encoding: a cell or sector entry is nil (not yet occupied) or a pointer to
// the move-number when it was claimed. Player = move_number % 2 (0 = X, 1 = O).
// RemainingTime tracks per-player seconds remaining (chess_clock mode only).
// TurnDeadlineUnix is the Unix timestamp when the current player times out (0 = no timer).
type gameState struct {
	Moves            [81]*int `json:"moves"`
	SectorToPlay     *int     `json:"sector_to_play"`
	SectorsOwned     [9]*int  `json:"sectors_owned"`
	Winner           *int     `json:"winner"`
	WinningLine      []int    `json:"winning_line"`
	MoveNumber       int      `json:"move_number"`
	Status           string   `json:"status"`
	TurnDeadlineUnix int64    `json:"turn_deadline_unix"`
	RemainingTime    [2]int   `json:"remaining_time"`
}

type moveData struct {
	Position int `json:"position"`
}

// Game implements match.Game for Ultimate Tic Tac Toe.
// Position 0 is X (plays on even move numbers), position 1 is O (odd).
type Game struct {
	state       gameState
	timeControl string
	timePerMove int
	totalTime   int
	scheduler   domain.EventScheduler
}

func NewGame(settingsJSON json.RawMessage) (*Game, error) {
	s := settingsData{
		TimeControl: defaultTimeControl,
		TimePerMove: defaultTimePerMove,
		TotalTime:   defaultTotalTime,
	}
	if len(settingsJSON) > 0 {
		if err := json.Unmarshal(settingsJSON, &s); err != nil {
			return nil, fmt.Errorf("invalid settings: %w", err)
		}
	}
	return &Game{
		timeControl: s.TimeControl,
		timePerMove: s.TimePerMove,
		totalTime:   s.TotalTime,
		state: gameState{
			WinningLine:   []int{},
			Status:        domain.OpenGameStatus,
			RemainingTime: [2]int{s.TotalTime, s.TotalTime},
		},
	}, nil
}

func (g *Game) Initialize(scheduler domain.EventScheduler) {
	g.scheduler = scheduler
	if g.state.Status == domain.OpenGameStatus {
		g.startTurnTimer(g.state.MoveNumber % 2)
	}
}

func (g *Game) MakeMove(playerPosition domain.PlayerPositionNumber, moveJSON json.RawMessage) error {
	if g.state.Status == domain.FinishedGameStatus {
		return domain.ErrUserError
	}
	if g.state.MoveNumber%2 != int(playerPosition) {
		return domain.ErrUserError
	}
	var move moveData
	if err := json.Unmarshal(moveJSON, &move); err != nil {
		return domain.ErrUserError
	}
	pos := move.Position
	if pos < 0 || pos >= 81 {
		return domain.ErrUserError
	}
	if g.state.Moves[pos] != nil {
		return domain.ErrUserError
	}
	sector := pos / 9
	if g.state.SectorToPlay != nil && *g.state.SectorToPlay != sector {
		return domain.ErrUserError
	}
	if g.state.SectorsOwned[sector] != nil {
		return domain.ErrUserError
	}

	movedPlayer := g.state.MoveNumber % 2

	moveNum := g.state.MoveNumber
	g.state.Moves[pos] = &moveNum

	g.checkSectorWinner(sector)
	g.checkGameWinner()

	g.state.MoveNumber++

	if g.state.Status != domain.FinishedGameStatus {
		nextSector := pos % 9
		if g.isSectorPlayable(nextSector) {
			g.state.SectorToPlay = &nextSector
		} else {
			g.state.SectorToPlay = nil
		}
	}

	if g.state.Winner == nil && g.state.Status != domain.FinishedGameStatus && len(g.availableMoves()) == 0 {
		g.state.Status = domain.FinishedGameStatus
	}

	if g.scheduler != nil {
		g.updateTimers(movedPlayer)
	}

	return nil
}

func (g *Game) HandleTimedEvent(eventID string) error {
	if g.state.Status == domain.FinishedGameStatus {
		return domain.ErrUserError
	}
	position, err := eventIDToPosition(eventID)
	if err != nil {
		return domain.ErrUserError
	}
	if g.state.MoveNumber%2 != int(position) {
		return domain.ErrUserError
	}

	switch g.timeControl {
	case "per_move":
		moves := g.availableMoves()
		if len(moves) == 0 {
			return domain.ErrUserError
		}
		moveJSON, _ := json.Marshal(moveData{Position: moves[rand.Intn(len(moves))]})
		return g.MakeMove(position, moveJSON)

	case "chess_clock":
		opponent := 1 - int(position)
		g.state.Winner = &opponent
		g.state.WinningLine = []int{}
		g.state.Status = domain.FinishedGameStatus
		g.state.TurnDeadlineUnix = 0
		return nil
	}

	return domain.ErrUserError
}

func (g *Game) GetPublicState() json.RawMessage {
	data, _ := json.Marshal(g.state)
	return data
}

func (g *Game) GetPlayerState(_ domain.PlayerPositionNumber) json.RawMessage {
	return g.GetPublicState()
}

func (g *Game) GetSaveState() json.RawMessage { return g.GetPublicState() }

func (g *Game) SetGameState(state json.RawMessage) {
	var s gameState
	if err := json.Unmarshal(state, &s); err != nil {
		return
	}
	if s.WinningLine == nil {
		s.WinningLine = []int{}
	}
	g.state = s
}

func (g *Game) GetGameStatus() string { return g.state.Status }

func (g *Game) startTurnTimer(player int) {
	switch g.timeControl {
	case "per_move":
		g.scheduler.Schedule(turnEventID(domain.PlayerPositionNumber(player)),
			time.Duration(g.timePerMove)*time.Second)
		g.state.TurnDeadlineUnix = time.Now().Unix() + int64(g.timePerMove)

	case "chess_clock":
		remaining := g.state.RemainingTime[player]
		if remaining <= 0 {
			opponent := 1 - player
			g.state.Winner = &opponent
			g.state.Status = domain.FinishedGameStatus
			g.state.TurnDeadlineUnix = 0
			return
		}
		g.scheduler.Schedule(turnEventID(domain.PlayerPositionNumber(player)),
			time.Duration(remaining)*time.Second)
		g.state.TurnDeadlineUnix = time.Now().Unix() + int64(remaining)
	}
}

func (g *Game) updateTimers(movedPlayer int) {
	g.scheduler.Cancel(turnEventID(domain.PlayerPositionNumber(movedPlayer)))
	if g.state.Status == domain.FinishedGameStatus {
		g.state.TurnDeadlineUnix = 0
		return
	}
	if g.timeControl == "chess_clock" {
		g.state.RemainingTime[movedPlayer] = max(0, int(g.state.TurnDeadlineUnix-time.Now().Unix()))
	}
	g.startTurnTimer(1 - movedPlayer)
}

func (g *Game) isSectorPlayable(sector int) bool {
	if g.state.SectorsOwned[sector] != nil {
		return false
	}
	start := sector * 9
	for i := start; i < start+9; i++ {
		if g.state.Moves[i] == nil {
			return true
		}
	}
	return false
}

func (g *Game) checkSectorWinner(sector int) {
	start := sector * 9
	for _, line := range winLines {
		a := g.state.Moves[start+line[0]]
		b := g.state.Moves[start+line[1]]
		c := g.state.Moves[start+line[2]]
		if a != nil && b != nil && c != nil && (*a%2) == (*b%2) && (*b%2) == (*c%2) {
			moveNum := g.state.MoveNumber
			g.state.SectorsOwned[sector] = &moveNum
			return
		}
	}
}

// checkGameWinner checks the meta-board for a three-in-a-row win.
// Winner is the current player (move_number % 2), matching the Python behaviour.
func (g *Game) checkGameWinner() {
	for _, line := range winLines {
		a := g.state.SectorsOwned[line[0]]
		b := g.state.SectorsOwned[line[1]]
		c := g.state.SectorsOwned[line[2]]
		if a != nil && b != nil && c != nil && (*a%2) == (*b%2) && (*b%2) == (*c%2) {
			player := *a % 2
			g.state.Winner = &player
			g.state.WinningLine = []int{line[0], line[1], line[2]}
			g.state.Status = domain.FinishedGameStatus
			return
		}
	}
	g.state.Winner = nil
	g.state.WinningLine = []int{}
}

func (g *Game) availableMoves() []int {
	if g.state.SectorToPlay != nil {
		sector := *g.state.SectorToPlay
		if g.state.SectorsOwned[sector] != nil {
			return nil
		}
		start := sector * 9
		var moves []int
		for i := start; i < start+9; i++ {
			if g.state.Moves[i] == nil {
				moves = append(moves, i)
			}
		}
		return moves
	}
	var moves []int
	for i, m := range g.state.Moves {
		if m == nil && g.isSectorPlayable(i/9) {
			moves = append(moves, i)
		}
	}
	return moves
}

func turnEventID(position domain.PlayerPositionNumber) string {
	return fmt.Sprintf("turn_%d", position)
}

func eventIDToPosition(eventID string) (domain.PlayerPositionNumber, error) {
	var position uint64
	if _, err := fmt.Sscanf(eventID, "turn_%d", &position); err != nil {
		return 0, fmt.Errorf("invalid event ID: %s", eventID)
	}
	return domain.PlayerPositionNumber(position), nil
}
