Gator is a blog aggregator with a database that can hold multiple logins and store, remove, and return truncated versions of followed blog sites for quick research needs.

## Requirements
* Go (minimum version 1.27+)
* PostgreSQL
* Goose: `go install github.com/pressly/goose/v3/cmd/goose@latest`

## Install
```bash
go install github.com/crackajacknmac/gator@latest
```
Open a fresh terminal and run `gator` to confirm it's on your PATH.

## Setup
1. Open psql shell (/psql)
2. Run `CREATE DATABASE gator;`
3. If using Linux/WSL, set the password using --
   ```
   ALTER USER postgres PASSWORD 'yourpassword';`
   ```
4. git clone https://github.com/crackajacknmac/gator.git
5. cd gator/sql/schema
6. Run the following command to create the tables -- `goose postgres "postgres://postgres:yourpassword@localhost:5432/gator?sslmode=disable" up`
7.  Create `~/.gatorconfig.json` containing your `db_url`
   ```
{
  "db_url": "postgres://postgres:yourpassword@localhost:5432/gator?sslmode=disable"
}
```

## Usage
Once a user is registered and logged in, they can add, delete, and browse feeds from sites added to the database all from the same terminal. Some examples include:
* Run `gator register username` to create and log in a user.
* Run `gator addfeed url` to add a url to your list of feeds
* Run `gator agg 10s` to return some basic information from your feeds in 10 second looping intervals

## Commands
Run each as `gator <command>`
*  `login <username>` : takes a command and a username; change current user logged in 
*  `register <username>` :  takes a command and a username; registers a new user to database
*  `reset <>` :  takes a command; deletes users from database (CANNOT BE UNDONE)
*  `users <>` :  takes a command; returns all users in database
*  `agg <time>` : takes a command and time interval; retrieves feeds for current user in <time> intervals; ctrl + c to stop loop
        --Note: time should be notated as 1m for 1 minute or 30s for 30 seconds--
*  `addfeed <url>` : takes a command and url; adds the feed to the current user's database 
*  `feeds <>` :  takes a command; lists the current feeds for the current user
*  `follow <url>` : takes a command and url; creates a feed follow for for that user with provided <url> 
*  `following <>` : takes a command; lists the feeds that the user is following 
*  `unfollow <url>` : takes a command and a url; removes the feed from the user's follow list 
*  `browse <optional* limit>` : takes a command and optional limit; returns a list of titles, urls, descriptions, and pub dates for the followed feeds for the current user 
