package lobby

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/AlexWendland/go-games-site/internal/domain"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

var (
	Player1 = domain.PlayerId{UserId: "Player1"}
	Player2 = domain.PlayerId{UserId: "Player2"}
)

// --- Stubs ---

type GameSettingsStub struct {
	getMaxPlayers    func() domain.PlayerPositionNumber
	validateSettings func(proposed json.RawMessage) error
	applySettings    func(proposed json.RawMessage)
	getSettings      func() json.RawMessage
}

func (g GameSettingsStub) GetMaxPlayers() domain.PlayerPositionNumber {
	return g.getMaxPlayers()
}

func (g GameSettingsStub) ValidateSettings(proposed json.RawMessage) error {
	if g.validateSettings != nil {
		return g.validateSettings(proposed)
	}
	return nil
}

func (g GameSettingsStub) ApplySettings(proposed json.RawMessage) {
	if g.applySettings != nil {
		g.applySettings(proposed)
	}
}

func (g GameSettingsStub) GetSettings() json.RawMessage {
	if g.getSettings != nil {
		return g.getSettings()
	}
	return json.RawMessage(`{}`)
}

// --- Helpers ---

func makeLobbyLobby(positions []domain.PlayerPosition, maxPlayers domain.PlayerPositionNumber) *Lobby {
	positionToPlayer := make(map[domain.PlayerPositionNumber]domain.PlayerId)
	for _, pp := range positions {
		positionToPlayer[pp.Position] = pp.Player
	}
	return &Lobby{
		subscribers:      make(map[int]Subscriber),
		positionToPlayer: positionToPlayer,
		connectedPlayers: make(map[domain.PlayerId]int),
		game:             GameSettingsStub{getMaxPlayers: func() domain.PlayerPositionNumber { return maxPlayers }},
		messageCount:     0,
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

func playerIdPayload(t *testing.T, player domain.PlayerId) json.RawMessage {
	t.Helper()
	payload, err := json.Marshal(player)
	if err != nil {
		t.Fatalf("failed to marshal player id: %v", err)
	}
	return payload
}

func assertLobbyBroadcast(t *testing.T, ch <-chan json.RawMessage, wantSeq int, wantPlayers []domain.PlayerPosition) {
	t.Helper()
	select {
	case msg := <-ch:
		var update GameUpdate
		if err := json.Unmarshal(msg, &update); err != nil {
			t.Fatalf("could not unmarshal GameUpdate: %v", err)
		}
		if update.MessageType != domain.LobbyUpdateType {
			t.Errorf("MessageType = %s, want %s", update.MessageType, domain.LobbyUpdateType)
		}
		if update.SequenceNumber != wantSeq {
			t.Errorf("SequenceNumber = %d, want %d", update.SequenceNumber, wantSeq)
		}
		var payload LobbyUpdatePayload
		if err := json.Unmarshal(update.Payload, &payload); err != nil {
			t.Fatalf("could not unmarshal LobbyUpdatePayload: %v", err)
		}
		opts := cmp.Options{
			cmpopts.SortSlices(func(a, b domain.PlayerPosition) bool { return a.Position < b.Position }),
			cmpopts.EquateEmpty(),
		}
		if diff := cmp.Diff(wantPlayers, payload.Players, opts...); diff != "" {
			t.Errorf("lobby players mismatch (-want +got):\n%s", diff)
		}
	default:
		t.Error("channel had no lobby broadcast")
	}
}

// --- Tests ---

func TestCreateLobby(t *testing.T) {
	game := GameSettingsStub{getMaxPlayers: func() domain.PlayerPositionNumber { return 2 }}
	onStart := func(map[domain.PlayerPositionNumber]domain.PlayerId, json.RawMessage) (string, error) {
		return "match-id", nil
	}

	lobby := CreateLobby("abcde", "tictactoe", Player1, game, onStart)

	if lobby.gameId != "abcde" {
		t.Errorf("gameId = %s, want abcde", lobby.gameId)
	}
	if lobby.hostId != Player1 {
		t.Errorf("hostId = %v, want %v", lobby.hostId, Player1)
	}
	if len(lobby.positionToPlayer) != 0 {
		t.Error("expected empty positionToPlayer")
	}
	if lobby.subscribers == nil {
		t.Error("expected non-nil subscribers map")
	}
}

func TestAddSubscriber(t *testing.T) {
	t.Run("stores subscriber and returns non-nil channel", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber)}
		ch, id := l.AddSubscriber(Player1)
		if id != 0 {
			t.Errorf("sub id = %d, want 0", id)
		}
		if ch == nil {
			t.Error("expected non-nil channel")
		}
		if sub, ok := l.subscribers[id]; !ok {
			t.Error("subscriber not stored")
		} else if sub.player != Player1 {
			t.Errorf("stored player = %v, want %v", sub.player, Player1)
		}
	})

	t.Run("ids increment across multiple subscribers", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber)}
		_, id1 := l.AddSubscriber(Player1)
		_, id2 := l.AddSubscriber(Player2)
		if id1 != 0 {
			t.Errorf("first sub id = %d, want 0", id1)
		}
		if id2 != 1 {
			t.Errorf("second sub id = %d, want 1", id2)
		}
	})

	t.Run("same player can hold two subscriptions with distinct channels", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber)}
		ch1, id1 := l.AddSubscriber(Player1)
		ch2, id2 := l.AddSubscriber(Player1)
		if id1 == id2 {
			t.Errorf("expected distinct ids, both got %d", id1)
		}
		if ch1 == ch2 {
			t.Error("expected distinct channels for two subscriptions")
		}
	})
}

