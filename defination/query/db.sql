-- name: CreateUser :one
INSERT INTO users (
    username, email, password_hash, full_name, bio, profile_picture_url, is_verified, status
) VALUES (
    ?, ?, ?, ?, ?, ?, ?, ?
)
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE user_id = ?;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = ?;

-- name: CreatePost :one
INSERT INTO posts (
    user_id, content, media_url, is_public
) VALUES (
    ?, ?, ?, ?
)
RETURNING *;

-- name: GetPostsByUserID :many
SELECT * FROM posts WHERE user_id = ? ORDER BY created_at DESC;

-- name: CreateConversation :one
INSERT INTO conversations (user1_id, user2_id)
VALUES (?, ?)
ON CONFLICT(user1_id, user2_id) DO NOTHING
RETURNING *;

-- name: GetConversationBetween :one
SELECT * FROM conversations
WHERE (user1_id = ? AND user2_id = ?) OR (user1_id = ? AND user2_id = ?);

-- name: CreateMessage :one
INSERT INTO messages (
    conversation_id, sender_id, content, media_url
) VALUES (?, ?, ?, ?)
RETURNING *;

-- name: GetMessagesByConversation :many
SELECT * FROM messages
WHERE conversation_id = ?
ORDER BY created_at ASC;

-- name: CreateFriendship :exec
INSERT INTO friendships (user1_id, user2_id, status)
VALUES (?, ?, 'pending');

-- name: AcceptFriendship :exec
UPDATE friendships
SET status = 'accepted', accepted_at = CURRENT_TIMESTAMP
WHERE (user1_id = ? AND user2_id = ?) OR (user1_id = ? AND user2_id = ?);

-- name: GetFriendsByUserID :many
SELECT
    CASE WHEN user1_id = ? THEN user2_id ELSE user1_id END AS friend_id,
    status, accepted_at
FROM friendships
WHERE (user1_id = ? OR user2_id = ?) AND status = 'accepted';