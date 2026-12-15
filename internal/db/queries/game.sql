-- name: CreateGame :one
INSERT INTO games (game_id, game_type, status, created_by, created_at, updated_at, settings)
VALUES (?, ?, 'open', ?, ?, ?, ?)
RETURNING *;

-- name: InsertPosition :exec
INSERT INTO positions (game_id, user_id, position) VALUES (?, ?, ?);

-- name: InsertGameEvent :exec
INSERT INTO game_events (game_id, position, sequence_number, payload, new_state, game_status, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: GetGameEventCount :one
SELECT COUNT(*) FROM game_events WHERE game_id = ?;

-- name: FinishGame :execresult
UPDATE games SET status = 'finished', finished_at = ?, updated_at = ? WHERE id = ? AND status = 'open';

-- name: GetGameByGameID :one
SELECT * FROM games WHERE game_id = ?;

-- name: GetGameEventsByGameRowID :many
SELECT * FROM game_events WHERE game_id = ? ORDER BY sequence_number;

-- name: GetPlayersByGameRowID :many
SELECT p.position, u.user_id, u.display_name
FROM positions p
JOIN users u ON u.id = p.user_id
WHERE p.game_id = ?
ORDER BY p.position;
