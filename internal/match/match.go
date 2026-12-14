package match

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

const (
	ChannelSize = 20
)

type Game interface {
	// Initialize is called once by the match before the event loop starts.
	// The game stores the scheduler and uses it to manage its own timed events.
	Initialize(scheduler domain.EventScheduler)
	MakeMove(playerPosition domain.PlayerPositionNumber, moveData json.RawMessage) error
	// HandleTimedEvent is called when a timer the game scheduled fires.
	// Returns an error if the event is a no-op (e.g. a stale timer).
	HandleTimedEvent(eventID string) error
	GetPublicState() json.RawMessage
	GetPlayerState(playerPosition domain.PlayerPositionNumber) json.RawMessage
	GetSaveState() json.RawMessage
	GetGameStatus() string
	SetGameState(gameState json.RawMessage)
}

// GameActionRecord captures everything about a single game action for persistence.
// Position is nil for system-triggered actions such as timeout moves.
type GameActionRecord struct {
	Position       *domain.PlayerPositionNumber
	SequenceNumber int
	Payload        json.RawMessage
	NewState       json.RawMessage
	GameStatus     string
	CreatedAt      time.Time
}

type MatchDbService interface {
	SaveGameAction(ctx context.Context, gameId string, record GameActionRecord) error
	GetCurrentEventCount(ctx context.Context, gameId string) (int, error)
}

type Subscriber struct {
	player  domain.PlayerId
	channel chan<- json.RawMessage
}

type Match struct {
	game             Game
	gameId           string
	inputChannel     chan MatchAction
	dbService        MatchDbService
	subscribers      map[int]Subscriber
	positionToPlayer map[domain.PlayerPositionNumber]domain.PlayerId
	connectedPlayers map[domain.PlayerId]int
	eventCount       int
	subCount         int
	cancel           func()
	subMutex         sync.Mutex
}

func CreateMatch(ctx context.Context, game Game, gameId string, positions map[domain.PlayerPositionNumber]domain.PlayerId, db MatchDbService) (*Match, error) {
	eventCount, err := db.GetCurrentEventCount(ctx, gameId)
	if err != nil {
		return nil, domain.ErrDatabase
	}
	return &Match{
		game:             game,
		gameId:           gameId,
		inputChannel:     make(chan MatchAction, ChannelSize),
		dbService:        db,
		subscribers:      make(map[int]Subscriber),
		positionToPlayer: positions,
		connectedPlayers: make(map[domain.PlayerId]int),
		eventCount:       eventCount,
	}, nil
}

func (m *Match) GetInputChannel() chan<- MatchAction {
	return m.inputChannel
}

func (m *Match) Serve(ctx context.Context, onShutdown func()) {
	matchCtx, cancel := context.WithCancel(ctx)
	m.cancel = cancel
	defer onShutdown()
	scheduler := newMatchScheduler(m.inputChannel, matchCtx.Done())
	m.game.Initialize(scheduler)
	for {
		select {
		case <-matchCtx.Done():
			return
		case message := <-m.inputChannel:
			switch message.ActionType {
			case MoveAction:
				m.handleMoveAction(matchCtx, message.UserId, message.ActionPayload)
			case TimedEventAction:
				var eventID string
				if err := json.Unmarshal(message.ActionPayload, &eventID); err != nil {
					slog.Error("invalid timed event payload", "gameId", m.gameId, "payload", message.ActionPayload)
					continue
				}
				m.handleTimedEvent(matchCtx, eventID)
			case InitAction:
				m.handleInit(message.UserId)
			case ConnectedAction:
				m.handleConnected(message.UserId)
			case DisconnectedAction:
				m.handleDisconnected(message.UserId)
			default:
				slog.Error("Invalid action", "gameId", m.gameId, "action", message)
			}
		}
	}
}

func (m *Match) AddSubscriber(playerId domain.PlayerId) (<-chan json.RawMessage, int) {
	m.subMutex.Lock()
	id := m.subCount
	subscriberChannel := make(chan json.RawMessage, ChannelSize)
	m.subscribers[id] = Subscriber{
		player:  playerId,
		channel: subscriberChannel,
	}
	m.subCount++
	m.subMutex.Unlock()

	select {
	case m.inputChannel <- MatchAction{ActionType: InitAction, UserId: playerId}:
	default:
	}
	// Goroutine guarantees delivery without blocking if the channel is momentarily full.
	go func() { m.inputChannel <- MatchAction{ActionType: ConnectedAction, UserId: playerId} }()
	return subscriberChannel, id
}