func TestRemoveSubscriber_cancel(t *testing.T) {
	tests := []struct {
		name           string
		toAdd          []domain.PlayerId
		removeIdx      int
		expectedCancel bool
	}{
		{"subscriber remains", []domain.PlayerId{Player1, Player2}, 0, false},
		{"last subscriber removed", []domain.PlayerId{Player1}, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cancelled := false
			l := &Lobby{subscribers: make(map[int]Subscriber), cancel: func() { cancelled = true }}
			ids := make([]int, len(tt.toAdd))
			for i, p := range tt.toAdd {
				_, ids[i] = l.AddSubscriber(p)
			}
			l.RemoveSubscriber(ids[tt.removeIdx])
			if cancelled != tt.expectedCancel {
				t.Errorf("cancelled = %v, want %v", cancelled, tt.expectedCancel)
			}
		})
	}

	t.Run("nil cancel does not panic", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber), cancel: nil}
		_, id := l.AddSubscriber(Player1)
		l.RemoveSubscriber(id)
	})
}

func TestRemoveSubscriber(t *testing.T) {
	t.Run("removes subscriber and closes channel", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber)}
		ch1, id1 := l.AddSubscriber(Player1)
		l.RemoveSubscriber(id1)

		if _, ok := l.subscribers[id1]; ok {
			t.Error("subscriber still present after removal")
		}
		if _, open := <-ch1; open {
			t.Error("channel still open after removal")
		}
	})

	t.Run("removing non-existent id is a no-op", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber)}
		l.RemoveSubscriber(999)
	})

	t.Run("only removes target subscriber", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber)}
		_, id1 := l.AddSubscriber(Player1)
		_, id2 := l.AddSubscriber(Player2)

		l.RemoveSubscriber(id1)

		if _, ok := l.subscribers[id1]; ok {
			t.Error("removed subscriber still present")
		}
		if _, ok := l.subscribers[id2]; !ok {
			t.Error("other subscriber was incorrectly removed")
		}
	})
}

