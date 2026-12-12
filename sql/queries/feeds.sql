-- name: CreateFeed :one
INSERT INTO
	feeds (name, url, user_id)
VALUES
	($1, $2, $3)
RETURNING
	*
;

-- name: ListFeeds :many
SELECT
	feeds.name,
	feeds.url,
	users.name AS user_name
FROM
	feeds
	JOIN users ON feeds.user_id = users.id
;

-- name: GetFeed :one
SELECT
	feeds.*
FROM
	feeds
WHERE
	feeds.url = $1
;

-- name: MarkFeedFetched :exec
UPDATE feeds
SET
	last_fetched_at = now(),
	updated_at = now()
WHERE
	feeds.id = $1
;

-- name: GetNextFeedToFetch :one
SELECT
	*
FROM
	feeds
ORDER BY
	feeds.last_fetched_at ASC NULLS FIRST
LIMIT
	1;
