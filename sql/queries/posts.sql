-- name: CreatePost :one
INSERT INTO
	posts (title, url, description, published_at, feed_id)
VALUES
	($1, $2, $3, $4, $5)
ON CONFLICT (url) DO UPDATE SET
	title = EXCLUDED.title,
	description = EXCLUDED.description,
	published_at = EXCLUDED.published_at,
	feed_id = EXCLUDED.feed_id
RETURNING
	*;

-- name: ListUserPosts :many
SELECT
	*
FROM
	posts
	JOIN feeds ON posts.feed_id = feeds.id
WHERE
	feeds.user_id = $1
ORDER BY
	posts.published_at DESC
LIMIT
	$2
OFFSET
	$3;
