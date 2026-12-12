-- +goose Up
CREATE TABLE posts (
	id serial PRIMARY KEY,
	created_at timestamp NOT NULL DEFAULT now(),
	updated_at timestamp NOT NULL DEFAULT now(),
	title text NOT NULL,
	url text UNIQUE NOT NULL,
	description text,
	published_at timestamp NOT NULL,
	feed_id integer NOT NULL REFERENCES feeds (id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE IF EXISTS posts;
