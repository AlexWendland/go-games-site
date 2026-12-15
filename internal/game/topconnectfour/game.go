package topconnectfour

import (
	"encoding/json"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

// gameState is serialised as the public/save state sent to clients.
type gameState struct {
	Board          [][]int  `json:"board"`  // emptyCell (-1) or move number
	Winner         int      `json:"winner"` // player index, or emptyCell
	WinningLine    [][2]int `json:"winning_line"`
	AvailableMoves [][2]int `json:"available_moves"`
	CurrentMove    int      `json:"current_move"`
	Status         string   `json:"status"`
	// Settings echoed back so the frontend can render the correct geometry.
	BoardSize  int    `json:"board_size"`
	NumPlayers int    `json:"num_players"`
	Geometry   string `json:"geometry"`
	Gravity    string `json:"gravity"`
}

type moveData struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// Game implements match.Game for Topological Connect Four.
type Game struct {
	l *logic
}

// NewGame creates a Game from the lobby settings JSON.
func NewGame(settingsJSON json.RawMessage) (*Game, error) {
	var s settingsData
	if err := json.Unmarshal(settingsJSON, &s); err != nil {
		return nil, domain.ErrUserError
	}
	if s.MaxPlayers < minPlayers || s.MaxPlayers > maxPlayers {
		return nil, domain.ErrUserError
	}
	if s.BoardSize < minBoardSize || s.BoardSize > maxBoardSize {
		return nil, domain.ErrUserError
	}
	if _, ok := gravityFuncs[s.Gravity]; !ok {
		return nil, domain.ErrUserError
	}
	if _, ok := geometryFuncs[s.Geometry]; !ok {
		return nil, domain.ErrUserError
	}
	return &Game{l: newLogic(s.BoardSize, s.MaxPlayers, s.Geometry, s.Gravity)}, nil
}

// Initialize is a no-op: topological connect four has no timers.
func (g *Game) Initialize(_ domain.EventScheduler) {}

func (g *Game) MakeMove(playerPosition domain.PlayerPositionNumber, moveJSON json.RawMessage) error {
	if g.l.gameOver() {
		return domain.ErrUserError
	}
	if int(playerPosition) != g.l.currentPlayer() {
		return domain.ErrUserError
	}
	var move moveData
	if err := json.Unmarshal(moveJSON, &move); err != nil {
		return domain.ErrUserError
	}
	if !g.l.makeMove(move.Row, move.Col) {
		return domain.ErrUserError
	}
	return nil
}

// HandleTimedEvent is unused; topological connect four has no timed events.
func (g *Game) HandleTimedEvent(_ string) error {
	return domain.ErrUserError
}

func (g *Game) GetPublicState() json.RawMessage {
	data, _ := json.Marshal(g.buildState())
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
	// Reconstruct the logic from saved board contents.
	geomName := s.Geometry
	gravName := s.Gravity
	if _, ok := geometryFuncs[geomName]; !ok {
		return
	}
	if _, ok := gravityFuncs[gravName]; !ok {
		return
	}
	if s.NumPlayers < minPlayers || s.NumPlayers > maxPlayers {
		return
	}
	if s.BoardSize < minBoardSize || s.BoardSize > maxBoardSize {
		return
	}
	l := newLogic(s.BoardSize, s.NumPlayers, geomName, gravName)
	if len(s.Board) != s.BoardSize {
		return
	}
	for row := range s.Board {
		if len(s.Board[row]) != s.BoardSize {
			return
		}
		copy(l.board[row], s.Board[row])
	}
	l.moveNumber = s.CurrentMove
	l.winner = s.Winner
	if s.WinningLine != nil {
		for _, pair := range s.WinningLine {
			l.winningLine = append(l.winningLine, coord{pair[0], pair[1]})
		}
	}
	g.l = l
}

func (g *Game) GetGameStatus() string {
	if g.l.gameOver() {
		return domain.FinishedGameStatus
	}
	return domain.OpenGameStatus
}

func (g *Game) buildState() gameState {
	available := g.l.availableMoves()
	availPairs := make([][2]int, len(available))
	for i, c := range available {
		availPairs[i] = [2]int{c.row, c.col}
	}
	winPairs := make([][2]int, len(g.l.winningLine))
	for i, c := range g.l.winningLine {
		winPairs[i] = [2]int{c.row, c.col}
	}
	return gameState{
		Board:          g.l.board,
		Winner:         g.l.winner,
		WinningLine:    winPairs,
		AvailableMoves: availPairs,
		CurrentMove:    g.l.moveNumber,
		Status:         g.GetGameStatus(),
		BoardSize:      g.l.boardSize,
		NumPlayers:     g.l.numPlayers,
		Geometry:       g.l.geometryName,
		Gravity:        g.l.gravityName,
	}
}
