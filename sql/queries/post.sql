
-- name: CreatePost :one
INSERT INTO posts(
    id,
    feed_id,
    title,
    url,
    description,
    published_at
) VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetUserPosts :many
SELECT posts.* FROM posts LEFT JOIN feeds ON feeds.id = posts.feed_id WHERE feeds.user_id = $1 ORDER BY posts.created_at DESC LIMIT $2;

