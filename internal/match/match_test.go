package match

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

var (
	Player1 = domain.PlayerId{UserId: "Player1"}
	Player2 = domain.PlayerId{UserId: "Player2"}
)

// --- Stubs ---

type GameStub struct {
	initialize       func(scheduler domain.EventScheduler)
	makeMove         func(playerPosition domain.PlayerPositionNumber, moveData json.RawMessage) error
	handleTimedEvent func(eventID string) error
	getPublicState   func() json.RawMessage
	getPlayerState   func(playerPosition domain.PlayerPositionNumber) json.RawMessage
	getSaveState     func() json.RawMessage
	getGameStatus    func() string
	setGameState     func(gameState json.RawMessage)
}

func (g GameStub) Initialize(scheduler domain.EventScheduler) {
	if g.initialize != nil {
		g.initialize(scheduler)
	}
}

func (g GameStub) MakeMove(playerPosition domain.PlayerPositionNumber, moveData json.RawMessage) error {
	return g.makeMove(playerPosition, moveData)
}

func (g GameStub) HandleTimedEvent(eventID string) error {
	if g.handleTimedEvent != nil {
		return g.handleTimedEvent(eventID)
	}
	return nil
}

func (g GameStub) GetPublicState() json.RawMessage {
	return g.getPublicState()
}

func (g GameStub) GetPlayerState(playerPosition domain.PlayerPositionNumber) json.RawMessage {
	return g.getPlayerState(playerPosition)
}

func (g GameStub) GetSaveState() json.RawMessage {
	return g.getSaveState()
}

func (g GameStub) GetGameStatus() string {
	return g.getGameStatus()
}

func (g GameStub) SetGameState(gameState json.RawMessage) {
	g.setGameState(gameState)
}

type MatchDbServiceStub struct {
	saveGameAction       func(ctx context.Context, gameId string, record GameActionRecord) error
	getCurrentEventCount func(ctx context.Context, gameId string) (int, error)
}

func (s MatchDbServiceStub) SaveGameAction(ctx context.Context, gameId string, record GameActionRecord) error {
	if s.saveGameAction != nil {
		return s.saveGameAction(ctx, gameId, record)
	}
	return nil
}

func (s MatchDbServiceStub) GetCurrentEventCount(ctx context.Context, gameId string) (int, error) {
	if s.getCurrentEventCount != nil {
		return s.getCurrentEventCount(ctx, gameId)
	}
	return 0, nil
}

// --- Helpers ---

// makePassthroughDb builds a MatchDbServiceStub that returns saveErr from SaveGameAction.
func makePassthroughDb(saveErr error) MatchDbServiceStub {
	return MatchDbServiceStub{
		saveGameAction: func(_ context.Context, _ string, _ GameActionRecord) error {
			return saveErr
		},
	}
}

// makeCountingGameStub creates a GameStub backed by an integer counter.
// A move payload of json `true` increments the counter; anything else returns an error.
// GetSaveState/SetGameState serialise and restore the counter for rollback testing.
// GetPlayerState returns the position number as JSON; GetPublicState returns `"public"`.
func makeCountingGameStub(initial int, status string) (*int, GameStub) {
	state := initial
	return &state, GameStub{
		getSaveState: func() json.RawMessage {
			b, _ := json.Marshal(state)
			return b
		},
		setGameState: func(gameState json.RawMessage) {
			_ = json.Unmarshal(gameState, &state)
		},
		makeMove: func(_ domain.PlayerPositionNumber, move json.RawMessage) error {
			var valid bool
			if err := json.Unmarshal(move, &valid); err != nil || !valid {
				return errors.New("invalid move")
			}
			state++
			return nil
		},
		getPublicState: func() json.RawMessage { return json.RawMessage(`"public"`) },
		getPlayerState: func(pos domain.PlayerPositionNumber) json.RawMessage {
			b, _ := json.Marshal(pos)
			return b
		},
		getGameStatus: func() string { return status },
	}
}

// makeMatch builds a Match with Player1 at position 0 and Player2 at position 1.
func makeMatch(game Game, db MatchDbService) *Match {
	return &Match{
		subscribers: make(map[int]Subscriber),
		positionToPlayer: map[domain.PlayerPositionNumber]domain.PlayerId{
			0: Player1,
			1: Player2,
		},
		connectedPlayers: make(map[domain.PlayerId]int),
		game:             game,
		dbService:        db,
		eventCount:       3,
	}
}

// --- Test helpers ---

