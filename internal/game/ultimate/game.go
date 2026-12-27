package ultimate

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/AlexWendland/go-games-site/internal/domain"
	"github.com/AlexWendland/go-games-site/internal/game/turnclock"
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
type gameState struct {
	Moves         [81]*int `json:"moves"`
	SectorToPlay  *int     `json:"sector_to_play"`
	SectorsOwned  [9]*int  `json:"sectors_owned"`
	Winner        *int     `json:"winner"`
	WinningLine   []int    `json:"winning_line"`
	MoveNumber    int      `json:"move_number"`
	Status        string   `json:"status"`
	RemainingTime [2]int   `json:"remaining_time"`
}

// clientState is what players and spectators receive: the game state plus the move timer.
// The server's clock is sent so clients can count down to the deadline even when their own clock is wrong.
type clientState struct {
	gameState
	TurnDeadlineUnix int64 `json:"turn_deadline_unix"`
	ServerNowUnix    int64 `json:"server_now_unix"`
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
	clock       turnclock.Clock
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

// Initialize starts the move timer; the match calls it once the game is running.
func (g *Game) Initialize(scheduler domain.EventScheduler) {
	g.clock.Attach(scheduler)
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

	g.updateTimers(movedPlayer)

	return nil
}

// HandleTimedEvent deals with a player running out of time: in per_move mode a random legal
// move is made for them, and with a chess clock they lose. Timers from earlier turns are rejected.
func (g *Game) HandleTimedEvent(eventID string) error {
	if g.state.Status == domain.FinishedGameStatus || !g.clock.IsCurrentTurn(eventID) {
		return domain.ErrUserError
	}
	position := domain.PlayerPositionNumber(g.state.MoveNumber % 2)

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
		g.clock.Stop()
		return nil
	}

	return domain.ErrUserError
}

func (g *Game) GetPublicState() json.RawMessage {
	data, _ := json.Marshal(clientState{
		gameState:        g.state,
		TurnDeadlineUnix: g.clock.DeadlineUnix(),
		ServerNowUnix:    time.Now().Unix(),
	})
	return data
}

func (g *Game) GetPlayerState(_ domain.PlayerPositionNumber) json.RawMessage {
	return g.GetPublicState()
}

func (g *Game) GetSaveState() json.RawMessage {
	data, _ := json.Marshal(g.state)
	return data
}

func (g *Game) SetGameState(state json.RawMessage) {
	var s gameState
	if err := json.Unmarshal(state, &s); err != nil {
		return
	}
	if s.WinningLine == nil {
		s.WinningLine = []int{}
	}
	g.state = s
	// When the match rolls back to a checkpoint, the timer must follow the restored turn.
	if g.state.Status == domain.OpenGameStatus {
		g.startTurnTimer(g.state.MoveNumber % 2)
	}
}

func (g *Game) GetGameStatus() string { return g.state.Status }

func (g *Game) startTurnTimer(player int) {
	switch g.timeControl {
	case "per_move":
		g.clock.StartTurn(time.Duration(g.timePerMove) * time.Second)

	case "chess_clock":
		// A player already out of time gets an immediate timeout, so the loss goes through
		// HandleTimedEvent and is saved like any other.
		remaining := max(0, g.state.RemainingTime[player])
		g.clock.StartTurn(time.Duration(remaining) * time.Second)
	}
}

func (g *Game) updateTimers(movedPlayer int) {
	if g.state.Status == domain.FinishedGameStatus {
		g.clock.Stop()
		return
	}
	// With no deadline the clock is not running yet, so no time has been used.
	if deadline := g.clock.DeadlineUnix(); g.timeControl == "chess_clock" && deadline > 0 {
		g.state.RemainingTime[movedPlayer] = max(0, int(deadline-time.Now().Unix()))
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
