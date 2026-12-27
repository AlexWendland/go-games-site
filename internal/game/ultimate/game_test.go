package ultimate

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/AlexWendland/go-games-site/internal/domain"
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

func intPtr(n int) *int { return &n }

// stateWithMoves returns a gameState JSON where the given globals are occupied.
// p0Cells are occupied by player 0 (even move numbers), p1Cells by player 1 (odd).
// MoveNumber is set to len(p0Cells)+len(p1Cells), sectorToPlay to the given value.
func stateWithMoves(p0Cells, p1Cells []int, sectorToPlay *int) json.RawMessage {
	var s gameState
	s.WinningLine = []int{}
	s.Status = domain.OpenGameStatus
	s.SectorToPlay = sectorToPlay
	moveNum := 0
	for _, pos := range p0Cells {
		n := moveNum
		s.Moves[pos] = &n
		moveNum += 2
	}
	moveNum = 1
	for _, pos := range p1Cells {
		n := moveNum
		s.Moves[pos] = &n
		moveNum += 2
	}
	s.MoveNumber = len(p0Cells) + len(p1Cells)
	data, _ := json.Marshal(s)
	return data
}

func TestValidateSettings(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		wantErr bool
	}{
		{"per_move valid", `{"time_control":"per_move","time_per_move":30,"total_time":300}`, false},
		{"chess_clock valid", `{"time_control":"chess_clock","time_per_move":30,"total_time":300}`, false},
		{"none rejected", `{"time_control":"none","time_per_move":30,"total_time":300}`, true},
		{"per_move zero time", `{"time_control":"per_move","time_per_move":0,"total_time":300}`, true},
		{"per_move too high", `{"time_control":"per_move","time_per_move":91,"total_time":300}`, true},
		{"chess_clock total too low", `{"time_control":"chess_clock","time_per_move":30,"total_time":59}`, true},
		{"chess_clock total too high", `{"time_control":"chess_clock","time_per_move":30,"total_time":601}`, true},
		{"per_move ignores total_time range", `{"time_control":"per_move","time_per_move":30,"total_time":0}`, false},
		{"chess_clock ignores time_per_move range", `{"time_control":"chess_clock","time_per_move":0,"total_time":300}`, false},
		{"invalid JSON", `not json`, true},
	}
	s := NewSettings()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := s.ValidateSettings(json.RawMessage(tc.json))
			if (err != nil) != tc.wantErr {
				t.Errorf("wantErr=%v got err=%v", tc.wantErr, err)
			}
		})
	}
}

func TestMakeMove_validation(t *testing.T) {
	tests := []struct {
		name           string
		setupState     json.RawMessage
		playerPosition int
		position       int
		wantErr        bool
	}{
		{
			name:           "valid first move anywhere",
			setupState:     nil,
			playerPosition: 0,
			position:       0,
			wantErr:        false,
		},
		{
			name:           "wrong player on first move",
			setupState:     nil,
			playerPosition: 1,
			position:       0,
			wantErr:        true,
		},
		{
			name:           "occupied cell rejected",
			setupState:     stateWithMoves([]int{0}, []int{}, intPtr(0)),
			playerPosition: 1,
			position:       0,
			wantErr:        true,
		},
		{
			name: "wrong sector rejected",
			// move_number=1 (P1's turn), forced to sector 1
			setupState:     stateWithMoves([]int{0}, []int{}, intPtr(1)),
			playerPosition: 1,
			position:       0, // sector 0, but forced to sector 1
			wantErr:        true,
		},
		{
			name:           "out of bounds position",
			setupState:     nil,
			playerPosition: 0,
			position:       81,
			wantErr:        true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			game, err := NewGame(nil)
			if err != nil {
				t.Fatalf("NewGame: %v", err)
			}
			if tc.setupState != nil {
				game.SetGameState(tc.setupState)
			}
			moveJSON, _ := json.Marshal(moveData{Position: tc.position})
			err = game.MakeMove(domain.PlayerPositionNumber(tc.playerPosition), moveJSON)
			if (err != nil) != tc.wantErr {
				t.Errorf("wantErr=%v got err=%v", tc.wantErr, err)
			}
		})
	}
}