func assertErrorMessage(t *testing.T, ch <-chan json.RawMessage, wantSeq int, wantMsg string) {
	t.Helper()
	select {
	case msg := <-ch:
		var update GameUpdate
		if err := json.Unmarshal(msg, &update); err != nil {
			t.Errorf("could not unmarshal GameUpdate: %v", err)
			return
		}
		if update.MessageType != domain.ErrorUpdateType {
			t.Errorf("MessageType = %s, want %s", update.MessageType, domain.ErrorUpdateType)
		}
		if update.SequenceNumber != wantSeq {
			t.Errorf("SequenceNumber = %d, want %d", update.SequenceNumber, wantSeq)
		}
		var payload ErrorPayload
		if err := json.Unmarshal(update.Payload, &payload); err != nil {
			t.Errorf("could not unmarshal ErrorPayload: %v", err)
		} else if payload.Message != wantMsg {
			t.Errorf("Message = %q, want %q", payload.Message, wantMsg)
		}
	default:
		t.Error("channel had no message")
	}
}

func assertUpdateMessage(t *testing.T, ch <-chan json.RawMessage, wantSeq int, wantPayload json.RawMessage) {
	t.Helper()
	select {
	case msg := <-ch:
		var update GameUpdate
		if err := json.Unmarshal(msg, &update); err != nil {
			t.Errorf("could not unmarshal GameUpdate: %v", err)
			return
		}
		if update.SequenceNumber != wantSeq {
			t.Errorf("SequenceNumber = %d, want %d", update.SequenceNumber, wantSeq)
		}
		if string(update.Payload) != string(wantPayload) {
			t.Errorf("Payload = %s, want %s", update.Payload, wantPayload)
		}
	default:
		t.Error("channel had no message")
	}
}

// --- Tests ---

func TestCreateMatch(t *testing.T) {
	positions := map[domain.PlayerPositionNumber]domain.PlayerId{0: Player1, 1: Player2}

	t.Run("GetCurrentEventCount error returns ErrDatabase", func(t *testing.T) {
		db := MatchDbServiceStub{
			getCurrentEventCount: func(_ context.Context, _ string) (int, error) {
				return 0, domain.ErrDatabase
			},
		}
		_, err := CreateMatch(context.Background(), GameStub{}, "game1", positions, db)
		if !errors.Is(err, domain.ErrDatabase) {
			t.Errorf("got err %v, want ErrDatabase", err)
		}
	})

	t.Run("seeds eventCount from DB", func(t *testing.T) {
		db := MatchDbServiceStub{
			getCurrentEventCount: func(_ context.Context, _ string) (int, error) { return 7, nil },
		}
		m, err := CreateMatch(context.Background(), GameStub{}, "game1", positions, db)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if m.eventCount != 7 {
			t.Errorf("eventCount = %d, want 7", m.eventCount)
		}
	})
}

func TestAddSubscriber(t *testing.T) {
	t.Run("stores subscriber and returns non-nil channel", func(t *testing.T) {
		m := &Match{subscribers: make(map[int]Subscriber)}
		ch, id := m.AddSubscriber(Player1)
		if id != 0 {
			t.Errorf("sub id = %d, want 0", id)
		}
		if ch == nil {
			t.Error("expected non-nil channel")
		}
		if sub, ok := m.subscribers[id]; !ok {
			t.Error("subscriber not stored")
		} else if sub.player != Player1 {
			t.Errorf("stored player = %v, want %v", sub.player, Player1)
		}
	})

	t.Run("queues InitAction then ConnectedAction on the input channel", func(t *testing.T) {
		inputChannel := make(chan MatchAction, ChannelSize)
		m := &Match{
			subscribers:  make(map[int]Subscriber),
			inputChannel: inputChannel,
		}

		m.AddSubscriber(Player1)

		select {
		case action := <-inputChannel:
			if action.ActionType != InitAction {
				t.Errorf("first action type = %d, want InitAction (%d)", action.ActionType, InitAction)
			}
		default:
			t.Error("no init action queued on inputChannel")
		}
		select {
		case action := <-inputChannel:
			if action.ActionType != ConnectedAction {
				t.Errorf("second action type = %d, want ConnectedAction (%d)", action.ActionType, ConnectedAction)
			}
			if action.UserId != Player1 {
				t.Errorf("userId = %v, want %v", action.UserId, Player1)
			}
		case <-time.After(100 * time.Millisecond):
			t.Error("no connected action queued on inputChannel within timeout")
		}
	})
}

