# Gator - CLI RSS Feed Aggregator
Gator is a command-line tool that collects RSS feeds and lets you browse posts in your terminal.


## Requirements
Before using Gator, install the following:

- **Go** (1.21 or higher)
- **PostgreSQL** (15 or higher)
- **Goose** (v3.30.2 or higher)


## Installation
Install the `gator` CLI using `go install` (replace `<your-username>` with your GitHub username):

```bash
go install github.com/<your-username>/gator@latest
```

## Setup
1. Create a PostgreSQL database named `gator`:
```bash
createdb gator
```
2. Run the database migrations with `Goose`(Use your own Postgres credentials):
```bash
goose -dir sql/schema postgres "postgres://<username>:<password>@localhost:5432/gator" up
```
3. Create a file called `~/.gatorconfig.json` with this content(Use your own Postgres credentials):
```bash
{
"db_url": "postgres://<username>:<password>@localhost:5432/gator?sslmode=disable"
}
```


## Usage
Register a new user and set them as active:
```bash
gator register Cody
```
Add an RSS feed and follow it(use any valid RSS XML link):
```bash
gator addfeed "Hacker News" "https://news.ycombinator.com/rss"
```
Run the aggregator to fetch posts on a set interval(Example every 5 seconds):
```bash
gator agg 5s
```
Browse the most recent posts from your followed feeds(Defaults to 2 if no limit given):
```bash
gator browse 5
```
List all feeds in the database:
```bash
gator feeds
```
Follow or unfollow an existing feed by URL:
```bash
gator follow "https://news.ycombinator.com/rss"
gator unfollow "https://news.ycombinator.com/rss"
```






# gator
