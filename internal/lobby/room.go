package lobby

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

const (
	ChannelSize = 20
)

type GameSettings interface {
	GetMaxPlayers() domain.PlayerPositionNumber
	// ValidateSettings checks proposed settings without mutating state.
	ValidateSettings(proposed json.RawMessage) error
	ApplySettings(proposed json.RawMessage)
	GetSettings() json.RawMessage
}

// OnStartFunc is called when the host starts the game. The lobby passes its
// frozen position map and current settings so the caller can create a Match.
// Returns the match ID on success; on error the game does not start.
type OnStartFunc func(positions map[domain.PlayerPositionNumber]domain.PlayerId, settings json.RawMessage) (string, error)

type Subscriber struct {
	player  domain.PlayerId
	channel chan<- json.RawMessage
}

type Lobby struct {
	game             GameSettings
	gameId           string
	gameType         string
	hostId           domain.PlayerId
	inputChannel     chan GameAction
	onStart          OnStartFunc
	subscribers      map[int]Subscriber
	positionToPlayer map[domain.PlayerPositionNumber]domain.PlayerId
	connectedPlayers map[domain.PlayerId]int
	messageCount     int
	subCount         int
	cancel           func()
	subMutex         sync.Mutex
}

func CreateLobby(gameId string, gameType string, hostId domain.PlayerId, game GameSettings, onStart OnStartFunc) *Lobby {
	return &Lobby{
		game:             game,
		gameId:           gameId,
		gameType:         gameType,
		hostId:           hostId,
		inputChannel:     make(chan GameAction, ChannelSize),
		onStart:          onStart,
		subscribers:      make(map[int]Subscriber),
		positionToPlayer: make(map[domain.PlayerPositionNumber]domain.PlayerId),
		connectedPlayers: make(map[domain.PlayerId]int),
	}
}

func (l *Lobby) GetInputChannel() chan<- GameAction {
	return l.inputChannel
}

func (l *Lobby) GameType() string {
	return l.gameType
}

func (l *Lobby) Serve(ctx context.Context, onShutdown func()) {
	gameCtx, cancel := context.WithCancel(ctx)
	l.cancel = cancel
	defer onShutdown()
	defer l.closeAllSubscribers()
	for {
		select {
		case <-gameCtx.Done():
			return
		case message := <-l.inputChannel:
			switch message.ActionType {
			case LobbyAction:
				l.handleLobbyAction(message.UserId, message.ActionPayload)
			case StartAction:
				l.handleStartAction(message.UserId)
				return
			case ConnectedAction:
				l.handleConnected(message.UserId)
			case DisconnectedAction:
				l.handleDisconnected(message.UserId)
			default:
				slog.Error("Invalid action", "gameId", l.gameId, "action", message)
			}
		}
	}
}

func (l *Lobby) AddSubscriber(playerId domain.PlayerId) (<-chan json.RawMessage, int) {
	l.subMutex.Lock()
	id := l.subCount
	subscriberChannel := make(chan json.RawMessage, ChannelSize)
	l.subscribers[id] = Subscriber{
		player:  playerId,
		channel: subscriberChannel,
	}
	l.subCount++
	l.subMutex.Unlock()

	select {
	case l.inputChannel <- GameAction{ActionType: ConnectedAction, UserId: playerId}:
	default:
	}
	return subscriberChannel, id
}

func (l *Lobby) RemoveSubscriber(subId int) {
	l.subMutex.Lock()
	subscriber, ok := l.subscribers[subId]
	if !ok {
		l.subMutex.Unlock()
		return
	}
	close(subscriber.channel)
	delete(l.subscribers, subId)
	noMoreSubscribers := len(l.subscribers) == 0
	userId := subscriber.player
	l.subMutex.Unlock()

	if l.cancel != nil && noMoreSubscribers {
		l.cancel()
	}

	select {
	case l.inputChannel <- GameAction{ActionType: DisconnectedAction, UserId: userId}:
	default:
	}
}

func (l *Lobby) getPlayerPosition(targetPlayer domain.PlayerId) (domain.PlayerPositionNumber, bool) {
	for position, playerId := range l.positionToPlayer {
		if targetPlayer == playerId {
			return position, true
		}
	}
	var zero domain.PlayerPositionNumber
	return zero, false
}