func Test_handleInit(t *testing.T) {
	t.Run("sends player state to a subscriber in the game", func(t *testing.T) {
		_, game := makeCountingGameStub(0, domain.OpenGameStatus)
		m := makeMatch(game, MatchDbServiceStub{})
		ch, _ := m.AddSubscriber(Player1)

		m.handleInit(Player1)

		// Player1 is at position 0; getPlayerState returns the position number as JSON.
		assertUpdateMessage(t, ch, 3, json.RawMessage(`0`))
	})

	t.Run("sends public state to a spectator not in the game", func(t *testing.T) {
		_, game := makeCountingGameStub(0, domain.OpenGameStatus)
		m := makeMatch(game, MatchDbServiceStub{})
		spectator := domain.PlayerId{UserId: "spectator"}
		ch, _ := m.AddSubscriber(spectator)

		m.handleInit(spectator)

		assertUpdateMessage(t, ch, 3, json.RawMessage(`"public"`))
	})

	t.Run("sends state only to the matching player's subscribers", func(t *testing.T) {
		_, game := makeCountingGameStub(0, domain.OpenGameStatus)
		m := makeMatch(game, MatchDbServiceStub{})
		ch1, _ := m.AddSubscriber(Player1)
		ch2, _ := m.AddSubscriber(Player2)

		m.handleInit(Player1)

		assertUpdateMessage(t, ch1, 3, json.RawMessage(`0`))
		select {
		case <-ch2:
			t.Error("Player2 channel received a message, want none")
		default:
		}
	})
}

func TestRemoveSubscriber(t *testing.T) {
	t.Run("removes subscriber and closes channel", func(t *testing.T) {
		m := &Match{subscribers: make(map[int]Subscriber), inputChannel: make(chan MatchAction, ChannelSize)}
		ch, id := m.AddSubscriber(Player1)
		m.RemoveSubscriber(id)

		if _, ok := m.subscribers[id]; ok {
			t.Error("subscriber still present after removal")
		}
		if _, open := <-ch; open {
			t.Error("channel still open after removal")
		}
	})

	t.Run("queues a DisconnectedAction on remove", func(t *testing.T) {
		inputChannel := make(chan MatchAction, ChannelSize)
		m := &Match{subscribers: make(map[int]Subscriber), inputChannel: inputChannel}
		_, id := m.AddSubscriber(Player1)
		// drain init and connected actions
		<-inputChannel
		<-inputChannel

		m.RemoveSubscriber(id)

		select {
		case action := <-inputChannel:
			if action.ActionType != DisconnectedAction {
				t.Errorf("action type = %d, want DisconnectedAction (%d)", action.ActionType, DisconnectedAction)
			}
			if action.UserId != Player1 {
				t.Errorf("userId = %v, want %v", action.UserId, Player1)
			}
		case <-time.After(100 * time.Millisecond):
			t.Error("no disconnected action queued on inputChannel within timeout")
		}
	})

	t.Run("removing non-existent id is a no-op", func(t *testing.T) {
		m := &Match{subscribers: make(map[int]Subscriber), inputChannel: make(chan MatchAction, ChannelSize)}
		m.RemoveSubscriber(999)
	})

	t.Run("does not cancel match when last subscriber leaves", func(t *testing.T) {
		cancelled := false
		m := &Match{
			subscribers:  make(map[int]Subscriber),
			inputChannel: make(chan MatchAction, ChannelSize),
			cancel:       func() { cancelled = true },
		}
		_, id := m.AddSubscriber(Player1)
		m.RemoveSubscriber(id)

		if cancelled {
			t.Error("match should not cancel when last subscriber leaves")
		}
	})
}

