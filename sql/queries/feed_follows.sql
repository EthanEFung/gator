-- name: CreateFeedFollow :one
WITH
	inserted_feed_follow AS (
		INSERT INTO
			feed_follow (user_id, feed_id)
		VALUES
			($1, $2)
		RETURNING
			*
	)
SELECT
	inserted_feed_follow.*,
	feeds.name AS feed_name,
	users.name AS user_name
FROM
	inserted_feed_follow
	JOIN feeds ON inserted_feed_follow.feed_id = feeds.id
	JOIN users ON inserted_feed_follow.user_id = users.id
;

-- name: ListUserFeedFollows :many
SELECT
	feed_follow.*,
	feeds.name AS feed_name,
	users.name AS user_name
FROM
	feed_follow
	JOIN users ON feed_follow.user_id = users.id
	JOIN feeds ON feed_follow.feed_id = feeds.id
WHERE
	users.name = $1
;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follow
WHERE
	feed_follow.user_id = $1
	AND feed_follow.feed_id = (
		SELECT
			id
		FROM
			feeds
		WHERE
			url = $2
	);
