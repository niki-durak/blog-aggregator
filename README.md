# Gator — RSS Feed Aggregator

A command-line RSS feed aggregator written in Go. Gator allows users to manage RSS feeds, follow feeds, collect posts, and browse them from the terminal.

## Features

- User registration and login
- Add and manage RSS feeds
- Follow and unfollow feeds
- Fetch posts from RSS feeds automatically
- Store posts in PostgreSQL
- Browse the latest posts with a configurable limit
- Prevent duplicate posts using unique URLs

## Tech Stack

- **Go**
- **PostgreSQL**
- **SQLC** — type-safe Go code generated from SQL queries
- **Goose** — database migrations
- **lib/pq** — PostgreSQL driver

## Requirements

- Go
- PostgreSQL
- Goose

## Configuration

Create a `~/.gatorconfig.json` file:

```json
{
  "db_url": "postgres://username:password@localhost:5432/gator?sslmode=disable",
  "current_user_name": ""
}
```

Replace the database credentials with your own.

## Usage

Build the application:

```bash
go build -o gator
```

Register a new user:

```bash
./gator register <username>
```

Add an RSS feed:

```bash
./gator addfeed <name> <url>
```

Follow a feed:

```bash
./gator follow <url>
```

Start collecting posts:

```bash
./gator agg 1m
```

Browse the latest posts:

```bash
./gator browse
./gator browse 5
```

Other available commands:

```bash
./gator users
./gator feeds
./gator following
./gator unfollow <url>
./gator login <username>
```

## About

This project was built as part of the [Boot.dev](https://www.boot.dev/) backend development curriculum.