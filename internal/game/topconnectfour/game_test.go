package topconnectfour

import (
	"encoding/json"
	"testing"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

func makeGame(t *testing.T, boardSize, maxPlayers int, geometry, gravity string) *Game {
	t.Helper()
	settings, _ := json.Marshal(settingsData{
		MaxPlayers: maxPlayers,
		BoardSize:  boardSize,
		Gravity:    gravity,
		Geometry:   geometry,
	})
	g, err := NewGame(settings)
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}
	g.Initialize(nil)
	return g
}

func move(t *testing.T, g *Game, player int, row, col int) {
	t.Helper()
	payload, _ := json.Marshal(moveData{Row: row, Col: col})
	if err := g.MakeMove(domain.PlayerPositionNumber(player), payload); err != nil {
		t.Fatalf("MakeMove player=%d row=%d col=%d: %v", player, row, col, err)
	}
}

func TestFlatBoardWinHorizontal(t *testing.T) {
	g := makeGame(t, 8, 2, "no_geometry", "none")
	// Player 0 plays row 0 cols 0-3; player 1 plays row 1.
	for col := 0; col < 3; col++ {
		move(t, g, 0, 0, col)
		move(t, g, 1, 1, col)
	}
	move(t, g, 0, 0, 3)
	if g.GetGameStatus() != domain.FinishedGameStatus {
		t.Errorf("expected finished, got %s", g.GetGameStatus())
	}
	var state gameState
	_ = json.Unmarshal(g.GetPublicState(), &state)
	if state.Winner != 0 {
		t.Errorf("winner = %d, want 0", state.Winner)
	}
	if len(state.WinningLine) < 4 {
		t.Errorf("winning_line length = %d, want >= 4", len(state.WinningLine))
	}
}

func TestFlatBoardWinVertical(t *testing.T) {
	g := makeGame(t, 8, 2, "no_geometry", "none")
	for row := 0; row < 3; row++ {
		move(t, g, 0, row, 0)
		move(t, g, 1, row, 1)
	}
	move(t, g, 0, 3, 0)
	if g.GetGameStatus() != domain.FinishedGameStatus {
		t.Errorf("expected finished, got %s", g.GetGameStatus())
	}
}

func TestWrongPlayerCantMove(t *testing.T) {
	g := makeGame(t, 8, 2, "no_geometry", "none")
	payload, _ := json.Marshal(moveData{Row: 0, Col: 0})
	if err := g.MakeMove(1, payload); err == nil {
		t.Error("expected error when wrong player moves")
	}
}

func TestOccupiedCellRejected(t *testing.T) {
	g := makeGame(t, 8, 2, "no_geometry", "none")
	move(t, g, 0, 0, 0)
	payload, _ := json.Marshal(moveData{Row: 0, Col: 0})
	if err := g.MakeMove(1, payload); err == nil {
		t.Error("expected error when moving to occupied cell")
	}
}

func TestTorusWrapHorizontal(t *testing.T) {
	// On a 4x4 torus: cols 0,1,2,3 form a horizontal wrap.
	// Player 0 plays (0,1), (0,2), (0,3), (0,0) — column wraps around.
	g := makeGame(t, 4, 2, "torus", "none")
	positions := [][2]int{{0, 1}, {0, 2}, {0, 3}}
	for _, p := range positions {
		move(t, g, 0, p[0], p[1])
		move(t, g, 1, 1, p[1]) // player 1 uses row 1
	}
	move(t, g, 0, 0, 0)
	if g.GetGameStatus() != domain.FinishedGameStatus {
		t.Errorf("expected finished after torus wrap win, got %s", g.GetGameStatus())
	}
}

func TestBottomGravity(t *testing.T) {
	g := makeGame(t, 8, 2, "no_geometry", "bottom")
	// Row 0 is the bottom; can't play row 2 without filling row 0 and 1 first.
	payload, _ := json.Marshal(moveData{Row: 2, Col: 0})
	if err := g.MakeMove(0, payload); err == nil {
		t.Error("expected gravity error when skipping rows")
	}
	// Playing row 0 should succeed.
	move(t, g, 0, 0, 0)
}

func TestEdgeGravity(t *testing.T) {
	// 4x4 board, edge gravity: a piece at the center (1,1) should not be
	// playable from the start (not touching any edge).
	g := makeGame(t, 4, 2, "no_geometry", "edge")
	payload, _ := json.Marshal(moveData{Row: 1, Col: 1})
	if err := g.MakeMove(0, payload); err == nil {
		t.Error("expected gravity error for interior cell")
	}
	// Corner (0,0) should be valid.
	move(t, g, 0, 0, 0)
}

