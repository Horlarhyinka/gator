-- name: CreateFeed :one
INSERT INTO feeds(id, name, url, user_id, created_at, updated_at) VALUES($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetUserFeedByUrl :one
SELECT * FROM feeds WHERE user_id = $1 AND url = $2;

-- name: GetFeedByUrl :one
SELECT * FROM feeds WHERE url = $1;

-- name: GetAllFeeds :many
SELECT *, u.name AS username FROM feeds JOIN users u ON feeds.user_id = u.id ORDER BY feeds.created_at DESC;

-- name: MarkFeedFetched :execresult
UPDATE feeds SET last_fetched_at = NOW(), updated_at = NOW()
 WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT * FROM feeds ORDER BY last_fetched_at ASC LIMIT 1;