package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/AlexWendland/go-games-site/internal/config"
	"github.com/AlexWendland/go-games-site/internal/db"
	"github.com/AlexWendland/go-games-site/internal/db/migrations"
	"github.com/AlexWendland/go-games-site/internal/domain"
	"github.com/AlexWendland/go-games-site/internal/gamemanager"
)

func openTestDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(":memory:", migrations.FS)
	if err != nil {
		t.Fatalf("open test DB: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

type testWsMessage struct {
	Type           string          `json:"type"`
	SequenceNumber int             `json:"sequence_number"`
	Payload        json.RawMessage `json:"payload"`
}

func dialWS(t *testing.T, server *httptest.Server, path, userId string) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + path
	headers := http.Header{"Cookie": {domain.UserIDCookieName + "=" + userId}}
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, headers)
	if err != nil {
		t.Fatalf("dial %s as %q: %v", path, userId, err)
	}
	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatalf("set read deadline: %v", err)
	}
	return conn
}

func readWsMessage(t *testing.T, conn *websocket.Conn) testWsMessage {
	t.Helper()
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read message: %v", err)
	}
	var msg testWsMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		t.Fatalf("unmarshal message: %v", err)
	}
	return msg
}

func assertWsMessageType(t *testing.T, conn *websocket.Conn, wantType string) testWsMessage {
	t.Helper()
	msg := readWsMessage(t, conn)
	if msg.Type != wantType {
		t.Errorf("message type = %q, want %q (payload: %s)", msg.Type, wantType, msg.Payload)
	}
	return msg
}

// TestIntegration_lobbyToMatch exercises the full game lifecycle over WebSocket:
// two players join a lobby, start a match, then a move is played.
func TestIntegration_lobbyToMatch(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	manager := gamemanager.NewManager(ctx, gamemanager.NoOpGameStart())
	server := httptest.NewServer(ApiHandler(&config.Config{}, makeTestAuth(), UserServiceStub{}, manager, nil))
	defer server.Close()

	// Create the lobby.
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/lobby", strings.NewReader(`{"game_type":"tictactoe"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: domain.UserIDCookieName, Value: "player1"})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /lobby: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /lobby status = %d, want 201", resp.StatusCode)
	}
	var createResp CreateLobbyResponse
	if err := json.NewDecoder(resp.Body).Decode(&createResp); err != nil {
		t.Fatalf("decode create lobby response: %v", err)
	}
	lobbyPath := "/lobby/" + createResp.GameId + "/ws"

	// Player1 connects; the lobby immediately broadcasts the connected-player list.
	conn1 := dialWS(t, server, lobbyPath, "player1")
	defer func() { _ = conn1.Close() }()
	assertWsMessageType(t, conn1, domain.LobbyUpdateType) // connected broadcast

	// Player1 takes position 0.
	if err := conn1.WriteMessage(websocket.TextMessage, []byte(`{"action":"join","data":{"position":0}}`)); err != nil {
		t.Fatalf("write join: %v", err)
	}
	assertWsMessageType(t, conn1, domain.LobbyUpdateType) // join broadcast

	// Player2 connects; both players receive the connected broadcast.
	conn2 := dialWS(t, server, lobbyPath, "player2")
	defer func() { _ = conn2.Close() }()
	assertWsMessageType(t, conn1, domain.LobbyUpdateType) // connected broadcast (both)
	assertWsMessageType(t, conn2, domain.LobbyUpdateType) // connected broadcast (both)

	// Player2 takes position 1; both receive the join broadcast.
	if err := conn2.WriteMessage(websocket.TextMessage, []byte(`{"action":"join","data":{"position":1}}`)); err != nil {
		t.Fatalf("write join: %v", err)
	}
	assertWsMessageType(t, conn1, domain.LobbyUpdateType)
	assertWsMessageType(t, conn2, domain.LobbyUpdateType)

	// Player1 starts the game.
	if err := conn1.WriteMessage(websocket.TextMessage, []byte(`{"action":"start"}`)); err != nil {
		t.Fatalf("write start: %v", err)
	}

	startMsg1 := assertWsMessageType(t, conn1, domain.GameStartedUpdateType)
	startMsg2 := assertWsMessageType(t, conn2, domain.GameStartedUpdateType)

	var payload1 struct {
		MatchId string `json:"match_id"`
	}
	var payload2 struct {
		MatchId string `json:"match_id"`
	}
	if err := json.Unmarshal(startMsg1.Payload, &payload1); err != nil {
		t.Fatalf("unmarshal game_started payload: %v", err)
	}
	if err := json.Unmarshal(startMsg2.Payload, &payload2); err != nil {
		t.Fatalf("unmarshal game_started payload: %v", err)
	}

	if payload1.MatchId == "" {
		t.Fatal("game_started payload has empty match_id")
	}
	if payload1.MatchId != payload2.MatchId {
		t.Errorf("match IDs differ: player1=%q player2=%q", payload1.MatchId, payload2.MatchId)
	}

	// Connect to the match and play a move as player1 (X plays position 4).
	matchPath := "/match/" + payload1.MatchId + "/ws"
	matchConn := dialWS(t, server, matchPath, "player1")
	defer func() { _ = matchConn.Close() }()
	if err := matchConn.WriteMessage(websocket.TextMessage, []byte(`{"position":4}`)); err != nil {
		t.Fatalf("write move: %v", err)
	}
	assertWsMessageType(t, matchConn, domain.StateUpdateType)
}

