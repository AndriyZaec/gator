# gator

`gator` is a command-line RSS aggregator written in Go.  
It stores users, feeds, follows, and posts in PostgreSQL.

## Prerequisites

You need these installed before running `gator`:

- [Go](https://go.dev/dl/)
- [PostgreSQL](https://www.postgresql.org/download/)

## Install the CLI

### Option 1: Install from this local repo
From the repo root:

```bash
go install .
```

### Option 2: Install from GitHub
```bash
go install github.com/andriyzaec/gator@latest
```

After install, make sure your Go bin directory is in your `PATH` (commonly `$(go env GOPATH)/bin`).

## Database setup

1. Create a Postgres database for gator (example name: `gator`).
2. Run migrations from `sql/schema` (this project uses Goose-formatted migrations).

Example with Goose installed:

```bash
goose -dir sql/schema postgres "postgres://username:password@localhost:5432/gator?sslmode=disable" up
```

## Config file

Create a config file at:

```text
~/.gatorconfig.json
```

Example:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

## Usage

Run:

```bash
gator <command> [args...]
```

Common commands:

- `gator register <username>` — create a user
- `gator login <username>` — set current user
- `gator users` — list users
- `gator addfeed "<name>" "<url>"` — add a feed and follow it
- `gator feeds` — list all feeds
- `gator follow "<url>"` — follow an existing feed
- `gator following` — list feeds followed by current user
- `gator unfollow "<url>"` — unfollow a feed
- `gator agg <duration>` — continuously fetch feeds (example: `1m`)
- `gator browse <limit>` — show recent posts for current user
- `gator reset` — reset user data (development utility)

Go programs are statically compiled binaries, so after `go build` or `go install`, you can run `gator` directly.

## Architecture

`gator` is a CLI-first RSS aggregator with a PostgreSQL backend.

1. **CLI Layer** (`main.go`, `*_handlers.go`)
   - Parses command-line arguments and routes to command handlers.
2. **Config Layer** (`internal/config`)
   - Reads/writes `~/.gatorconfig.json` (`db_url`, `current_user_name`).
3. **Data Layer** (`internal/database`, `sql/queries`, `sql/schema`)
   - Uses sqlc-generated PostgreSQL queries and Goose migrations.
4. **Ingestion Layer** (`scraper.go`, `internal/rss`)
   - Fetches RSS feeds on intervals and stores new posts.
5. **User Flow**
   - Register/login -> add/follow feeds -> aggregate posts -> browse results.

## Folder Structure

```text
gator/
├── main.go              # Entry point, command registration
├── command.go           # Command type and dispatcher
├── state.go             # App state (DB + config)
├── middleware.go         # Auth middleware
├── user_handlers.go     # register, login, users, reset
├── feed_handlers.go     # addfeed, feeds, agg, browse
├── follow_handlers.go   # follow, following, unfollow
├── scraper.go           # RSS fetch and post storage
├── go.mod
├── go.sum
├── sqlc.yaml
├── internal/
│   ├── config/          # Config read/write (~/.gatorconfig.json)
│   ├── database/        # sqlc-generated query bindings
│   └── rss/             # RSS fetch and parse logic
└── sql/
    ├── schema/          # Goose migration files
    └── queries/         # sqlc query definitions
```

## Roadmap

- [x] Build a Go-based CLI RSS aggregator (`gator`)
- [x] Add PostgreSQL-backed persistence for users, feeds, follows, and posts
- [x] Add user commands (`register`, `login`, `users`, `reset`)
- [x] Add feed commands (`addfeed`, `feeds`)
- [x] Add follow management (`follow`, `following`, `unfollow`)
- [x] Add aggregation command (`agg`) to fetch and store posts from feeds
- [x] Add browsing command (`browse`) to view recent posts for the current user
- [x] Add config-based runtime setup via `~/.gatorconfig.json`
- [ ] Add sorting and filtering options to the `browse` command
- [ ] Add pagination to the `browse` command
- [ ] Add concurrency to the `agg` command so it can fetch more frequently
- [ ] Add a `search` command that allows fuzzy searching of posts
- [ ] Add bookmarking or liking posts
- [ ] Add a TUI to select and view posts in a more readable terminal format
- [ ] Write a service manager that keeps `agg` running in the background and restarts it if it crashes