func Test_handleMoveAction(t *testing.T) {
	ctx := context.Background()
	validMove := json.RawMessage(`true`)
	invalidMove := json.RawMessage(`false`)

	t.Run("player not in position gets error", func(t *testing.T) {
		statePtr, game := makeCountingGameStub(0, domain.OpenGameStatus)
		m := makeMatch(game, MatchDbServiceStub{})
		unknownPlayer := domain.PlayerId{UserId: "unknown"}
		ch, _ := m.AddSubscriber(unknownPlayer)

		m.handleMoveAction(ctx, unknownPlayer, validMove)

		assertErrorMessage(t, ch, 3, "can not make move without being in the game")
		if *statePtr != 0 {
			t.Errorf("state = %d, want 0 (no move made)", *statePtr)
		}
	})

	t.Run("invalid move gets error", func(t *testing.T) {
		statePtr, game := makeCountingGameStub(0, domain.OpenGameStatus)
		m := makeMatch(game, MatchDbServiceStub{})
		ch, _ := m.AddSubscriber(Player1)

		m.handleMoveAction(ctx, Player1, invalidMove)

		assertErrorMessage(t, ch, 3, "tried to make invalid move")
		if *statePtr != 0 {
			t.Errorf("state = %d, want 0 (no move made)", *statePtr)
		}
	})

	t.Run("SaveGameAction failure rolls back game state", func(t *testing.T) {
		statePtr, game := makeCountingGameStub(0, domain.OpenGameStatus)
		m := makeMatch(game, makePassthroughDb(domain.ErrDatabase))
		ch, _ := m.AddSubscriber(Player1)

		m.handleMoveAction(ctx, Player1, validMove)

		assertErrorMessage(t, ch, 3, "internal server error")
		if *statePtr != 0 {
			t.Errorf("state = %d, want 0 (rolled back)", *statePtr)
		}
	})

	t.Run("successful move broadcasts player-specific state", func(t *testing.T) {
		statePtr, game := makeCountingGameStub(0, domain.OpenGameStatus)
		m := makeMatch(game, makePassthroughDb(nil))
		player1Ch, _ := m.AddSubscriber(Player1)
		player2Ch, _ := m.AddSubscriber(Player2)
		spectatorCh, _ := m.AddSubscriber(domain.PlayerId{UserId: "spectator"})

		m.handleMoveAction(ctx, Player1, validMove)

		if *statePtr != 1 {
			t.Errorf("state = %d, want 1", *statePtr)
		}
		p1Payload, _ := json.Marshal(domain.PlayerPositionNumber(0))
		assertUpdateMessage(t, player1Ch, 3, p1Payload)
		p2Payload, _ := json.Marshal(domain.PlayerPositionNumber(1))
		assertUpdateMessage(t, player2Ch, 3, p2Payload)
		assertUpdateMessage(t, spectatorCh, 3, json.RawMessage(`"public"`))
	})

	t.Run("game status is passed through to SaveGameAction", func(t *testing.T) {
		_, game := makeCountingGameStub(0, domain.FinishedGameStatus)
		var capturedStatus string
		db := MatchDbServiceStub{
			saveGameAction: func(_ context.Context, _ string, record GameActionRecord) error {
				capturedStatus = record.GameStatus
				return nil
			},
		}
		m := makeMatch(game, db)

		m.handleMoveAction(ctx, Player1, validMove)

		if capturedStatus != domain.FinishedGameStatus {
			t.Errorf("gameStatus = %q, want %q", capturedStatus, domain.FinishedGameStatus)
		}
	})

	t.Run("finished game cancels the match", func(t *testing.T) {
		cancelled := false
		_, game := makeCountingGameStub(0, domain.FinishedGameStatus)
		m := makeMatch(game, makePassthroughDb(nil))
		m.cancel = func() { cancelled = true }

		m.handleMoveAction(ctx, Player1, validMove)

		if !cancelled {
			t.Error("expected match to be cancelled after game finishes")
		}
	})

	t.Run("open game does not cancel the match", func(t *testing.T) {
		cancelled := false
		_, game := makeCountingGameStub(0, domain.OpenGameStatus)
		m := makeMatch(game, makePassthroughDb(nil))
		m.cancel = func() { cancelled = true }

		m.handleMoveAction(ctx, Player1, validMove)

		if cancelled {
			t.Error("match should not cancel for an open game status")
		}
	})
}

