package main

import (
	"database/sql"
	"fmt"
	"os"

	"github.com/ethanefung/gator/internal/config"
	"github.com/ethanefung/gator/internal/database"
	_ "github.com/lib/pq"
)

type state struct {
	cfg  *config.Config
	db   *database.Queries
	done chan struct{}
}

func main() {
	s := &state{}
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("config.Read Error: %v", err)
		os.Exit(1)
	}
	s.cfg = &cfg
	s.done = make(chan struct{})

	dbConn, err := sql.Open("postgres", cfg.URL)
	if err != nil {
		fmt.Printf("sql.Open Error: %v", err)
	}
	s.db = database.New(dbConn)

	cmds := &commands{
		handlers: make(map[string]func(*state, command) error),
	}
	cmds.register("help", handlerHelp)
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerReset)
	cmds.register("users", handlerUsers)
	cmds.register("agg", middlewareLoggedIn(handlerScrapeFeeds))
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerListFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollowFeed))
	cmds.register("following", middlewareLoggedIn(handlerFollowingFeeds))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollowFeed))
	cmds.register("browse", middlewareLoggedIn(handlerBrowseFeeds))

	args := os.Args
	if len(args) < 2 {
		fmt.Println("Usage: gator <command> [<args>]")
		os.Exit(1)
	}
	cmd := command{
		name: args[1],
		args: args[2:],
	}
	if err := cmds.run(s, cmd); err != nil {
		fmt.Printf("%v\n", err)
		os.Exit(1)
	} else {
		fmt.Println("OK")
	}
}
