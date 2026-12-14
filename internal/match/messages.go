package match

import (
	"encoding/json"

	"github.com/AlexWendland/go-games-site/internal/domain"
)

const (
	MoveAction = iota
	TimedEventAction
	InitAction
	ConnectedAction
	DisconnectedAction
)

type MatchAction struct {
	ActionType    int
	UserId        domain.PlayerId
	ActionPayload json.RawMessage
}

type ErrorPayload struct {
	Message string `json:"message"`
}

type GameUpdate struct {
	MessageType        string          `json:"type"`
	SequenceNumber     int             `json:"sequence_number"`
	Payload            json.RawMessage `json:"payload"`
	ConnectedPositions []int           `json:"connected_positions,omitempty"`
	PlayerPosition     *int            `json:"player_position,omitempty"`
}
