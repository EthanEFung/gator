-- +goose Up
CREATE TABLE users (
	id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
	created_at timestamp NOT NULL DEFAULT now(),
	updated_at timestamp NOT NULL DEFAULT now(),
	name text UNIQUE NOT NULL
);

-- +goose Down
DROP TABLE users;
