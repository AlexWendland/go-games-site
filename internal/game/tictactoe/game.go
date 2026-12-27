package tictactoe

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

type gameState struct {
	Board         [9]string `json:"board"`
	CurrentPlayer string    `json:"current_player"`
	Status        string    `json:"status"`
	Winner        string    `json:"winner"`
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

// Game implements match.Game for TicTacToe. Position 0 is X, position 1 is O.
type Game struct {
	state       gameState
	timePerMove int
	clock       turnclock.Clock
}

func NewGame(settingsJSON json.RawMessage) (*Game, error) {
	var s settingsData
	if err := json.Unmarshal(settingsJSON, &s); err != nil {
		return nil, fmt.Errorf("invalid settings: %w", err)
	}
	startingPlayer := s.StartingPlayer
	if startingPlayer == "random" {
		if rand.Intn(2) == 0 {
			startingPlayer = "x"
		} else {
			startingPlayer = "o"
		}
	}
	return &Game{
		timePerMove: s.TimePerMove,
		state: gameState{
			CurrentPlayer: startingPlayer,
			Status:        domain.OpenGameStatus,
		},
	}, nil
}

// Initialize starts the move timer; the match calls it once the game is running.
func (g *Game) Initialize(scheduler domain.EventScheduler) {
	g.clock.Attach(scheduler)
	g.startNextTurn()
}

func (g *Game) MakeMove(playerPosition domain.PlayerPositionNumber, moveJSON json.RawMessage) error {
	if g.state.Status == domain.FinishedGameStatus {
		return domain.ErrUserError
	}
	var move moveData
	if err := json.Unmarshal(moveJSON, &move); err != nil {
		return domain.ErrUserError
	}
	mark := playerMark(playerPosition)
	if g.state.CurrentPlayer != mark {
		return domain.ErrUserError
	}
	if move.Position < 0 || move.Position > 8 {
		return domain.ErrUserError
	}
	if g.state.Board[move.Position] != "" {
		return domain.ErrUserError
	}
	g.placeMove(mark, move.Position)
	g.startNextTurn()
	return nil
}

// HandleTimedEvent plays a random empty square for a player who ran out of time.
// Timers from turns that have already ended are rejected.
func (g *Game) HandleTimedEvent(eventID string) error {
	if g.state.Status == domain.FinishedGameStatus || !g.clock.IsCurrentTurn(eventID) {
		return domain.ErrUserError
	}
	var empty []int
	for i, cell := range g.state.Board {
		if cell == "" {
			empty = append(empty, i)
		}
	}
	if len(empty) == 0 {
		return domain.ErrUserError
	}
	g.placeMove(g.state.CurrentPlayer, empty[rand.Intn(len(empty))])
	g.startNextTurn()
	return nil
}

// startNextTurn times whoever moves next, or stops timing once the game is over.
func (g *Game) startNextTurn() {
	if g.state.Status == domain.FinishedGameStatus {
		g.clock.Stop()
		return
	}
	g.clock.StartTurn(time.Duration(g.timePerMove) * time.Second)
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
	var restored gameState
	if err := json.Unmarshal(state, &restored); err != nil {
		return
	}
	g.state = restored
	// When the match rolls back to a checkpoint, the timer must follow the restored turn.
	g.startNextTurn()
}

func (g *Game) GetGameStatus() string {
	return g.state.Status
}

func (g *Game) placeMove(mark string, position int) {
	g.state.Board[position] = mark
	if winner := winnerMark(g.state.Board); winner != "" {
		g.state.Status = domain.FinishedGameStatus
		g.state.Winner = winner
	} else if boardFull(g.state.Board) {
		g.state.Status = domain.FinishedGameStatus
		g.state.Winner = "draw"
	} else {
		g.state.CurrentPlayer = oppositeMark(mark)
	}
}

func playerMark(position domain.PlayerPositionNumber) string {
	if position == 0 {
		return "x"
	}
	return "o"
}

func oppositeMark(mark string) string {
	if mark == "x" {
		return "o"
	}
	return "x"
}

func winnerMark(board [9]string) string {
	for _, line := range winLines {
		a, b, c := board[line[0]], board[line[1]], board[line[2]]
		if a != "" && a == b && b == c {
			return a
		}
	}
	return ""
}

func boardFull(board [9]string) bool {
	for _, cell := range board {
		if cell == "" {
			return false
		}
	}
	return true
}