func Test_getPlayerPosition(t *testing.T) {
	tests := []struct {
		name             string
		positions        []domain.PlayerPosition
		requestedPlayer  domain.PlayerId
		expectedPosition domain.PlayerPositionNumber
		expectedOk       bool
	}{
		{"empty request", []domain.PlayerPosition{}, Player1, 0, false},
		{"working hit", []domain.PlayerPosition{{Position: 0, Player: Player1}, {Position: 1, Player: Player2}}, Player1, 0, true},
		{"working miss", []domain.PlayerPosition{{Position: 0, Player: Player1}}, Player2, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			positionToPlayer := make(map[domain.PlayerPositionNumber]domain.PlayerId)
			for _, pp := range tt.positions {
				positionToPlayer[pp.Position] = pp.Player
			}
			lobby := Lobby{positionToPlayer: positionToPlayer}
			actualPosition, actualOk := lobby.getPlayerPosition(tt.requestedPlayer)
			if actualOk != tt.expectedOk {
				t.Errorf("expected ok %v but got %v", tt.expectedOk, actualOk)
			}
			if actualPosition != tt.expectedPosition {
				t.Errorf("expected position %d but got %d", tt.expectedPosition, actualPosition)
			}
		})
	}
}

func Test_sendErrorToUser(t *testing.T) {
	t.Run("sends error only to target player", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber)}
		player1Chan, _ := l.AddSubscriber(Player1)
		player2Chan, _ := l.AddSubscriber(Player2)

		l.sendErrorToUser(Player2, 2, "test error")

		assertErrorMessage(t, player2Chan, 2, "test error")
		select {
		case <-player1Chan:
			t.Error("player 1 received message but should not have")
		default:
		}
	})

	t.Run("removes blocked subscriber", func(t *testing.T) {
		blockedChan := make(chan json.RawMessage, 1)
		blockedChan <- []byte("blocker")
		blockedId := 0
		l := &Lobby{
			subscribers: map[int]Subscriber{blockedId: {Player2, blockedChan}},
			subCount:    1,
		}
		openChan, _ := l.AddSubscriber(Player2)

		l.sendErrorToUser(Player2, 1, "test error")

		assertErrorMessage(t, openChan, 1, "test error")
		if _, ok := l.subscribers[blockedId]; ok {
			t.Error("blocked subscriber was not removed")
		}
	})

	t.Run("all open subscriptions for target player receive message", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber)}
		ch1, _ := l.AddSubscriber(Player2)
		ch2, _ := l.AddSubscriber(Player2)

		l.sendErrorToUser(Player2, 3, "multi error")

		assertErrorMessage(t, ch1, 3, "multi error")
		assertErrorMessage(t, ch2, 3, "multi error")
	})

	t.Run("player not subscribed is a no-op", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber)}
		l.sendErrorToUser(Player1, 0, "test error")
	})
}

func Test_broadcast(t *testing.T) {
	payloadFor := func(player domain.PlayerId) json.RawMessage {
		return playerIdPayload(t, player)
	}

	t.Run("all subscribers receive their payload", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber)}
		ch1, _ := l.AddSubscriber(Player1)
		ch2, _ := l.AddSubscriber(Player2)

		l.broadcast(1, domain.StateUpdateType, payloadFor)

		assertUpdateMessage(t, ch1, 1, playerIdPayload(t, Player1))
		assertUpdateMessage(t, ch2, 1, playerIdPayload(t, Player2))
	})

	t.Run("removes blocked subscriber", func(t *testing.T) {
		blockedChan := make(chan json.RawMessage, 1)
		blockedChan <- []byte("blocker")
		blockedId := 0
		l := &Lobby{
			subscribers: map[int]Subscriber{blockedId: {Player1, blockedChan}},
			subCount:    1,
		}
		openChan, _ := l.AddSubscriber(Player2)

		l.broadcast(1, domain.StateUpdateType, payloadFor)

		assertUpdateMessage(t, openChan, 1, playerIdPayload(t, Player2))
		if _, ok := l.subscribers[blockedId]; ok {
			t.Error("blocked subscriber was not removed")
		}
	})

	t.Run("invalid payload sends error message to subscriber", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber)}
		ch, _ := l.AddSubscriber(Player1)

		l.broadcast(5, domain.StateUpdateType, func(domain.PlayerId) json.RawMessage {
			return json.RawMessage("not valid json")
		})

		assertErrorMessage(t, ch, 5, "missing update")
	})

	t.Run("no subscribers is a no-op", func(t *testing.T) {
		l := &Lobby{subscribers: make(map[int]Subscriber)}
		l.broadcast(0, domain.StateUpdateType, payloadFor)
	})
}

