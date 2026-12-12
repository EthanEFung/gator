-- name: CreateUser :one
INSERT INTO
	users (name)
VALUES
	($1)
RETURNING
	*;

-- name: GetUser :one
SELECT
	*
FROM
	users
WHERE
	name = $1;

-- name: TruncateUsers :exec
TRUNCATE TABLE users RESTART IDENTITY CASCADE;

-- name: ListUsers :many
SELECT * from users;