func (l *Lobby) handleJoinLobbyAction(userId domain.PlayerId, position domain.PlayerPositionNumber) error {
	if _, ok := l.positionToPlayer[position]; ok {
		l.sendErrorToUser(userId, l.messageCount, fmt.Sprintf("position %d already taken", position))
		return domain.ErrUserError
	}
	if position >= l.game.GetMaxPlayers() {
		l.sendErrorToUser(userId, l.messageCount, fmt.Sprintf("position %d exceeds max players %d", position, l.game.GetMaxPlayers()))
		return domain.ErrUserError
	}
	oldPosition, wasInGame := l.getPlayerPosition(userId)
	if wasInGame {
		delete(l.positionToPlayer, oldPosition)
		slog.Debug("player left position", "gameId", l.gameId, "position", oldPosition, "player", userId)
	}
	l.positionToPlayer[position] = userId
	slog.Debug("player joined position", "gameId", l.gameId, "position", position, "player", userId)
	return nil
}

func (l *Lobby) handleLeaveLobbyAction(userId domain.PlayerId, position domain.PlayerPositionNumber) error {
	playerCurrentPosition, isInGame := l.getPlayerPosition(userId)
	if !isInGame || playerCurrentPosition != position {
		l.sendErrorToUser(userId, l.messageCount, fmt.Sprintf("player is not in position %d", position))
		return domain.ErrUserError
	}
	delete(l.positionToPlayer, position)
	slog.Debug("player left position", "gameId", l.gameId, "position", position, "player", userId)
	return nil
}

func (l *Lobby) buildLobbyPayload() (json.RawMessage, error) {
	var lobbyPlayers []domain.PlayerPosition
	for position, player := range l.positionToPlayer {
		lobbyPlayers = append(lobbyPlayers, domain.PlayerPosition{Position: position, Player: player})
	}
	connectedUsers := make([]domain.PlayerId, 0, len(l.connectedPlayers))
	for userId := range l.connectedPlayers {
		connectedUsers = append(connectedUsers, userId)
	}
	return json.Marshal(LobbyUpdatePayload{
		HostId:         l.hostId,
		Players:        lobbyPlayers,
		ConnectedUsers: connectedUsers,
		Settings:       l.game.GetSettings(),
	})
}

func (l *Lobby) broadcastLobbyState() {
	payload, err := l.buildLobbyPayload()
	if err != nil {
		slog.Error("failed to marshal lobby state", "gameId", l.gameId)
		return
	}
	l.broadcast(l.messageCount, domain.LobbyUpdateType, func(domain.PlayerId) json.RawMessage {
		return payload
	})
}

func (l *Lobby) handleConnected(userId domain.PlayerId) {
	l.connectedPlayers[userId]++
	l.broadcastLobbyState()
	l.messageCount++
}

func (l *Lobby) handleDisconnected(userId domain.PlayerId) {
	if _, tracked := l.connectedPlayers[userId]; !tracked {
		return
	}
	l.connectedPlayers[userId]--
	if l.connectedPlayers[userId] <= 0 {
		delete(l.connectedPlayers, userId)
		if position, inGame := l.getPlayerPosition(userId); inGame {
			delete(l.positionToPlayer, position)
		}
	}
	l.broadcastLobbyState()
	l.messageCount++
}

// handleLobbyAction expects payload:
//
//	{"action": "join"/"leave"/"settings"/..., "data": {...}}
func (l *Lobby) handleLobbyAction(userId domain.PlayerId, payload json.RawMessage) {
	var action LobbyActionPayload
	if err := json.Unmarshal(payload, &action); err != nil {
		l.sendErrorToUser(userId, l.messageCount, "invalid lobby action payload")
		return
	}
	switch action.Action {
	case "join":
		var data JoinLeaveData
		if err := json.Unmarshal(action.Data, &data); err != nil {
			l.sendErrorToUser(userId, l.messageCount, "invalid join data")
			return
		}
		if err := l.handleJoinLobbyAction(userId, data.Position); err != nil {
			return
		}
		l.broadcastLobbyState()
		l.messageCount++
	case "leave":
		var data JoinLeaveData
		if err := json.Unmarshal(action.Data, &data); err != nil {
			l.sendErrorToUser(userId, l.messageCount, "invalid leave data")
			return
		}
		if err := l.handleLeaveLobbyAction(userId, data.Position); err != nil {
			return
		}
		l.broadcastLobbyState()
		l.messageCount++
	case "settings":
		l.handleSettingsAction(userId, action.Data)
	default:
		l.sendErrorToUser(userId, l.messageCount, "invalid lobby action")
	}
}

