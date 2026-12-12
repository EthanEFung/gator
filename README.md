# Gator

Gator is a small command-line RSS feed aggregator written in Go. It stores users, feeds, follows, and posts in PostgreSQL so users can subscribe to RSS feeds and browse their collected articles from the terminal.

## How it works

- Users register and select a current account.
- A user adds RSS feeds or follows feeds added by other users.
- The `agg` command periodically fetches feeds and saves their posts.
- The `browse` command displays the most recent posts from the current user's feeds.

## Requirements

- Go (the version required by `go.mod`)
- PostgreSQL
- [Goose](https://github.com/pressly/goose) for database migrations

Install Goose if needed:

```sh
go install github.com/pressly/goose/v3/cmd/goose@latest
```

## Setup

1. Create a PostgreSQL database:

   ```sh
   createdb gator
   ```

   Or create it through your PostgreSQL client and choose any database name.

2. Set a connection URL. For a local PostgreSQL instance, an example is:

   ```sh
   export DATABASE_URL='postgres://postgres:postgres@localhost:5432/gator?sslmode=disable'
   ```

3. Apply the migrations:

   ```sh
   goose -dir sql/schema postgres "$DATABASE_URL" up
   ```

4. Create Gator's configuration file at `~/.gatorconfig.json`:

   ```sh
   printf '{"db_url":"%s","current_user_name":""}\n' "$DATABASE_URL" > ~/.gatorconfig.json
   ```

   The application reads this file directly; `.env` is provided as an example for migration tooling and is not loaded automatically by the application.

5. Build or run Gator:

   ```sh
   go build -o gator .
   ./gator register alice
   ```

   Alternatively, use `go run .` instead of building a binary.

## Commands

```text
gator help                      Show the CLI subcommands
gator register <username>       Create a user and make it current
gator login <username>          Switch the current user
gator users                     List users
gator addfeed <name> <url>      Add and follow an RSS feed
gator feeds                     List all feeds
gator follow <feed_url>         Follow an existing feed
gator following                 List the current user's feeds
gator unfollow <feed_url>       Stop following a feed
gator agg <duration>            Fetch feeds repeatedly (for example, 1m)
gator browse [item_limit]       Show recent posts (default: 2)
gator reset                     Delete all users and related data
```

A typical session looks like this:

```sh
./gator addfeed "The Go Blog" https://go.dev/blog/feed.atom
./gator following

# Keep this running in a separate terminal:
./gator agg 1m

# In another terminal, view downloaded posts:
./gator browse 10
```

`agg` is a long-running process. Stop it with `Ctrl-C`; run it in a separate terminal while using other commands.

## Development

Run the application without building:

```sh
go run . <command> [arguments]
```

Run the Go checks:

```sh
go test ./...
go vet ./...
```

The SQL schema is in `sql/schema`, SQL queries are in `sql/queries`, and generated database access code is in `internal/database`. If queries or schemas change, regenerate the latter with `sqlc generate`.
