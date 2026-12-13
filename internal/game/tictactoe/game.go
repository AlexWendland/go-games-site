package tictactoe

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

type gameState struct {
	Board            [9]string `json:"board"`
	CurrentPlayer    string    `json:"current_player"`
	Status           string    `json:"status"`
	Winner           string    `json:"winner"`
	TurnDeadlineUnix int64     `json:"turn_deadline_unix"`
}

type moveData struct {
	Position int `json:"position"`
}

// Game implements match.Game for TicTacToe. Position 0 is X, position 1 is O.
type Game struct {
	state       gameState
	timePerMove int
	scheduler   domain.EventScheduler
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

func (g *Game) Initialize(scheduler domain.EventScheduler) {
	g.scheduler = scheduler
	if g.state.Status == domain.OpenGameStatus {
		scheduler.Schedule(turnEventID(markToPosition(g.state.CurrentPlayer)), time.Duration(g.timePerMove)*time.Second)
		g.state.TurnDeadlineUnix = time.Now().Unix() + int64(g.timePerMove)
	}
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
	if g.scheduler != nil {
		g.updateTimers(mark)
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
	mark := playerMark(position)
	if g.state.CurrentPlayer != mark {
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
	g.placeMove(mark, empty[rand.Intn(len(empty))])
	if g.scheduler != nil {
		g.updateTimers(mark)
	}
	return nil
}

func (g *Game) GetPublicState() json.RawMessage {
	data, _ := json.Marshal(g.state)
	return data
}

func (g *Game) GetPlayerState(_ domain.PlayerPositionNumber) json.RawMessage {
	return g.GetPublicState()
}

func (g *Game) GetSaveState() json.RawMessage {
	return g.GetPublicState()
}

func (g *Game) SetGameState(state json.RawMessage) {
	var s gameState
	if err := json.Unmarshal(state, &s); err != nil {
		return
	}
	g.state = s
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

func (g *Game) updateTimers(lastMark string) {
	g.scheduler.Cancel(turnEventID(markToPosition(lastMark)))
	if g.state.Status == domain.OpenGameStatus {
		nextMark := oppositeMark(lastMark)
		g.scheduler.Schedule(turnEventID(markToPosition(nextMark)), time.Duration(g.timePerMove)*time.Second)
		g.state.TurnDeadlineUnix = time.Now().Unix() + int64(g.timePerMove)
	} else {
		g.state.TurnDeadlineUnix = 0
	}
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

func markToPosition(mark string) domain.PlayerPositionNumber {
	if mark == "x" {
		return 0
	}
	return 1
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
