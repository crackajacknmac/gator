-- name: List :many
SELECT feeds.name AS feed_name,
url,
users.name AS user_name
FROM feeds
LEFT JOIN users ON users.id = feeds.user_id;
