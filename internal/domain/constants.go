package domain

const (
	// Cookies
	SessionCookieName           = "session"
	UserIDCookieName            = "user_id"
	SessionExpriationCookieName = "session_expires_at"

	// Game event keys in DB
	MoveGameEvent  = "move"
	LobbyGameEvent = "lobby"

	// Update types in json
	StateUpdateType       = "state"
	LobbyUpdateType       = "lobby"
	SettingsUpdateType    = "settings"
	ErrorUpdateType       = "error"
	GameStartedUpdateType = "game_started"
	ConnectionUpdateType  = "connection"

	// Game status
	LobbyGameStatus    = "lobby"
	OpenGameStatus     = "open"
	FinishedGameStatus = "finished"
)