func Test_handleLeaveLobbyAction(t *testing.T) {
	t.Run("player not in game gets error", func(t *testing.T) {
		l := makeLobbyLobby(nil, 2)
		ch, _ := l.AddSubscriber(Player1)

		err := l.handleLeaveLobbyAction(Player1, 0)

		if err == nil {
			t.Error("expected error, got nil")
		}
		assertErrorMessage(t, ch, 0, "player is not in position 0")
	})

	t.Run("player in game but wrong position gets error", func(t *testing.T) {
		l := makeLobbyLobby([]domain.PlayerPosition{{Position: 1, Player: Player1}}, 2)
		ch, _ := l.AddSubscriber(Player1)

		err := l.handleLeaveLobbyAction(Player1, 0)

		if err == nil {
			t.Error("expected error, got nil")
		}
		assertErrorMessage(t, ch, 0, "player is not in position 0")
		if _, ok := l.positionToPlayer[1]; !ok {
			t.Error("player was incorrectly removed from their actual position")
		}
	})

	t.Run("success removes player from position", func(t *testing.T) {
		l := makeLobbyLobby([]domain.PlayerPosition{
			{Position: 0, Player: Player1},
			{Position: 1, Player: Player2},
		}, 2)

		err := l.handleLeaveLobbyAction(Player1, 0)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if _, ok := l.positionToPlayer[0]; ok {
			t.Error("player still in position after leave")
		}
		if _, ok := l.positionToPlayer[1]; !ok {
			t.Error("other player incorrectly removed")
		}
	})
}

func Test_handleJoinLobbyAction(t *testing.T) {
	t.Run("position already taken gets error", func(t *testing.T) {
		l := makeLobbyLobby([]domain.PlayerPosition{{Position: 0, Player: Player2}}, 2)
		ch, _ := l.AddSubscriber(Player1)

		err := l.handleJoinLobbyAction(Player1, 0)

		if err == nil {
			t.Error("expected error, got nil")
		}
		assertErrorMessage(t, ch, 0, "position 0 already taken")
		if l.positionToPlayer[0] != Player2 {
			t.Error("existing player was displaced from position")
		}
	})

	t.Run("position out of range gets error", func(t *testing.T) {
		l := makeLobbyLobby(nil, 2)
		ch, _ := l.AddSubscriber(Player1)

		err := l.handleJoinLobbyAction(Player1, 2)

		if err == nil {
			t.Error("expected error, got nil")
		}
		assertErrorMessage(t, ch, 0, "position 2 exceeds max players 2")
	})

	t.Run("success adds player to position", func(t *testing.T) {
		l := makeLobbyLobby(nil, 2)

		err := l.handleJoinLobbyAction(Player1, 0)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if player, ok := l.positionToPlayer[0]; !ok || player != Player1 {
			t.Errorf("positionToPlayer[0] = %v, want %v", player, Player1)
		}
	})

	t.Run("player already in game moves to new position", func(t *testing.T) {
		l := makeLobbyLobby([]domain.PlayerPosition{{Position: 0, Player: Player1}}, 2)

		err := l.handleJoinLobbyAction(Player1, 1)

		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
		if _, ok := l.positionToPlayer[0]; ok {
			t.Error("player still in old position after move")
		}
		if player, ok := l.positionToPlayer[1]; !ok || player != Player1 {
			t.Errorf("positionToPlayer[1] = %v, want %v", player, Player1)
		}
	})
}