func (m *Match) RemoveSubscriber(subId int) {
	m.subMutex.Lock()
	subscriber, ok := m.subscribers[subId]
	if !ok {
		m.subMutex.Unlock()
		return
	}
	close(subscriber.channel)
	delete(m.subscribers, subId)
	userId := subscriber.player
	m.subMutex.Unlock()

	go func() { m.inputChannel <- MatchAction{ActionType: DisconnectedAction, UserId: userId} }()
}

func (m *Match) getPlayerPosition(targetPlayer domain.PlayerId) (domain.PlayerPositionNumber, bool) {
	for position, playerId := range m.positionToPlayer {
		if targetPlayer == playerId {
			return position, true
		}
	}
	var zero domain.PlayerPositionNumber
	return zero, false
}

func (m *Match) connectedPositionsList() []int {
	positions := make([]int, 0, len(m.positionToPlayer))
	for position, player := range m.positionToPlayer {
		if _, connected := m.connectedPlayers[player]; connected {
			positions = append(positions, int(position))
		}
	}
	return positions
}

func (m *Match) handleConnected(userId domain.PlayerId) {
	m.connectedPlayers[userId]++
	m.broadcastConnectionUpdate()
}

func (m *Match) handleDisconnected(userId domain.PlayerId) {
	m.connectedPlayers[userId]--
	if m.connectedPlayers[userId] <= 0 {
		delete(m.connectedPlayers, userId)
	}
	m.broadcastConnectionUpdate()
}

func (m *Match) broadcastConnectionUpdate() {
	positions := m.connectedPositionsList()
	deadIds := make([]int, 0)

	m.subMutex.Lock()
	for id, subscriber := range m.subscribers {
		message := GameUpdate{
			MessageType:        domain.ConnectionUpdateType,
			SequenceNumber:     m.eventCount,
			Payload:            json.RawMessage(`{}`),
			ConnectedPositions: positions,
		}
		encodedMessage, err := json.Marshal(message)
		if err != nil {
			continue
		}
		select {
		case subscriber.channel <- encodedMessage:
		default:
			deadIds = append(deadIds, id)
		}
	}
	m.subMutex.Unlock()

	for _, id := range deadIds {
		m.RemoveSubscriber(id)
	}
}

func (m *Match) handleMoveAction(ctx context.Context, userId domain.PlayerId, payload json.RawMessage) {
	playerPosition, ok := m.getPlayerPosition(userId)
	if !ok {
		slog.Info("user made move without being in game", "gameId", m.gameId, "userId", userId)
		m.sendErrorToUser(userId, m.eventCount, "can not make move without being in the game")
		return
	}

	checkpoint := m.game.GetSaveState()

	err := m.game.MakeMove(playerPosition, payload)
	if err != nil {
		slog.Info("user made invalid move", "gameId", m.gameId, "userId", userId, "payload", payload)
		m.sendErrorToUser(userId, m.eventCount, "tried to make invalid move")
		return
	}

	newState := m.game.GetSaveState()
	gameStatus := m.game.GetGameStatus()
	timeOfChange := time.Now()
	sequenceNumber := m.eventCount

	err = m.dbService.SaveGameAction(ctx, m.gameId, GameActionRecord{
		Position:       &playerPosition,
		SequenceNumber: sequenceNumber,
		Payload:        payload,
		NewState:       newState,
		GameStatus:     gameStatus,
		CreatedAt:      timeOfChange,
	})
	if err != nil {
		m.game.SetGameState(checkpoint)
		m.sendErrorToUser(userId, m.eventCount, "internal server error")
		return
	}
	m.eventCount++

	m.broadcast(sequenceNumber, domain.StateUpdateType, func(player domain.PlayerId) json.RawMessage {
		position, ok := m.getPlayerPosition(player)
		if !ok {
			return m.game.GetPublicState()
		}
		return m.game.GetPlayerState(position)
	})

	if gameStatus == domain.FinishedGameStatus && m.cancel != nil {
		m.cancel()
	}
}

