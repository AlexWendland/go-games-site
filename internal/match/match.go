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
	MakeMove(playerPosition domain.PlayerPositionNumber, moveData json.RawMessage) error
	GetPublicState() json.RawMessage
	GetPlayerState(playerPosition domain.PlayerPositionNumber) json.RawMessage
	GetSaveState() json.RawMessage
	GetGameStatus() string
	SetGameState(gameState json.RawMessage)
}

type MatchDbService interface {
	SaveGameEvent(ctx context.Context, gameId string, position domain.PlayerPositionNumber, sequenceNumber int, payload json.RawMessage, createdAt time.Time) error
	SaveGameState(ctx context.Context, gameId string, updateTime time.Time, newState json.RawMessage, gameStatus string) error
	GetCurrentEventCount(ctx context.Context, gameId string) (int, error)
	WithTx(ctx context.Context, fn func(MatchDbService) error) error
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
	for {
		select {
		case <-matchCtx.Done():
			return
		case message := <-m.inputChannel:
			switch message.ActionType {
			case MoveAction:
				m.handleMoveAction(matchCtx, message.UserId, message.ActionPayload)
			default:
				slog.Error("Invalid action", "gameId", m.gameId, "action", message)
			}
		}
	}
}

func (m *Match) AddSubscriber(playerId domain.PlayerId) (<-chan json.RawMessage, int) {
	m.subMutex.Lock()
	defer m.subMutex.Unlock()

	id := m.subCount
	subscriberChannel := make(chan json.RawMessage, ChannelSize)
	m.subscribers[id] = Subscriber{
		player:  playerId,
		channel: subscriberChannel,
	}
	m.subCount++
	return subscriberChannel, id
}

func (m *Match) RemoveSubscriber(subId int) {
	m.subMutex.Lock()
	defer m.subMutex.Unlock()

	subscriber, ok := m.subscribers[subId]
	if !ok {
		return
	}
	close(subscriber.channel)
	delete(m.subscribers, subId)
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

	err = m.dbService.WithTx(ctx, func(db MatchDbService) error {
		err := db.SaveGameState(ctx, m.gameId, timeOfChange, newState, gameStatus)
		if err != nil {
			return err
		}
		return db.SaveGameEvent(ctx, m.gameId, playerPosition, m.eventCount, payload, timeOfChange)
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