func Test_broadcast(t *testing.T) {
	payloadFor := func(player domain.PlayerId) json.RawMessage {
		b, _ := json.Marshal(player)
		return b
	}

	t.Run("all subscribers receive their payload", func(t *testing.T) {
		m := &Match{subscribers: make(map[int]Subscriber)}
		ch1, _ := m.AddSubscriber(Player1)
		ch2, _ := m.AddSubscriber(Player2)

		m.broadcast(1, domain.StateUpdateType, payloadFor)

		p1, _ := json.Marshal(Player1)
		p2, _ := json.Marshal(Player2)
		assertUpdateMessage(t, ch1, 1, p1)
		assertUpdateMessage(t, ch2, 1, p2)
	})

	t.Run("removes blocked subscriber", func(t *testing.T) {
		blockedChan := make(chan json.RawMessage, 1)
		blockedChan <- []byte("blocker")
		blockedId := 0
		m := &Match{
			subscribers: map[int]Subscriber{blockedId: {Player1, blockedChan}},
			subCount:    1,
		}
		openChan, _ := m.AddSubscriber(Player2)

		m.broadcast(1, domain.StateUpdateType, payloadFor)

		p2, _ := json.Marshal(Player2)
		assertUpdateMessage(t, openChan, 1, p2)
		if _, ok := m.subscribers[blockedId]; ok {
			t.Error("blocked subscriber was not removed")
		}
	})

	t.Run("invalid payload sends error message", func(t *testing.T) {
		m := &Match{subscribers: make(map[int]Subscriber)}
		ch, _ := m.AddSubscriber(Player1)

		m.broadcast(5, domain.StateUpdateType, func(domain.PlayerId) json.RawMessage {
			return json.RawMessage("not valid json")
		})

		assertErrorMessage(t, ch, 5, "missing update")
	})
}

func Test_handleTimedEvent(t *testing.T) {
	ctx := context.Background()

	makeTimedEventGame := func(err error) (*int, GameStub) {
		state := 0
		return &state, GameStub{
			handleTimedEvent: func(_ string) error {
				if err != nil {
					return err
				}
				state++
				return nil
			},
			getSaveState: func() json.RawMessage {
				b, _ := json.Marshal(state)
				return b
			},
			setGameState: func(gs json.RawMessage) {
				_ = json.Unmarshal(gs, &state)
			},
			getPublicState: func() json.RawMessage { return json.RawMessage(`"public"`) },
			getPlayerState: func(pos domain.PlayerPositionNumber) json.RawMessage {
				b, _ := json.Marshal(pos)
				return b
			},
			getGameStatus: func() string { return domain.OpenGameStatus },
		}
	}

	t.Run("game returns error is a no-op", func(t *testing.T) {
		statePtr, game := makeTimedEventGame(errors.New("stale timer"))
		m := makeMatch(game, MatchDbServiceStub{})
		ch, _ := m.AddSubscriber(Player1)

		m.handleTimedEvent(ctx, "turn_0")

		select {
		case msg := <-ch:
			t.Errorf("unexpected broadcast: %s", msg)
		default:
		}
		if *statePtr != 0 {
			t.Errorf("state = %d, want 0 (no change)", *statePtr)
		}
	})

	t.Run("SaveGameAction failure rolls back game state", func(t *testing.T) {
		statePtr, game := makeTimedEventGame(nil)
		m := makeMatch(game, makePassthroughDb(domain.ErrDatabase))
		ch, _ := m.AddSubscriber(Player1)

		m.handleTimedEvent(ctx, "turn_0")

		select {
		case msg := <-ch:
			t.Errorf("unexpected broadcast: %s", msg)
		default:
		}
		if *statePtr != 0 {
			t.Errorf("state = %d, want 0 (rolled back)", *statePtr)
		}
	})

	t.Run("successful timed event broadcasts new state to all subscribers", func(t *testing.T) {
		statePtr, game := makeTimedEventGame(nil)
		m := makeMatch(game, makePassthroughDb(nil))
		player1Ch, _ := m.AddSubscriber(Player1)
		spectatorCh, _ := m.AddSubscriber(domain.PlayerId{UserId: "spectator"})

		m.handleTimedEvent(ctx, "turn_0")

		if *statePtr != 1 {
			t.Errorf("state = %d, want 1", *statePtr)
		}
		p1Payload, _ := json.Marshal(domain.PlayerPositionNumber(0))
		assertUpdateMessage(t, player1Ch, 3, p1Payload)
		assertUpdateMessage(t, spectatorCh, 3, json.RawMessage(`"public"`))
	})

	t.Run("finished game cancels the match", func(t *testing.T) {
		cancelled := false
		state := 0
		game := GameStub{
			handleTimedEvent: func(_ string) error { state++; return nil },
			getSaveState:     func() json.RawMessage { b, _ := json.Marshal(state); return b },
			setGameState:     func(gs json.RawMessage) { _ = json.Unmarshal(gs, &state) },
			getPublicState:   func() json.RawMessage { return json.RawMessage(`"public"`) },
			getPlayerState:   func(_ domain.PlayerPositionNumber) json.RawMessage { return json.RawMessage(`"p"`) },
			getGameStatus:    func() string { return domain.FinishedGameStatus },
		}
		m := makeMatch(game, makePassthroughDb(nil))
		m.cancel = func() { cancelled = true }

		m.handleTimedEvent(ctx, "turn_0")

		if !cancelled {
			t.Error("expected match to be cancelled after game finishes")
		}
	})
}