func Test_handleLobbyAction(t *testing.T) {
	t.Run("invalid payload gets error", func(t *testing.T) {
		l := makeLobbyLobby(nil, 2)
		ch, _ := l.AddSubscriber(Player1)

		l.handleLobbyAction(Player1, json.RawMessage(`not json`))

		assertErrorMessage(t, ch, 0, "invalid lobby action payload")
	})

	t.Run("unknown action gets error", func(t *testing.T) {
		l := makeLobbyLobby(nil, 2)
		ch, _ := l.AddSubscriber(Player1)

		l.handleLobbyAction(Player1, json.RawMessage(`{"action":"teleport","data":{"position":0}}`))

		assertErrorMessage(t, ch, 0, "invalid lobby action")
	})

	t.Run("successful join broadcasts lobby update to all subscribers", func(t *testing.T) {
		l := makeLobbyLobby([]domain.PlayerPosition{{Position: 1, Player: Player2}}, 2)
		ch1, _ := l.AddSubscriber(Player1)
		ch2, _ := l.AddSubscriber(Player2)

		l.handleLobbyAction(Player1, json.RawMessage(`{"action":"join","data":{"position":0}}`))

		want := []domain.PlayerPosition{{Position: 0, Player: Player1}, {Position: 1, Player: Player2}}
		assertLobbyBroadcast(t, ch1, 0, want)
		assertLobbyBroadcast(t, ch2, 0, want)
	})

	t.Run("successful leave broadcasts lobby update", func(t *testing.T) {
		l := makeLobbyLobby([]domain.PlayerPosition{{Position: 0, Player: Player1}}, 2)
		ch, _ := l.AddSubscriber(Player1)

		l.handleLobbyAction(Player1, json.RawMessage(`{"action":"leave","data":{"position":0}}`))

		assertLobbyBroadcast(t, ch, 0, nil)
	})

	t.Run("failed action does not broadcast", func(t *testing.T) {
		l := makeLobbyLobby(nil, 2)
		ch, _ := l.AddSubscriber(Player1)

		l.handleLobbyAction(Player1, json.RawMessage(`{"action":"leave","data":{"position":0}}`))

		assertErrorMessage(t, ch, 0, "player is not in position 0")
		select {
		case msg := <-ch:
			t.Errorf("unexpected broadcast after error: %s", msg)
		default:
		}
	})
}

func Test_handleStartAction(t *testing.T) {
	t.Run("calls onStart with current positions and settings", func(t *testing.T) {
		var receivedPositions map[domain.PlayerPositionNumber]domain.PlayerId
		var receivedSettings json.RawMessage
		l := makeLobbyLobby([]domain.PlayerPosition{
			{Position: 0, Player: Player1},
			{Position: 1, Player: Player2},
		}, 2)
		l.hostId = Player1
		l.onStart = func(positions map[domain.PlayerPositionNumber]domain.PlayerId, settings json.RawMessage) (string, error) {
			receivedPositions = positions
			receivedSettings = settings
			return "match-id", nil
		}

		l.handleStartAction(Player1)

		wantPositions := map[domain.PlayerPositionNumber]domain.PlayerId{0: Player1, 1: Player2}
		if diff := cmp.Diff(wantPositions, receivedPositions); diff != "" {
			t.Errorf("positions mismatch (-want +got):\n%s", diff)
		}
		if string(receivedSettings) != `{}` {
			t.Errorf("settings = %s, want {}", receivedSettings)
		}
	})

	t.Run("passes a copy so caller mutations do not affect lobby", func(t *testing.T) {
		var received map[domain.PlayerPositionNumber]domain.PlayerId
		l := makeLobbyLobby([]domain.PlayerPosition{{Position: 0, Player: Player1}}, 2)
		l.hostId = Player1
		l.onStart = func(positions map[domain.PlayerPositionNumber]domain.PlayerId, _ json.RawMessage) (string, error) {
			received = positions
			return "match-id", nil
		}

		l.handleStartAction(Player1)
		received[0] = Player2

		if l.positionToPlayer[0] != Player1 {
			t.Error("mutation of received map affected lobby state")
		}
	})

	t.Run("non-host gets an error and onStart is not called", func(t *testing.T) {
		started := false
		l := makeLobbyLobby(nil, 2)
		l.hostId = Player1
		l.onStart = func(_ map[domain.PlayerPositionNumber]domain.PlayerId, _ json.RawMessage) (string, error) {
			started = true
			return "match-id", nil
		}
		ch, _ := l.AddSubscriber(Player2)

		l.handleStartAction(Player2)

		if started {
			t.Error("onStart should not be called when a non-host sends start")
		}
		select {
		case msg := <-ch:
			var update GameUpdate
			if err := json.Unmarshal(msg, &update); err != nil {
				t.Fatalf("could not unmarshal GameUpdate: %v", err)
			}
			if update.MessageType != domain.ErrorUpdateType {
				t.Errorf("MessageType = %s, want %s", update.MessageType, domain.ErrorUpdateType)
			}
		default:
			t.Error("expected error message on channel for non-host start attempt")
		}
	})
}

