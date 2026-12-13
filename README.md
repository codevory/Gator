# Gator

Gator is a Go command-line RSS feed aggregator backed by PostgreSQL. It lets users register locally, follow RSS feeds, and collect feed updates in a continuous polling loop.

## Features

- Create and switch between users
- Add RSS feeds and automatically follow newly added feeds
- Follow or unfollow feeds shared by other users
- List feeds, feed subscriptions, and registered users
- Poll the next least-recently-fetched feed at a configurable interval
- Save feed posts and browse recent posts from followed feeds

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

Build the executable from the repository root:

```sh
go build
```

This creates a `Gator` executable in the repository root. Run it with `./Gator` followed by a command and its arguments.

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

Run commands from the repository root after building the executable:

```sh
./Gator <command> [arguments]
```

### User Management

| Command | Description |
| --- | --- |
| `./Gator register <name>` | Register a user and set it as the current user. |
| `./Gator login <name>` | Set an existing user as the current user. |
| `./Gator users` | List all users; mark the current user with `*`. |
| `./Gator reset` | Delete all users and their cascading feed data. |

### Feeds and Subscriptions

| Command | Description |
| --- | --- |
| `./Gator addfeed <name> <url>` | Add a feed and follow it as the current user. |
| `./Gator feeds` | List saved feeds and their creator names. |
| `./Gator follow <url>` | Follow a feed that already exists in the database. |
| `./Gator following` | List feeds followed by the current user. |
| `./Gator unfollow <url>` | Unfollow a feed for the current user. |

### Aggregation and Browsing

Start a continuous feed polling loop:

```sh
./Gator agg <duration>
```

For example:

```sh
./Gator agg 30s
./Gator agg 1m
./Gator agg 1h
```

Gator fetches the next feed that is due, saves its posts, and prints feed updates. The loop continues until it is stopped with <kbd>Ctrl</kbd>+<kbd>C</kbd>.

Browse posts from feeds followed by the current user:

```sh
./Gator browse [limit]
```

The limit is optional and defaults to `2`. For example, `./Gator browse 10` displays up to 10 posts. Run `agg` to collect posts before browsing them.

### Command Help

```sh
./Gator help
./Gator help - <command>
```

For example, `./Gator help - feeds` displays the description for the `feeds` command. The first command lists the available command names; the second prints the description for a specific command.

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

Before running `./Gator reset`, confirm that the database URL in `~/.gatorconfig.json` points to the intended database.