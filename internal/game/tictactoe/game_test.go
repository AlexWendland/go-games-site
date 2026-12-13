package tictactoe

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

var (
	xStartsSettings = json.RawMessage(`{"time_per_move":30,"starting_player":"x"}`)
	oStartsSettings = json.RawMessage(`{"time_per_move":30,"starting_player":"o"}`)
)

type schedulerStub struct {
	scheduled map[string]time.Duration
	cancelled []string
}

func newSchedulerStub() *schedulerStub {
	return &schedulerStub{scheduled: make(map[string]time.Duration)}
}

func (s *schedulerStub) Schedule(eventID string, delay time.Duration) {
	s.scheduled[eventID] = delay
}

func (s *schedulerStub) Cancel(eventID string) {
	s.cancelled = append(s.cancelled, eventID)
	delete(s.scheduled, eventID)
}

func TestNewGame(t *testing.T) {
	tests := []struct {
		name            string
		settings        string
		wantFirstPlayer string
		wantErr         bool
	}{
		{"x starting player", `{"time_per_move":30,"starting_player":"x"}`, "x", false},
		{"o starting player", `{"time_per_move":30,"starting_player":"o"}`, "o", false},
		{"invalid JSON", `not json`, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, err := NewGame(json.RawMessage(tt.settings))

			if (err != nil) != tt.wantErr {
				t.Fatalf("NewGame() error = %v, wantErr = %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if g.GetGameStatus() != domain.OpenGameStatus {
				t.Errorf("status = %s, want %s", g.GetGameStatus(), domain.OpenGameStatus)
			}
			if g.state.CurrentPlayer != tt.wantFirstPlayer {
				t.Errorf("currentPlayer = %s, want %s", g.state.CurrentPlayer, tt.wantFirstPlayer)
			}
		})
	}
}

func TestNewGame_randomStart(t *testing.T) {
	g, err := NewGame(json.RawMessage(`{"time_per_move":30,"starting_player":"random"}`))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g.state.CurrentPlayer != "x" && g.state.CurrentPlayer != "o" {
		t.Errorf("currentPlayer = %s, want 'x' or 'o'", g.state.CurrentPlayer)
	}
}

func TestGame_Initialize(t *testing.T) {
	t.Run("schedules timer for x when x starts", func(t *testing.T) {
		g, _ := NewGame(xStartsSettings)
		scheduler := newSchedulerStub()

		g.Initialize(scheduler)

		if _, ok := scheduler.scheduled["turn_0"]; !ok {
			t.Error("expected turn_0 (x's timer) to be scheduled")
		}
	})

	t.Run("schedules timer for o when o starts", func(t *testing.T) {
		g, _ := NewGame(oStartsSettings)
		scheduler := newSchedulerStub()

		g.Initialize(scheduler)

		if _, ok := scheduler.scheduled["turn_1"]; !ok {
			t.Error("expected turn_1 (o's timer) to be scheduled")
		}
	})

	t.Run("timer delay matches time_per_move setting", func(t *testing.T) {
		g, _ := NewGame(json.RawMessage(`{"time_per_move":45,"starting_player":"x"}`))
		scheduler := newSchedulerStub()

		g.Initialize(scheduler)

		if scheduler.scheduled["turn_0"] != 45*time.Second {
			t.Errorf("delay = %v, want 45s", scheduler.scheduled["turn_0"])
		}
	})

	t.Run("sets turn_deadline_unix approximately now plus time_per_move", func(t *testing.T) {
		g, _ := NewGame(json.RawMessage(`{"time_per_move":30,"starting_player":"x"}`))
		scheduler := newSchedulerStub()
		before := time.Now().Unix()

		g.Initialize(scheduler)

		after := time.Now().Unix()
		want := before + 30
		if g.state.TurnDeadlineUnix < want || g.state.TurnDeadlineUnix > after+30 {
			t.Errorf("TurnDeadlineUnix = %d, want ~%d", g.state.TurnDeadlineUnix, want)
		}
	})
}

