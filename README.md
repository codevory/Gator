# Gator

Gator is a Go command-line RSS feed aggregator backed by PostgreSQL. It lets users register locally, follow RSS feeds, and collect feed updates in a continuous polling loop.

## Features

- Create and switch between users
- Add RSS feeds and automatically follow newly added feeds
- Follow or unfollow feeds shared by other users
- List feeds, feed subscriptions, and registered users
- Poll the next least-recently-fetched feed at a configurable interval
- Parse and display RSS channel and item titles

## Requirements

- Go 1.27.2 or newer
- PostgreSQL
- Goose for database migrations
- sqlc for regenerating database query code

## Installation

Clone the repository and download the Go dependencies:

```sh
git clone https://github.com/codevory/Gator.git
cd Gator
go mod download
```

## Configuration

Gator reads its database configuration from `~/.gatorconfig.json`.

Create the file with a PostgreSQL connection URL:

```json
{
  "db_url": "postgres://<user>:<password>@localhost:5432/<database>?sslmode=disable",
  "current_user_name": ""
}
```

Replace `<user>`, `<password>`, and `<database>` with your PostgreSQL values.

## Database Setup

Apply the schema migrations with Goose:

```sh
goose -dir sql/schema postgres "postgres://<user>:<password>@localhost:5432/<database>?sslmode=disable" up
```

Use the same database URL in `~/.gatorconfig.json` and the Goose command.

To remove the migrations:

```sh
goose -dir sql/schema postgres "postgres://<user>:<password>@localhost:5432/<database>?sslmode=disable" down
```

## Usage

Run commands from the repository root:

```sh
go run . <command> [arguments]
```

### User Management

| Command | Description |
| --- | --- |
| `go run . register <name>` | Register a user and set it as the current user. |
| `go run . login <name>` | Set an existing user as the current user. |
| `go run . users` | List all users; mark the current user with `*`. |
| `go run . reset` | Delete all users and their cascading feed data. |

### Feeds and Subscriptions

| Command | Description |
| --- | --- |
| `go run . addfeed <name> <url>` | Add a feed and follow it as the current user. |
| `go run . feeds` | List saved feeds and their creator names. |
| `go run . follow <url>` | Follow a feed that already exists in the database. |
| `go run . following` | List feeds followed by the current user. |
| `go run . unfollow <url>` | Unfollow a feed for the current user. |

### Aggregation

Start a continuous feed polling loop:

```sh
go run . agg <duration>
```

For example:

```sh
go run . agg 30s
go run . agg 1m
go run . agg 1h
```

Gator fetches the next feed that is due, marks it as fetched, and prints its channel title and feed items. The loop continues until it is stopped with <kbd>Ctrl</kbd>+<kbd>C</kbd>.

### Command Help

```sh
go run . help
go run . help - <command>
```

The first command lists the available command names. The second prints the description for a specific command.

## Development

Run the test suite:

```sh
go test ./...
```

After changing files in `sql/queries` or `sql/schema`, regenerate the Go database code:

```sh
sqlc generate
```

## Data Reset

`reset` permanently deletes every user row. Because feeds and feed follows reference users and feeds with cascading deletes, it also removes dependent feed and subscription data.

Before running `reset`, confirm that the database URL in `~/.gatorconfig.json` points to the intended database.
