package game

import (
	"encoding/json"

	"github.com/AlexWendland/go-games-site/internal/game/quantum"
	"github.com/AlexWendland/go-games-site/internal/game/tictactoe"
	"github.com/AlexWendland/go-games-site/internal/game/topconnectfour"
	"github.com/AlexWendland/go-games-site/internal/game/ultimate"
	"github.com/AlexWendland/go-games-site/internal/game/wizard"
	"github.com/AlexWendland/go-games-site/internal/lobby"
	"github.com/AlexWendland/go-games-site/internal/match"
)

// Factory holds the constructors for a single game type.
type Factory struct {
	NewSettings func() lobby.GameSettings
	NewGame     func(settings json.RawMessage) (match.Game, error)
}

// Registry maps game type names to their factories.
var Registry = map[string]Factory{
	"tictactoe": {
		NewSettings: func() lobby.GameSettings { return tictactoe.NewSettings() },
		NewGame:     func(settings json.RawMessage) (match.Game, error) { return tictactoe.NewGame(settings) },
	},
	"ultimate": {
		NewSettings: func() lobby.GameSettings { return ultimate.NewSettings() },
		NewGame:     func(settings json.RawMessage) (match.Game, error) { return ultimate.NewGame(settings) },
	},
	"topconnectfour": {
		NewSettings: func() lobby.GameSettings { return topconnectfour.NewSettings() },
		NewGame:     func(settings json.RawMessage) (match.Game, error) { return topconnectfour.NewGame(settings) },
	},
	"wizard": {
		NewSettings: func() lobby.GameSettings { return wizard.NewSettings() },
		NewGame:     func(settings json.RawMessage) (match.Game, error) { return wizard.NewGame(settings) },
	},
	"quantum": {
		NewSettings: func() lobby.GameSettings { return quantum.NewSettings() },
		NewGame:     func(settings json.RawMessage) (match.Game, error) { return quantum.NewGame(settings) },
	},
}
