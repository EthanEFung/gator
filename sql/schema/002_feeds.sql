-- +goose Up
CREATE TABLE feeds (
	id serial PRIMARY KEY,
	created_at timestamp NOT NULL DEFAULT now(),
	updated_at timestamp NOT NULL DEFAULT now(),
	name text NOT NULL,
	url text UNIQUE NOT NULL,
	user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE feeds;