func TestGetGameStatusOpenThenFinished(t *testing.T) {
	g := makeGame(t, 4, 2, "torus", "none")
	if g.GetGameStatus() != domain.OpenGameStatus {
		t.Error("new game should be open")
	}
	// Fill row 0 with player 0 wins (cols 0–3).
	for col := 0; col < 3; col++ {
		move(t, g, 0, 0, col)
		move(t, g, 1, 1, col)
	}
	move(t, g, 0, 0, 3)
	if g.GetGameStatus() != domain.FinishedGameStatus {
		t.Error("game should be finished after a win")
	}
}

func TestSaveAndRestoreState(t *testing.T) {
	g := makeGame(t, 8, 2, "torus", "none")
	move(t, g, 0, 3, 3)
	move(t, g, 1, 4, 4)

	saved := g.GetSaveState()
	g2 := makeGame(t, 8, 2, "torus", "none")
	g2.SetGameState(saved)

	var s1, s2 gameState
	_ = json.Unmarshal(g.GetPublicState(), &s1)
	_ = json.Unmarshal(g2.GetPublicState(), &s2)
	if s1.CurrentMove != s2.CurrentMove {
		t.Errorf("current_move mismatch: %d vs %d", s1.CurrentMove, s2.CurrentMove)
	}
}

func TestMobiusWrapWin(t *testing.T) {
	// A diagonal across the Möbius identification: placing at (0,1), (1,2), (2,3),
	// and finally at board cell (0,0) — the normalised form of raw (3,4) under
	// Möbius with boardSize=4 — should be detected as a win via direction (1,-1).
	g := makeGame(t, 4, 2, "mobius", "none")
	// P0 builds the line; P1 fills neutral cells.
	move(t, g, 0, 0, 1)
	move(t, g, 1, 3, 0)
	move(t, g, 0, 1, 2)
	move(t, g, 1, 3, 1)
	move(t, g, 0, 2, 3)
	move(t, g, 1, 3, 2)
	move(t, g, 0, 0, 0) // completes the winning diagonal via Möbius identification

	if g.GetGameStatus() != domain.FinishedGameStatus {
		t.Errorf("expected finished after Möbius wrap win, got %s", g.GetGameStatus())
	}
	var state gameState
	_ = json.Unmarshal(g.GetPublicState(), &state)
	if state.Winner != 0 {
		t.Errorf("winner = %d, want 0", state.Winner)
	}
	if len(state.WinningLine) < winningLength {
		t.Errorf("winning_line length = %d, want >= %d", len(state.WinningLine), winningLength)
	}
}

func TestDraw(t *testing.T) {
	// Inject a completely full board with no winner via SetGameState.
	// With gravity="none", availableMoves returns all empty cells; a full board
	// means zero available moves and winner=-1, so the game is a draw.
	board := make([][]int, 4)
	for i := range board {
		board[i] = make([]int, 4)
		for j := range board[i] {
			board[i][j] = i*4 + j // unique move numbers, all non-emptyCell
		}
	}
	raw, _ := json.Marshal(gameState{
		Board:       board,
		Winner:      emptyCell,
		WinningLine: nil,
		CurrentMove: 16,
		BoardSize:   4,
		NumPlayers:  4,
		Geometry:    "no_geometry",
		Gravity:     "none",
	})
	g := makeGame(t, 4, 4, "no_geometry", "none")
	g.SetGameState(raw)

	if g.GetGameStatus() != domain.FinishedGameStatus {
		t.Errorf("expected finished for full board with no winner, got %s", g.GetGameStatus())
	}
	var state gameState
	_ = json.Unmarshal(g.GetPublicState(), &state)
	if state.Winner != emptyCell {
		t.Errorf("winner = %d, want %d (draw)", state.Winner, emptyCell)
	}
}

func TestSaveAndRestoreFinishedGame(t *testing.T) {
	// Play to completion and verify that SetGameState restores winner and winning_line.
	g := makeGame(t, 8, 2, "no_geometry", "none")
	for col := 0; col < 3; col++ {
		move(t, g, 0, 0, col)
		move(t, g, 1, 1, col)
	}
	move(t, g, 0, 0, 3)

	if g.GetGameStatus() != domain.FinishedGameStatus {
		t.Fatal("game should be finished before saving")
	}

	saved := g.GetSaveState()
	g2 := makeGame(t, 8, 2, "no_geometry", "none")
	g2.SetGameState(saved)

	var s1, s2 gameState
	_ = json.Unmarshal(g.GetPublicState(), &s1)
	_ = json.Unmarshal(g2.GetPublicState(), &s2)

	if s2.Winner != 0 {
		t.Errorf("restored winner = %d, want 0", s2.Winner)
	}
	if len(s2.WinningLine) < winningLength {
		t.Errorf("restored winning_line length = %d, want >= %d", len(s2.WinningLine), winningLength)
	}
	if g2.GetGameStatus() != domain.FinishedGameStatus {
		t.Errorf("restored game status = %s, want finished", g2.GetGameStatus())
	}
}