// TestIntegration_lobbyToMatch_persists repeats the lobby→match→move flow
// against a real in-memory SQLite database to verify game events are saved.
func TestIntegration_lobbyToMatch_persists(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	database := openTestDB(t)
	for _, userID := range []string{"player1", "player2"} {
		if _, err := database.CreateUser(ctx, db.CreateUserParams{
			UserID:      userID,
			DisplayName: userID,
			CreatedAt:   time.Now(),
			IsActive:    true,
		}); err != nil {
			t.Fatalf("create user %q: %v", userID, err)
		}
	}

	manager := gamemanager.NewManager(ctx, gamemanager.NewSQLCGameStart(database))
	server := httptest.NewServer(ApiHandler(&config.Config{}, makeTestAuth(), UserServiceStub{}, manager, database))
	defer server.Close()

	// Create lobby, both players join, start game — same flow as the other test.
	req, _ := http.NewRequest(http.MethodPost, server.URL+"/lobby", strings.NewReader(`{"game_type":"tictactoe"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: domain.UserIDCookieName, Value: "player1"})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST /lobby: %v", err)
	}
	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("POST /lobby status = %d, want 201, body: %s", resp.StatusCode, body)
	}
	var createResp CreateLobbyResponse
	if err := json.NewDecoder(resp.Body).Decode(&createResp); err != nil {
		t.Fatalf("decode create lobby response: %v", err)
	}
	lobbyPath := "/lobby/" + createResp.GameId + "/ws"

	conn1 := dialWS(t, server, lobbyPath, "player1")
	defer func() { _ = conn1.Close() }()
	assertWsMessageType(t, conn1, domain.LobbyUpdateType)
	if err := conn1.WriteMessage(websocket.TextMessage, []byte(`{"action":"join","data":{"position":0}}`)); err != nil {
		t.Fatalf("write join: %v", err)
	}
	assertWsMessageType(t, conn1, domain.LobbyUpdateType)

	conn2 := dialWS(t, server, lobbyPath, "player2")
	defer func() { _ = conn2.Close() }()
	assertWsMessageType(t, conn1, domain.LobbyUpdateType)
	assertWsMessageType(t, conn2, domain.LobbyUpdateType)
	if err := conn2.WriteMessage(websocket.TextMessage, []byte(`{"action":"join","data":{"position":1}}`)); err != nil {
		t.Fatalf("write join: %v", err)
	}
	assertWsMessageType(t, conn1, domain.LobbyUpdateType)
	assertWsMessageType(t, conn2, domain.LobbyUpdateType)

	if err := conn1.WriteMessage(websocket.TextMessage, []byte(`{"action":"start"}`)); err != nil {
		t.Fatalf("write start: %v", err)
	}
	startMsg := assertWsMessageType(t, conn1, domain.GameStartedUpdateType)
	assertWsMessageType(t, conn2, domain.GameStartedUpdateType)

	var startPayload struct {
		MatchId string `json:"match_id"`
	}
	if err := json.Unmarshal(startMsg.Payload, &startPayload); err != nil {
		t.Fatalf("unmarshal game_started payload: %v", err)
	}

	matchConn := dialWS(t, server, "/match/"+startPayload.MatchId+"/ws", "player1")
	defer func() { _ = matchConn.Close() }()
	if err := matchConn.WriteMessage(websocket.TextMessage, []byte(`{"position":4}`)); err != nil {
		t.Fatalf("write move: %v", err)
	}
	// A new connection is also greeted with the current state and a connection update, in either
	// order, so read until the state that includes the move. The match only sends that state after
	// SaveGameAction returns, so the DB write is complete before we query.
	_ = matchConn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for {
		msg := readWsMessage(t, matchConn)
		var state struct {
			Board [9]string `json:"board"`
		}
		_ = json.Unmarshal(msg.Payload, &state)
		if msg.Type == domain.StateUpdateType && state.Board[4] == "x" {
			break
		}
	}

	game, err := database.GetGameByGameID(ctx, startPayload.MatchId)
	if err != nil {
		t.Fatalf("GetGameByGameID: %v", err)
	}
	events, err := database.GetGameEventsByGameRowID(ctx, game.ID)
	if err != nil {
		t.Fatalf("GetGameEventsByGameRowID: %v", err)
	}
	if len(events) == 0 {
		t.Error("expected at least one game event to be persisted after a move")
	}
}
