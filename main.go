package main 

import (
	"fmt"
	"log"
	"github.com/codybarton97/gator/internal/config"
	"os"
	_ "github.com/lib/pq"
	"database/sql"
	"github.com/codybarton97/gator/internal/database"
)

type state struct {
	cfg *config.Config
	db *database.Queries
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
		return
	}

	dbURL := cfg.DBURL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	dbQueries := database.New(db)

	programState := &state {
		cfg: &cfg,
		db: dbQueries,
	}

	cmds := commands{
    	registeredCommands: make(map[string]func(*state, command) error),
	}
	cmds.register("browse", middlewareLoggedIn(handlerBrowse))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("feeds", handlerFeeds)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("agg", handlerAgg)
	cmds.register("users", handlerUsers)
	cmds.register("reset", handlerReset)
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	if len(os.Args) < 2 {
		log.Fatal("need at least 2 arguments")
	}
	
	

	cmdName := os.Args[1]
	cmdArgs := os.Args[2:]
	err = cmds.run(programState, command{Name: cmdName, Args: cmdArgs})
	if err != nil {
    	log.Fatal(err)
	}
}