func (l *Lobby) handleSettingsAction(userId domain.PlayerId, data json.RawMessage) {
	if err := l.game.ValidateSettings(data); err != nil {
		l.sendErrorToUser(userId, l.messageCount, fmt.Sprintf("invalid settings: %s", err.Error()))
		return
	}
	l.game.ApplySettings(data)
	settingsPayload, err := json.Marshal(SettingsUpdatePayload{Settings: l.game.GetSettings()})
	if err != nil {
		slog.Error("failed to marshal settings update", "gameId", l.gameId)
		return
	}
	l.broadcast(l.messageCount, domain.SettingsUpdateType, func(domain.PlayerId) json.RawMessage {
		return settingsPayload
	})
	l.messageCount++
}

func (l *Lobby) handleStartAction(userId domain.PlayerId) {
	if userId != l.hostId {
		l.sendErrorToUser(userId, l.messageCount, "only the host can start the game")
		return
	}
	slog.Info("game starting", "gameId", l.gameId, "startedBy", userId)
	positions := make(map[domain.PlayerPositionNumber]domain.PlayerId, len(l.positionToPlayer))
	for pos, player := range l.positionToPlayer {
		positions[pos] = player
	}
	matchId, err := l.onStart(positions, l.game.GetSettings())
	if err != nil {
		slog.Error("failed to start game", "gameId", l.gameId, "err", err)
		l.sendErrorToUser(userId, l.messageCount, "failed to start game")
		return
	}
	payload, _ := json.Marshal(GameStartedPayload{MatchId: matchId})
	l.broadcast(l.messageCount, domain.GameStartedUpdateType, func(domain.PlayerId) json.RawMessage {
		return payload
	})
	l.messageCount++
}

func (l *Lobby) closeAllSubscribers() {
	l.subMutex.Lock()
	defer l.subMutex.Unlock()
	for _, sub := range l.subscribers {
		close(sub.channel)
	}
	l.subscribers = make(map[int]Subscriber)
}

func (l *Lobby) broadcast(sequenceNumber int, messageType string, payloadFor func(domain.PlayerId) json.RawMessage) {
	deadIds := make([]int, 0)

	l.subMutex.Lock()
	for id, subscriber := range l.subscribers {
		message := GameUpdate{
			MessageType:    messageType,
			SequenceNumber: sequenceNumber,
			Payload:        payloadFor(subscriber.player),
		}
		encodedMessage, err := json.Marshal(message)
		if err != nil {
			slog.Warn("failed to marshal message to send to user", "gameId", l.gameId, "userId", subscriber.player)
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
	l.subMutex.Unlock()

	for _, id := range deadIds {
		l.RemoveSubscriber(id)
	}
}

func (l *Lobby) sendErrorToUser(userId domain.PlayerId, sequenceNumber int, errorMessage string) {
	deadIds := make([]int, 0)

	l.subMutex.Lock()
	for id, subscriber := range l.subscribers {
		if userId != subscriber.player {
			continue
		}
		encodedPayload, err := json.Marshal(ErrorPayload{Message: errorMessage})
		if err != nil {
			slog.Warn("failed to marshal error payload", "gameId", l.gameId, "userId", subscriber.player)
			continue
		}
		message := GameUpdate{
			MessageType:    domain.ErrorUpdateType,
			SequenceNumber: sequenceNumber,
			Payload:        encodedPayload,
		}
		encodedMessage, err := json.Marshal(message)
		if err != nil {
			slog.Warn("failed to marshal message to send to user", "gameId", l.gameId, "userId", subscriber.player)
			continue
		}
		select {
		case subscriber.channel <- encodedMessage:
		default:
			deadIds = append(deadIds, id)
		}
	}
	l.subMutex.Unlock()

	for _, id := range deadIds {
		l.RemoveSubscriber(id)
	}
}
