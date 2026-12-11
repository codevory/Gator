# Gator

Gator is a Go command-line application that stores users in PostgreSQL.

## Requirements

- Go 1.27.2 or newer
- PostgreSQL
- Goose CLI for applying the database migration

## Setup

Create `~/.gatorconfig.json` with your PostgreSQL connection URL:

```json
{
  "db_url": "postgres://<user>:<password>@localhost:5432/<database>?sslmode=disable",
  "current_user_name": ""
}
```

Replace the placeholders with your database details. Apply the schema migration:

```sh
goose -dir sql/schema postgres "$DATABASE_URL" up
```

Set `DATABASE_URL` to the same connection URL used in the config file, then run
the application from the repository root.

## Commands

```sh
go run . register <name>  # Create a user and set them as current
go run . login <name>     # Set an existing user as current
go run . users            # List users and mark the current user
go run . reset            # Delete all users from the database
go run . addfeed <name> <url>  # Add a feed for the current user
go run . feeds                # List saved feeds and their users
go run . agg                  # Fetch and print entries from the built-in feed
```

`reset` permanently deletes every user row in the configured database.
Register or log in before using `addfeed`. The `agg` command currently fetches
the built-in Wagslane RSS feed; it does not yet poll feeds saved with `addfeed`.

## Development

Run the test suite with:

```sh
go test ./...
```

Regenerate the database query code after changing SQL queries with:

```sh
sqlc generate
```