func TestMakeMove_sectorTracking(t *testing.T) {
	game, _ := NewGame(nil)
	moveJSON, _ := json.Marshal(moveData{Position: 0})
	if err := game.MakeMove(0, moveJSON); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var s gameState
	if err := json.Unmarshal(game.GetPublicState(), &s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.SectorToPlay == nil || *s.SectorToPlay != 0 {
		t.Errorf("after playing global 0, SectorToPlay = %v, want &0", s.SectorToPlay)
	}
	if s.MoveNumber != 1 {
		t.Errorf("MoveNumber = %d, want 1", s.MoveNumber)
	}
}

func TestMakeMove_sectorWin(t *testing.T) {
	// P0 occupies locals 0, 3 in sector 0 (globals 0, 3); it's P0's turn, sector 0 forced.
	// P0 plays local 6 (global 6) to complete the left column.
	game, _ := NewGame(nil)
	game.SetGameState(stateWithMoves([]int{0, 3}, []int{}, intPtr(0)))

	moveJSON, _ := json.Marshal(moveData{Position: 6})
	if err := game.MakeMove(0, moveJSON); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var s gameState
	if err := json.Unmarshal(game.GetPublicState(), &s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if s.SectorsOwned[0] == nil {
		t.Error("sector 0 should be owned after column win")
	}
	if *s.SectorsOwned[0]%2 != 0 {
		t.Errorf("sector 0 owner = player %d, want 0", *s.SectorsOwned[0]%2)
	}
}

func TestMakeMove_gameWin(t *testing.T) {
	// P0 owns sectors 0 and 1 (meta-board top-left, top-mid).
	// Sector 2 has P0 at locals 0, 1 (globals 18, 19); forced to sector 2.
	// P0 plays local 2 (global 20) → wins sector 2 → completes top meta-row.
	game, _ := NewGame(nil)
	var s gameState
	s.WinningLine = []int{}
	s.Status = domain.OpenGameStatus
	s.MoveNumber = 4 // P0's turn (even)
	s.SectorToPlay = intPtr(2)
	s.SectorsOwned[0] = intPtr(0) // P0 won sector 0
	s.SectorsOwned[1] = intPtr(0) // P0 won sector 1
	s.Moves[18] = intPtr(0)       // P0 at sector 2 local 0
	s.Moves[19] = intPtr(2)       // P0 at sector 2 local 1
	data, _ := json.Marshal(s)
	game.SetGameState(data)

	moveJSON, _ := json.Marshal(moveData{Position: 20}) // sector 2, local 2 → row win
	if err := game.MakeMove(0, moveJSON); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result gameState
	if err := json.Unmarshal(game.GetPublicState(), &result); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Winner == nil {
		t.Fatal("expected a winner after completing meta-row")
	}
	if *result.Winner != 0 {
		t.Errorf("winner = %d, want 0", *result.Winner)
	}
	if result.Status != domain.FinishedGameStatus {
		t.Errorf("status = %q, want %q", result.Status, domain.FinishedGameStatus)
	}
	if len(result.WinningLine) != 3 {
		t.Errorf("WinningLine len = %d, want 3", len(result.WinningLine))
	}
}

func TestMakeMove_wonSectorBlocked(t *testing.T) {
	// Can't play in an already-won sector.
	game, _ := NewGame(nil)
	var s gameState
	s.WinningLine = []int{}
	s.Status = domain.OpenGameStatus
	s.MoveNumber = 0
	s.SectorToPlay = nil // free choice
	s.SectorsOwned[0] = intPtr(0)
	data, _ := json.Marshal(s)
	game.SetGameState(data)

	moveJSON, _ := json.Marshal(moveData{Position: 1}) // sector 0
	if err := game.MakeMove(0, moveJSON); err == nil {
		t.Error("expected error when playing in a won sector")
	}
}

func TestHandleTimedEvent_perMove_makesRandomMove(t *testing.T) {
	game, _ := NewGame(json.RawMessage(`{"time_control":"per_move","time_per_move":30,"total_time":300}`))
	scheduler := newSchedulerStub()
	game.Initialize(scheduler)

	if err := game.HandleTimedEvent("turn-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var s gameState
	if err := json.Unmarshal(game.GetPublicState(), &s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.MoveNumber != 1 {
		t.Errorf("MoveNumber = %d, want 1 after timed move", s.MoveNumber)
	}
}

func TestHandleTimedEvent_perMove_staleTurnIgnored(t *testing.T) {
	game, _ := NewGame(json.RawMessage(`{"time_control":"per_move","time_per_move":30,"total_time":300}`))
	game.Initialize(newSchedulerStub())

	// turn-0 is stale — the first turn's timer is turn-1
	if err := game.HandleTimedEvent("turn-0"); err == nil {
		t.Error("expected error for stale timed event")
	}
}

func TestChessClock_timerHandoffOnMove(t *testing.T) {
	game, _ := NewGame(json.RawMessage(`{"time_control":"chess_clock","time_per_move":30,"total_time":300}`))
	scheduler := newSchedulerStub()
	game.Initialize(scheduler)

	moveJSON, _ := json.Marshal(moveData{Position: 0})
	if err := game.MakeMove(0, moveJSON); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var s gameState
	if err := json.Unmarshal(game.GetPublicState(), &s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Player 0's timer should be cancelled and player 1's scheduled.
	cancelled := map[string]bool{}
	for _, id := range scheduler.cancelled {
		cancelled[id] = true
	}
	if !cancelled["turn-1"] {
		t.Error("expected turn-1 to be cancelled after player 0 moves")
	}
	if _, ok := scheduler.scheduled["turn-2"]; !ok {
		t.Error("expected turn-2 to be scheduled after player 0 moves")
	}
	// Player 1's remaining budget is untouched; player 0's is at most the initial 300 s.
	if s.RemainingTime[1] != 300 {
		t.Errorf("RemainingTime[1] = %d, want 300 (player 1 has not moved)", s.RemainingTime[1])
	}
	if s.RemainingTime[0] > 300 {
		t.Errorf("RemainingTime[0] = %d, must not exceed initial budget of 300", s.RemainingTime[0])
	}
}

func TestHandleTimedEvent_chessClock_opponentWins(t *testing.T) {
	game, _ := NewGame(json.RawMessage(`{"time_control":"chess_clock","time_per_move":30,"total_time":300}`))
	game.Initialize(newSchedulerStub())

	if err := game.HandleTimedEvent("turn-1"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var s gameState
	if err := json.Unmarshal(game.GetPublicState(), &s); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.Status != domain.FinishedGameStatus {
		t.Errorf("status = %q, want %q after chess clock timeout", s.Status, domain.FinishedGameStatus)
	}
	if s.Winner == nil || *s.Winner != 1 {
		t.Errorf("winner = %v, want &1 (opponent)", s.Winner)
	}
}

func TestSetGameState_roundtrip(t *testing.T) {
	game, _ := NewGame(nil)
	moveJSON, _ := json.Marshal(moveData{Position: 40})
	if err := game.MakeMove(0, moveJSON); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	saved := game.GetSaveState()

	fresh, _ := NewGame(nil)
	fresh.SetGameState(saved)

	if string(fresh.GetSaveState()) != string(saved) {
		t.Error("state round-trip produced different saved state")
	}
}

func TestServerClockOnlyInClientState(t *testing.T) {
	tests := []struct {
		name           string
		state          func(game *Game) json.RawMessage
		wantServerTime bool
	}{
		{name: "public state carries the deadline and server clock", state: (*Game).GetPublicState, wantServerTime: true},
		{name: "player state carries the deadline and server clock", state: func(game *Game) json.RawMessage { return game.GetPlayerState(0) }, wantServerTime: true},
		{name: "saved state leaves them out", state: (*Game).GetSaveState, wantServerTime: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			game, _ := NewGame(nil)
			game.Initialize(newSchedulerStub())
			before := time.Now().Unix()

			var fields map[string]any
			_ = json.Unmarshal(tc.state(game), &fields)

			if _, hasDeadline := fields["turn_deadline_unix"]; hasDeadline != tc.wantServerTime {
				t.Errorf("has turn_deadline_unix = %v, want %v", hasDeadline, tc.wantServerTime)
			}
			serverNow, hasServerTime := fields["server_now_unix"].(float64)
			if hasServerTime != tc.wantServerTime {
				t.Fatalf("has server_now_unix = %v, want %v", hasServerTime, tc.wantServerTime)
			}
			if hasServerTime && (int64(serverNow) < before || int64(serverNow) > time.Now().Unix()) {
				t.Errorf("server_now_unix = %d, want the current time", int64(serverNow))
			}
		})
	}
}

func TestRollbackKeepsATimerForTheRestoredTurn(t *testing.T) {
	tests := []struct {
		name     string
		settings string
	}{
		{name: "per move", settings: `{"time_control":"per_move","time_per_move":30,"total_time":300}`},
		{name: "chess clock", settings: `{"time_control":"chess_clock","time_per_move":30,"total_time":300}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			game, _ := NewGame(json.RawMessage(tc.settings))
			game.Initialize(newSchedulerStub())
			checkpoint := game.GetSaveState()
			moveJSON, _ := json.Marshal(moveData{Position: 40})
			if err := game.MakeMove(0, moveJSON); err != nil {
				t.Fatalf("move: %v", err)
			}

			game.SetGameState(checkpoint)

			if err := game.HandleTimedEvent("turn-3"); err != nil {
				t.Errorf("the timer started by the rollback was rejected: %v", err)
			}
		})
	}
}

func TestChessClockRestoreOutOfTimeLosesThroughTimeout(t *testing.T) {
	game, _ := NewGame(json.RawMessage(`{"time_control":"chess_clock","time_per_move":30,"total_time":300}`))
	scheduler := newSchedulerStub()
	game.Initialize(scheduler)
	outOfTime := json.RawMessage(`{"moves":[` + strings.Repeat("null,", 80) + `null],"sectors_owned":[null,null,null,null,null,null,null,null,null],` +
		`"winning_line":[],"move_number":0,"status":"open","remaining_time":[0,300]}`)

	game.SetGameState(outOfTime)
	statusAfterRestore := game.GetGameStatus()
	err := game.HandleTimedEvent("turn-2")

	if statusAfterRestore != domain.OpenGameStatus {
		t.Errorf("status after restore = %s, want open until the timeout is handled", statusAfterRestore)
	}
	if scheduler.scheduled["turn-2"] != 0 {
		t.Errorf("timer for the out-of-time player = %v, want an immediate timeout", scheduler.scheduled["turn-2"])
	}
	if err != nil || game.GetGameStatus() != domain.FinishedGameStatus || *game.state.Winner != 1 {
		t.Errorf("after the timeout: error %v, status %s, want player 1 to win", err, game.GetGameStatus())
	}
}