func TestSetGameStateInvalidInputs(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{"zero num_players", `{"board":[[0]],"winner":-1,"current_move":0,"board_size":4,"num_players":0,"geometry":"no_geometry","gravity":"none"}`},
		{"zero board_size", `{"board":[],"winner":-1,"current_move":0,"board_size":0,"num_players":2,"geometry":"no_geometry","gravity":"none"}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			g := makeGame(t, 4, 2, "no_geometry", "none")
			g.SetGameState(json.RawMessage(tc.raw)) // must not panic
		})
	}
}

func TestValidateSettings(t *testing.T) {
	tests := []struct {
		name    string
		data    settingsData
		wantErr bool
	}{
		{"valid defaults", settingsData{MaxPlayers: 2, BoardSize: 8, Gravity: "edge", Geometry: "torus"}, false},
		{"max_players too low", settingsData{MaxPlayers: 1, BoardSize: 8, Gravity: "none", Geometry: "torus"}, true},
		{"max_players too high", settingsData{MaxPlayers: 9, BoardSize: 8, Gravity: "none", Geometry: "torus"}, true},
		{"board_size too small", settingsData{MaxPlayers: 2, BoardSize: 3, Gravity: "none", Geometry: "torus"}, true},
		{"board_size too large", settingsData{MaxPlayers: 2, BoardSize: 9, Gravity: "none", Geometry: "torus"}, true},
		{"bad gravity", settingsData{MaxPlayers: 2, BoardSize: 8, Gravity: "sideways", Geometry: "torus"}, true},
		{"bad geometry", settingsData{MaxPlayers: 2, BoardSize: 8, Gravity: "none", Geometry: "donut"}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSettings()
			raw, _ := json.Marshal(tc.data)
			err := s.ValidateSettings(raw)
			if (err != nil) != tc.wantErr {
				t.Errorf("ValidateSettings error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestApplySettings(t *testing.T) {
	s := NewSettings()
	raw, _ := json.Marshal(settingsData{MaxPlayers: 4, BoardSize: 6, Gravity: "bottom", Geometry: "klein"})
	s.ApplySettings(raw)

	if int(s.GetMaxPlayers()) != 4 {
		t.Errorf("GetMaxPlayers() = %d, want 4", s.GetMaxPlayers())
	}
	var got settingsData
	_ = json.Unmarshal(s.GetSettings(), &got)
	if got.BoardSize != 6 || got.Gravity != "bottom" || got.Geometry != "klein" {
		t.Errorf("unexpected settings: %+v", got)
	}
}

func TestGeometryFunctions(t *testing.T) {
	tests := []struct {
		name     string
		geometry string
		row, col int
		wantRow  int
		wantCol  int
		wantOK   bool
	}{
		{"torus wraps right", "torus", 0, 8, 0, 0, true},
		{"torus wraps up", "torus", 8, 0, 0, 0, true},
		{"torus negative col", "torus", 0, -1, 0, 7, true},
		{"band wraps col", "band", 0, 8, 0, 0, true},
		{"band row out of bounds", "band", 8, 0, -1, -1, false},
		{"mobius wraps and flips", "mobius", 2, 8, 5, 0, true}, // boardSize=8, row=2→7-2=5
		{"klein wraps col with flip", "klein", 2, 8, 5, 0, true},
		{"klein wraps row", "klein", 8, 0, 0, 0, true},
		{"no_geometry in bounds", "no_geometry", 3, 3, 3, 3, true},
		{"no_geometry out of bounds", "no_geometry", -1, 0, -1, -1, false},
		// rp2: col overflow flips row, row overflow flips col
		{"rp2 col overflow flips row", "rp2", 0, 8, 7, 0, true},  // col=8→flip row: 0→7, col→0
		{"rp2 row overflow flips col", "rp2", 8, 0, 0, 7, true},  // row=8→flip col: 0→7, row→0
		{"rp2 negative col flips row", "rp2", 0, -1, 7, 7, true}, // colFlip=-1→odd, row=0→7, col=-1→mod=7
		// sphere: adjacent-edge rotation identification
		{"sphere col overflow", "sphere", 0, 8, 7, 0, true},
		{"sphere row overflow", "sphere", 8, 0, 0, 7, true},
		{"sphere negative col", "sphere", 0, -1, 0, 0, true}, // col<0: new col=row=0, new row=(-(-1))-1=0
	}

	const boardSize = 8
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fn := geometryFuncs[tc.geometry]
			r, c := fn(boardSize, tc.row, tc.col)
			ok := r != -1
			if ok != tc.wantOK {
				t.Errorf("ok=%v, want %v", ok, tc.wantOK)
			}
			if tc.wantOK && (r != tc.wantRow || c != tc.wantCol) {
				t.Errorf("got (%d,%d), want (%d,%d)", r, c, tc.wantRow, tc.wantCol)
			}
		})
	}
}
