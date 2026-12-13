Gator

Gator is a Go command-line RSS feed aggregator backed by PostgreSQL. It allows users to register, follow RSS feeds, and continuously scrape and view feed updates.

Requirements

• Go 1.27.2 or newer
• PostgreSQL
• Goose CLI for applying database migrations

Setup

Create ~/.gatorconfig.json with your PostgreSQL connection URL:
json
{
  "db_url": "postgres://<user>:<password>@localhost:5432/<database>?sslmode=disable",
  "current_user_name": ""
}
Use code with caution.
Replace the placeholders with your database details. Apply the schema migrations:
sh
goose -dir sql/schema postgres "$DATABASE_URL" up
Use code with caution.
Set DATABASE_URL to the same connection URL used in the config file, then run the application from the repository root.

Commands


User Management

sh
go run . register <name>        # Create a user and set them as current
go run . login <name>           # Set an existing user as current
go run . users                  # List all users and mark the current user
go run . reset                  # Delete all users (and cascading data) from the database
Use code with caution.

Feeds & Subscriptions

sh
go run . addfeed <name> <url>   # Add a new RSS feed and automatically follow it
go run . feeds                  # List all saved feeds and the users who created them
go run . follow <url>           # Follow an existing RSS feed by URL
go run . following              # List all feeds the current user is following
go run . unfollow <url>         # Unfollow a feed for the current user
Use code with caution.

Aggregation & Help

sh
go run . agg <time_between_reqs>  # Continuously fetch and print RSS feeds (e.g., 10s, 1m)
go run . help                     # List all available commands
go run . help - <command>         # Show the description for a specific command
Use code with caution.

Notes

• reset permanently deletes every user row and associated feed data in the configured database.
• You must register or login before using authenticated commands (addfeed, follow, following, unfollow).
• The agg command runs in a continuous loop fetching the oldest unfetched feeds first; press Ctrl+C to stop it.

Development

Run the test suite with:
sh
go test ./...
Use code with caution.
Regenerate the database query code after changing SQL queries with:
sh
sqlc generate
Use code with caution.