func Test_handleSettingsAction(t *testing.T) {
	tests := []struct {
		name        string
		caller      domain.PlayerId
		validateErr error
		wantApplied bool
		wantErrMsg  string
	}{
		{
			name:       "non-host cannot change settings",
			caller:     Player2,
			wantErrMsg: "only the host can change settings",
		},
		{
			name:        "validation failure sends error to user",
			caller:      Player1,
			validateErr: errors.New("bad size"),
			wantErrMsg:  "invalid settings: bad size",
		},
		{
			name:        "success applies and broadcasts settings",
			caller:      Player1,
			wantApplied: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			settings := json.RawMessage(`{"size":19}`)
			applied := false
			l := makeLobbyLobby(nil, 2)
			l.hostId = Player1
			l.game = GameSettingsStub{
				getMaxPlayers:    func() domain.PlayerPositionNumber { return 2 },
				validateSettings: func(_ json.RawMessage) error { return tt.validateErr },
				applySettings:    func(_ json.RawMessage) { applied = true },
				getSettings:      func() json.RawMessage { return settings },
			}
			ch, _ := l.AddSubscriber(Player1)
			ch2, _ := l.AddSubscriber(Player2)

			l.handleLobbyAction(tt.caller, json.RawMessage(`{"action":"settings","data":{"size":19}}`))

			if applied != tt.wantApplied {
				t.Errorf("applied = %v, want %v", applied, tt.wantApplied)
			}
			callerCh := ch
			if tt.caller == Player2 {
				callerCh = ch2
			}
			if tt.wantErrMsg != "" {
				select {
				case msg := <-callerCh:
					var update GameUpdate
					if err := json.Unmarshal(msg, &update); err != nil {
						t.Fatalf("could not unmarshal GameUpdate: %v", err)
					}
					if update.MessageType != domain.ErrorUpdateType {
						t.Errorf("MessageType = %s, want %s", update.MessageType, domain.ErrorUpdateType)
					}
					var payload ErrorPayload
					if err := json.Unmarshal(update.Payload, &payload); err != nil {
						t.Fatalf("could not unmarshal ErrorPayload: %v", err)
					}
					if payload.Message != tt.wantErrMsg {
						t.Errorf("error message = %q, want %q", payload.Message, tt.wantErrMsg)
					}
				default:
					t.Error("expected error message on channel, got none")
				}
			} else {
				select {
				case msg := <-ch:
					var update GameUpdate
					if err := json.Unmarshal(msg, &update); err != nil {
						t.Fatalf("could not unmarshal GameUpdate: %v", err)
					}
					if update.MessageType != domain.LobbyUpdateType {
						t.Errorf("MessageType = %s, want %s", update.MessageType, domain.LobbyUpdateType)
					}
					if update.SequenceNumber != 0 {
						t.Errorf("SequenceNumber = %d, want 0", update.SequenceNumber)
					}
					var payload LobbyUpdatePayload
					if err := json.Unmarshal(update.Payload, &payload); err != nil {
						t.Fatalf("could not unmarshal LobbyUpdatePayload: %v", err)
					}
					if string(payload.Settings) != string(settings) {
						t.Errorf("settings = %s, want %s", payload.Settings, settings)
					}
				default:
					t.Error("expected lobby broadcast on channel, got none")
				}
			}
		})
	}
}