func (m *Match) handleTimedEvent(ctx context.Context, eventID string) {
	checkpoint := m.game.GetSaveState()

	if err := m.game.HandleTimedEvent(eventID); err != nil {
		slog.Debug("timed event no-op", "gameId", m.gameId, "eventID", eventID, "err", err)
		return
	}

	newState := m.game.GetSaveState()
	gameStatus := m.game.GetGameStatus()
	timeOfChange := time.Now()
	sequenceNumber := m.eventCount
	eventPayload, _ := json.Marshal(eventID)

	if err := m.dbService.SaveGameAction(ctx, m.gameId, GameActionRecord{
		Position:       nil,
		SequenceNumber: sequenceNumber,
		Payload:        eventPayload,
		NewState:       newState,
		GameStatus:     gameStatus,
		CreatedAt:      timeOfChange,
	}); err != nil {
		m.game.SetGameState(checkpoint)
		slog.Error("failed to save state after timed event", "gameId", m.gameId, "eventID", eventID)
		return
	}
	m.eventCount++

	m.broadcast(sequenceNumber, domain.StateUpdateType, func(player domain.PlayerId) json.RawMessage {
		position, ok := m.getPlayerPosition(player)
		if !ok {
			return m.game.GetPublicState()
		}
		return m.game.GetPlayerState(position)
	})

	if gameStatus == domain.FinishedGameStatus && m.cancel != nil {
		m.cancel()
	}
}

func (m *Match) broadcast(sequenceNumber int, messageType string, payloadFor func(domain.PlayerId) json.RawMessage) {
	deadIds := make([]int, 0)

	m.subMutex.Lock()
	for id, subscriber := range m.subscribers {
		message := GameUpdate{
			MessageType:    messageType,
			SequenceNumber: sequenceNumber,
			Payload:        payloadFor(subscriber.player),
		}
		encodedMessage, err := json.Marshal(message)
		if err != nil {
			slog.Warn("failed to marshal message to send to user", "gameId", m.gameId, "userId", subscriber.player)
			errPayload, err := json.Marshal(ErrorPayload{Message: "missing update"})
			if err != nil {
				continue
			}
			errMessage := GameUpdate{
				MessageType:    domain.ErrorUpdateType,
				SequenceNumber: sequenceNumber,
				Payload:        errPayload,
			}
			encodedMessage, err = json.Marshal(errMessage)
			if err != nil {
				continue
			}
		}
		select {
		case subscriber.channel <- encodedMessage:
		default:
			deadIds = append(deadIds, id)
		}
	}
	m.subMutex.Unlock()

	for _, id := range deadIds {
		m.RemoveSubscriber(id)
	}
}

func (m *Match) handleInit(userId domain.PlayerId) {
	position, inGame := m.getPlayerPosition(userId)
	var playerPosition *int
	if inGame {
		p := int(position)
		playerPosition = &p
	}
	payload := m.game.GetPublicState()
	if inGame {
		payload = m.game.GetPlayerState(position)
	}

	deadIds := make([]int, 0)
	m.subMutex.Lock()
	for id, subscriber := range m.subscribers {
		if subscriber.player != userId {
			continue
		}
		message := GameUpdate{
			MessageType:        domain.StateUpdateType,
			SequenceNumber:     m.eventCount,
			Payload:            payload,
			ConnectedPositions: m.connectedPositionsList(),
			PlayerPosition:     playerPosition,
		}
		encodedMessage, err := json.Marshal(message)
		if err != nil {
			slog.Warn("failed to marshal init state", "gameId", m.gameId, "userId", userId)
			continue
		}
		select {
		case subscriber.channel <- encodedMessage:
		default:
			deadIds = append(deadIds, id)
		}
	}
	m.subMutex.Unlock()

	for _, id := range deadIds {
		m.RemoveSubscriber(id)
	}
}

func (m *Match) sendErrorToUser(userId domain.PlayerId, sequenceNumber int, errorMessage string) {
	deadIds := make([]int, 0)

	m.subMutex.Lock()
	for id, subscriber := range m.subscribers {
		if userId != subscriber.player {
			continue
		}
		encodedPayload, err := json.Marshal(ErrorPayload{Message: errorMessage})
		if err != nil {
			slog.Warn("failed to marshal error payload", "gameId", m.gameId, "userId", subscriber.player)
			continue
		}
		message := GameUpdate{
			MessageType:    domain.ErrorUpdateType,
			SequenceNumber: sequenceNumber,
			Payload:        encodedPayload,
		}
		encodedMessage, err := json.Marshal(message)
		if err != nil {
			slog.Warn("failed to marshal message to send to user", "gameId", m.gameId, "userId", subscriber.player)
			continue
		}
		select {
		case subscriber.channel <- encodedMessage:
		default:
			deadIds = append(deadIds, id)
		}
	}
	m.subMutex.Unlock()

	for _, id := range deadIds {
		m.RemoveSubscriber(id)
	}
}
