-- +goose Up
CREATE TABLE IF NOT EXISTS feed_follow (
	id serial PRIMARY KEY,
	created_at timestamp NOT NULL DEFAULT now(),
	user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	feed_id integer NOT NULL REFERENCES feeds(id) ON DELETE CASCADE,
	UNIQUE (user_id, feed_id)
);

-- +goose Down
DROP TABLE IF EXISTS feed_follow;