func Test_handleSettingsAction_ejectsPlayersOutOfRange(t *testing.T) {
	maxPlayers := domain.PlayerPositionNumber(4)
	l := makeLobbyLobby(nil, 4)
	l.hostId = Player1
	l.game = GameSettingsStub{
		getMaxPlayers:    func() domain.PlayerPositionNumber { return maxPlayers },
		validateSettings: func(_ json.RawMessage) error { return nil },
		applySettings: func(_ json.RawMessage) {
			maxPlayers = 2
		},
		getSettings: func() json.RawMessage { return json.RawMessage(`{}`) },
	}
	l.positionToPlayer[0] = Player1
	l.positionToPlayer[1] = Player2
	l.positionToPlayer[2] = domain.PlayerId{UserId: "Player3"}
	l.positionToPlayer[3] = domain.PlayerId{UserId: "Player4"}
	ch, _ := l.AddSubscriber(Player1)

	l.handleLobbyAction(Player1, json.RawMessage(`{"action":"settings","data":{}}`))

	if _, ok := l.positionToPlayer[2]; ok {
		t.Error("player in position 2 should have been ejected")
	}
	if _, ok := l.positionToPlayer[3]; ok {
		t.Error("player in position 3 should have been ejected")
	}
	if _, ok := l.positionToPlayer[0]; !ok {
		t.Error("player in position 0 should not have been ejected")
	}
	if _, ok := l.positionToPlayer[1]; !ok {
		t.Error("player in position 1 should not have been ejected")
	}
	select {
	case msg := <-ch:
		var update GameUpdate
		if err := json.Unmarshal(msg, &update); err != nil {
			t.Fatalf("could not unmarshal GameUpdate: %v", err)
		}
		if update.MessageType != domain.LobbyUpdateType {
			t.Errorf("MessageType = %s, want %s", update.MessageType, domain.LobbyUpdateType)
		}
	default:
		t.Error("expected lobby broadcast on channel, got none")
	}
}

func Test_Serve_callsOnStartAndExits(t *testing.T) {
	started := false
	onStart := func(map[domain.PlayerPositionNumber]domain.PlayerId, json.RawMessage) (string, error) {
		started = true
		return "match-id", nil
	}
	game := GameSettingsStub{getMaxPlayers: func() domain.PlayerPositionNumber { return 2 }}
	l := CreateLobby("game1", "tictactoe", Player1, game, onStart)

	done := make(chan struct{})
	go func() {
		l.Serve(context.Background(), func() { close(done) })
	}()

	l.GetInputChannel() <- GameAction{ActionType: StartAction, UserId: Player1}
	<-done

	if !started {
		t.Error("expected onStart to have been called")
	}
}

func TestAddSubscriber_queuesConnectedAction(t *testing.T) {
	l := CreateLobby("game-id", "tictactoe", Player1, GameSettingsStub{getMaxPlayers: func() domain.PlayerPositionNumber { return 2 }}, nil)

	l.AddSubscriber(Player1)

	select {
	case action := <-l.inputChannel:
		if action.ActionType != ConnectedAction {
			t.Errorf("ActionType = %d, want ConnectedAction (%d)", action.ActionType, ConnectedAction)
		}
		if action.UserId != Player1 {
			t.Errorf("UserId = %v, want %v", action.UserId, Player1)
		}
	default:
		t.Error("expected ConnectedAction on input channel after AddSubscriber")
	}
}

func readLobbyPayload(t *testing.T, ch <-chan json.RawMessage) LobbyUpdatePayload {
	t.Helper()
	select {
	case msg := <-ch:
		var update GameUpdate
		if err := json.Unmarshal(msg, &update); err != nil {
			t.Fatalf("unmarshal GameUpdate: %v", err)
		}
		if update.MessageType != domain.LobbyUpdateType {
			t.Fatalf("message type = %q, want %q", update.MessageType, domain.LobbyUpdateType)
		}
		var payload LobbyUpdatePayload
		if err := json.Unmarshal(update.Payload, &payload); err != nil {
			t.Fatalf("unmarshal LobbyUpdatePayload: %v", err)
		}
		return payload
	default:
		t.Fatal("expected lobby broadcast on channel, got none")
		return LobbyUpdatePayload{}
	}
}

