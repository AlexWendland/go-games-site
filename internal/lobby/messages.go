package lobby

import (
	"encoding/json"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

const (
	LobbyAction = iota
	StartAction
	ConnectedAction
	DisconnectedAction
)

type GameAction struct {
	ActionType    int
	UserId        domain.PlayerId
	ActionPayload json.RawMessage
}

type ErrorPayload struct {
	Message string `json:"message"`
}

type GameUpdate struct {
	MessageType    string          `json:"type"`
	SequenceNumber int             `json:"sequence_number"`
	Payload        json.RawMessage `json:"payload"`
}

type LobbyActionPayload struct {
	Action string          `json:"action"`
	Data   json.RawMessage `json:"data"`
}

type JoinLeaveData struct {
	Position domain.PlayerPositionNumber `json:"position"`
}

type LobbyUpdatePayload struct {
	HostId         domain.PlayerId         `json:"host_id"`
	Players        []domain.PlayerPosition `json:"players"`
	ConnectedUsers []domain.PlayerId       `json:"connected_users"`
	Settings       json.RawMessage         `json:"settings"`
}

type SettingsUpdatePayload struct {
	Settings json.RawMessage `json:"settings"`
}

type GameStartedPayload struct {
	MatchId string `json:"match_id"`
}