func TestHandleConnected(t *testing.T) {
	t.Run("increments connected count and broadcasts connection update", func(t *testing.T) {
		_, game := makeCountingGameStub(0, domain.OpenGameStatus)
		m := makeMatch(game, MatchDbServiceStub{})
		ch, _ := m.AddSubscriber(Player1)

		m.handleConnected(Player1)

		if m.connectedPlayers[Player1] != 1 {
			t.Errorf("connectedPlayers[Player1] = %d, want 1", m.connectedPlayers[Player1])
		}
		select {
		case msg := <-ch:
			var update GameUpdate
			if err := json.Unmarshal(msg, &update); err != nil {
				t.Fatalf("unmarshal GameUpdate: %v", err)
			}
			if update.MessageType != domain.ConnectionUpdateType {
				t.Errorf("type = %q, want %q", update.MessageType, domain.ConnectionUpdateType)
			}
			if len(update.ConnectedPositions) != 1 || update.ConnectedPositions[0] != 0 {
				t.Errorf("connected positions = %v, want [0]", update.ConnectedPositions)
			}
		default:
			t.Error("no connection update sent after handleConnected")
		}
	})
}

func TestHandleDisconnected(t *testing.T) {
	t.Run("decrements and removes count on full disconnect, broadcasts update", func(t *testing.T) {
		_, game := makeCountingGameStub(0, domain.OpenGameStatus)
		m := makeMatch(game, MatchDbServiceStub{})
		m.connectedPlayers[Player1] = 1
		ch, _ := m.AddSubscriber(Player2)

		m.handleDisconnected(Player1)

		if _, ok := m.connectedPlayers[Player1]; ok {
			t.Error("Player1 still in connectedPlayers after full disconnect")
		}
		select {
		case msg := <-ch:
			var update GameUpdate
			if err := json.Unmarshal(msg, &update); err != nil {
				t.Fatalf("unmarshal GameUpdate: %v", err)
			}
			if update.MessageType != domain.ConnectionUpdateType {
				t.Errorf("type = %q, want %q", update.MessageType, domain.ConnectionUpdateType)
			}
			if len(update.ConnectedPositions) != 0 {
				t.Errorf("connected positions = %v, want []", update.ConnectedPositions)
			}
		default:
			t.Error("no connection update sent after handleDisconnected")
		}
	})

	t.Run("does not remove entry when count stays above zero", func(t *testing.T) {
		_, game := makeCountingGameStub(0, domain.OpenGameStatus)
		m := makeMatch(game, MatchDbServiceStub{})
		m.connectedPlayers[Player1] = 2
		ch, _ := m.AddSubscriber(Player1)

		m.handleDisconnected(Player1)
		<-ch

		if m.connectedPlayers[Player1] != 1 {
			t.Errorf("connectedPlayers[Player1] = %d, want 1", m.connectedPlayers[Player1])
		}
	})
}

func Test_handleInit_playerPosition(t *testing.T) {
	tests := []struct {
		name          string
		userId        domain.PlayerId
		wantPlayerPos *int
	}{
		{"player in game gets their position", Player1, func() *int { p := 0; return &p }()},
		{"spectator gets nil position", domain.PlayerId{UserId: "spectator"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, game := makeCountingGameStub(0, domain.OpenGameStatus)
			m := makeMatch(game, MatchDbServiceStub{})
			ch, _ := m.AddSubscriber(tt.userId)

			m.handleInit(tt.userId)

			select {
			case msg := <-ch:
				var update GameUpdate
				if err := json.Unmarshal(msg, &update); err != nil {
					t.Fatalf("unmarshal GameUpdate: %v", err)
				}
				if tt.wantPlayerPos == nil {
					if update.PlayerPosition != nil {
						t.Errorf("player_position = %v, want nil", *update.PlayerPosition)
					}
				} else {
					if update.PlayerPosition == nil {
						t.Error("player_position is nil, want non-nil")
					} else if *update.PlayerPosition != *tt.wantPlayerPos {
						t.Errorf("player_position = %d, want %d", *update.PlayerPosition, *tt.wantPlayerPos)
					}
				}
			default:
				t.Error("no init message sent")
			}
		})
	}
}