func TestHandleConnected(t *testing.T) {
	t.Run("adds to count and broadcasts state to all subscribers", func(t *testing.T) {
		l := makeLobbyLobby(nil, 2)
		ch1, _ := l.AddSubscriber(Player1)
		ch2, _ := l.AddSubscriber(Player2)

		l.handleConnected(Player1)

		if l.connectedPlayers[Player1] != 1 {
			t.Errorf("connectedPlayers[Player1] = %d, want 1", l.connectedPlayers[Player1])
		}
		payload1 := readLobbyPayload(t, ch1)
		payload2 := readLobbyPayload(t, ch2)
		if len(payload1.ConnectedUsers) != 1 || payload1.ConnectedUsers[0] != Player1 {
			t.Errorf("ch1 connected users = %v, want [%v]", payload1.ConnectedUsers, Player1)
		}
		if len(payload2.ConnectedUsers) != 1 || payload2.ConnectedUsers[0] != Player1 {
			t.Errorf("ch2 connected users = %v, want [%v]", payload2.ConnectedUsers, Player1)
		}
	})

	t.Run("increments count for multiple connections from the same player", func(t *testing.T) {
		l := makeLobbyLobby(nil, 2)
		ch, _ := l.AddSubscriber(Player1)

		l.handleConnected(Player1)
		<-ch
		l.handleConnected(Player1)
		<-ch

		if l.connectedPlayers[Player1] != 2 {
			t.Errorf("connectedPlayers[Player1] = %d, want 2", l.connectedPlayers[Player1])
		}
	})
}

func TestHandleDisconnected(t *testing.T) {
	t.Run("removes player when count reaches zero and broadcasts", func(t *testing.T) {
		l := makeLobbyLobby(nil, 2)
		l.connectedPlayers[Player1] = 1
		ch, _ := l.AddSubscriber(Player2)

		l.handleDisconnected(Player1)

		if _, ok := l.connectedPlayers[Player1]; ok {
			t.Error("Player1 still in connectedPlayers after full disconnect")
		}
		payload := readLobbyPayload(t, ch)
		if len(payload.ConnectedUsers) != 0 {
			t.Errorf("connected users = %v, want []", payload.ConnectedUsers)
		}
	})

	t.Run("decrements without removing when player still has connections", func(t *testing.T) {
		l := makeLobbyLobby(nil, 2)
		l.connectedPlayers[Player1] = 2
		ch, _ := l.AddSubscriber(Player1)

		l.handleDisconnected(Player1)
		<-ch

		if l.connectedPlayers[Player1] != 1 {
			t.Errorf("connectedPlayers[Player1] = %d, want 1", l.connectedPlayers[Player1])
		}
	})

	t.Run("auto-removes player from position on full disconnect", func(t *testing.T) {
		l := makeLobbyLobby([]domain.PlayerPosition{
			{Position: 0, Player: Player1},
			{Position: 1, Player: Player2},
		}, 2)
		l.connectedPlayers[Player1] = 1
		ch, _ := l.AddSubscriber(Player2)

		l.handleDisconnected(Player1)
		<-ch

		if _, ok := l.positionToPlayer[0]; ok {
			t.Error("Player1 still holds position 0 after full disconnect")
		}
		if l.positionToPlayer[1] != Player2 {
			t.Error("Player2 was incorrectly removed from position 1")
		}
	})

	t.Run("does not remove position when player still has connections", func(t *testing.T) {
		l := makeLobbyLobby([]domain.PlayerPosition{{Position: 0, Player: Player1}}, 2)
		l.connectedPlayers[Player1] = 2
		ch, _ := l.AddSubscriber(Player1)

		l.handleDisconnected(Player1)
		<-ch

		if l.positionToPlayer[0] != Player1 {
			t.Error("Player1 was removed from position despite still having connections")
		}
	})
}