func TestGame_MakeMove(t *testing.T) {
	tests := []struct {
		name           string
		setup          json.RawMessage
		playerPosition domain.PlayerPositionNumber
		moveJSON       string
		wantErr        bool
	}{
		{
			name:           "x makes valid first move",
			playerPosition: 0,
			moveJSON:       `{"position":4}`,
		},
		{
			name:           "o cannot move on x's turn",
			playerPosition: 1,
			moveJSON:       `{"position":4}`,
			wantErr:        true,
		},
		{
			name:           "position 9 is out of range",
			playerPosition: 0,
			moveJSON:       `{"position":9}`,
			wantErr:        true,
		},
		{
			name:           "negative position is out of range",
			playerPosition: 0,
			moveJSON:       `{"position":-1}`,
			wantErr:        true,
		},
		{
			name:           "occupied cell",
			setup:          json.RawMessage(`{"board":["x","","","","","","","",""],"current_player":"x","status":"open","winner":""}`),
			playerPosition: 0,
			moveJSON:       `{"position":0}`,
			wantErr:        true,
		},
		{
			name:           "move on finished game",
			setup:          json.RawMessage(`{"board":["x","x","x","o","o","","","",""],"current_player":"x","status":"finished","winner":"x"}`),
			playerPosition: 0,
			moveJSON:       `{"position":5}`,
			wantErr:        true,
		},
		{
			name:           "invalid JSON payload",
			playerPosition: 0,
			moveJSON:       `not json`,
			wantErr:        true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, _ := NewGame(xStartsSettings)
			if tt.setup != nil {
				g.SetGameState(tt.setup)
			}

			err := g.MakeMove(tt.playerPosition, json.RawMessage(tt.moveJSON))

			if (err != nil) != tt.wantErr {
				t.Errorf("MakeMove() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestGame_MakeMove_updatesTimers(t *testing.T) {
	g, _ := NewGame(xStartsSettings)
	scheduler := newSchedulerStub()
	g.Initialize(scheduler)
	// Clear initial schedule from Initialize
	delete(scheduler.scheduled, "turn_0")

	_ = g.MakeMove(0, json.RawMessage(`{"position":4}`))

	if len(scheduler.cancelled) == 0 || scheduler.cancelled[len(scheduler.cancelled)-1] != "turn_0" {
		t.Error("expected turn_0 (x's timer) to be cancelled after x moves")
	}
	if _, ok := scheduler.scheduled["turn_1"]; !ok {
		t.Error("expected turn_1 (o's timer) to be scheduled after x moves")
	}
}

func TestGame_winDetection(t *testing.T) {
	// Each case: board with two x marks in the win line, one o mark elsewhere.
	// Making the third x move at winPosition should end the game.
	tests := []struct {
		name        string
		setup       json.RawMessage
		winPosition int
	}{
		{
			name:        "row 0",
			setup:       json.RawMessage(`{"board":["x","x","","o","","","","",""],"current_player":"x","status":"open","winner":""}`),
			winPosition: 2,
		},
		{
			name:        "row 1",
			setup:       json.RawMessage(`{"board":["","","","x","x","","o","",""],"current_player":"x","status":"open","winner":""}`),
			winPosition: 5,
		},
		{
			name:        "row 2",
			setup:       json.RawMessage(`{"board":["","","","o","","","x","x",""],"current_player":"x","status":"open","winner":""}`),
			winPosition: 8,
		},
		{
			name:        "col 0",
			setup:       json.RawMessage(`{"board":["x","o","","x","","","","",""],"current_player":"x","status":"open","winner":""}`),
			winPosition: 6,
		},
		{
			name:        "col 1",
			setup:       json.RawMessage(`{"board":["o","x","","","x","","","",""],"current_player":"x","status":"open","winner":""}`),
			winPosition: 7,
		},
		{
			name:        "col 2",
			setup:       json.RawMessage(`{"board":["o","","x","","","x","","",""],"current_player":"x","status":"open","winner":""}`),
			winPosition: 8,
		},
		{
			name:        "diagonal top-left to bottom-right",
			setup:       json.RawMessage(`{"board":["x","o","","","x","","","",""],"current_player":"x","status":"open","winner":""}`),
			winPosition: 8,
		},
		{
			name:        "diagonal top-right to bottom-left",
			setup:       json.RawMessage(`{"board":["o","","x","","x","","","",""],"current_player":"x","status":"open","winner":""}`),
			winPosition: 6,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, _ := NewGame(xStartsSettings)
			g.SetGameState(tt.setup)
			move, _ := json.Marshal(moveData{Position: tt.winPosition})

			err := g.MakeMove(0, move)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if g.GetGameStatus() != domain.FinishedGameStatus {
				t.Errorf("status = %s, want %s", g.GetGameStatus(), domain.FinishedGameStatus)
			}
			if g.state.Winner != "x" {
				t.Errorf("winner = %s, want x", g.state.Winner)
			}
		})
	}
}

func TestGame_draw(t *testing.T) {
	// Board after 8 moves with no winner; o completes the final cell.
	// x o x
	// x x o
	// o x _  <- o plays position 8
	setup := json.RawMessage(`{"board":["x","o","x","x","x","o","o","x",""],"current_player":"o","status":"open","winner":""}`)
	g, _ := NewGame(oStartsSettings)
	g.SetGameState(setup)

	err := g.MakeMove(1, json.RawMessage(`{"position":8}`))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g.GetGameStatus() != domain.FinishedGameStatus {
		t.Errorf("status = %s, want %s", g.GetGameStatus(), domain.FinishedGameStatus)
	}
	if g.state.Winner != "draw" {
		t.Errorf("winner = %s, want draw", g.state.Winner)
	}
}

func TestGame_SaveAndRestoreState(t *testing.T) {
	g, _ := NewGame(xStartsSettings)
	_ = g.MakeMove(0, json.RawMessage(`{"position":4}`))
	_ = g.MakeMove(1, json.RawMessage(`{"position":0}`))

	saved := g.GetSaveState()

	g2, _ := NewGame(xStartsSettings)
	g2.SetGameState(saved)

	if g2.GetGameStatus() != g.GetGameStatus() {
		t.Errorf("status after restore = %s, want %s", g2.GetGameStatus(), g.GetGameStatus())
	}
	if g2.state.CurrentPlayer != g.state.CurrentPlayer {
		t.Errorf("currentPlayer after restore = %s, want %s", g2.state.CurrentPlayer, g.state.CurrentPlayer)
	}
	if g2.state.Board != g.state.Board {
		t.Errorf("board after restore = %v, want %v", g2.state.Board, g.state.Board)
	}
}

func TestGame_HandleTimedEvent(t *testing.T) {
	tests := []struct {
		name    string
		setup   json.RawMessage
		eventID string
		wantErr bool
	}{
		{
			name:    "x's timer fires when it is x's turn",
			eventID: "turn_0",
		},
		{
			name:    "o's timer fires when it is o's turn",
			setup:   json.RawMessage(`{"board":["x","","","","","","","",""],"current_player":"o","status":"open","winner":""}`),
			eventID: "turn_1",
		},
		{
			name:    "stale timer fires for wrong player",
			eventID: "turn_1",
			wantErr: true,
		},
		{
			name:    "timer fires on finished game",
			setup:   json.RawMessage(`{"board":["x","x","x","o","o","","","",""],"current_player":"x","status":"finished","winner":"x"}`),
			eventID: "turn_0",
			wantErr: true,
		},
		{
			name:    "unknown event ID",
			eventID: "not-a-turn-event",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, _ := NewGame(xStartsSettings)
			scheduler := newSchedulerStub()
			g.Initialize(scheduler)
			if tt.setup != nil {
				g.SetGameState(tt.setup)
			}

			err := g.HandleTimedEvent(tt.eventID)

			if (err != nil) != tt.wantErr {
				t.Errorf("HandleTimedEvent() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestGame_HandleTimedEvent_placesMarkOnBoard(t *testing.T) {
	g, _ := NewGame(xStartsSettings)
	scheduler := newSchedulerStub()
	g.Initialize(scheduler)

	err := g.HandleTimedEvent("turn_0")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	occupied := 0
	for _, cell := range g.state.Board {
		if cell != "" {
			occupied++
		}
	}
	if occupied != 1 {
		t.Errorf("expected 1 occupied cell after timeout move, got %d", occupied)
	}
}
