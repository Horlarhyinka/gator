package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/Horlarhyinka/gator/internal/cli"
	"github.com/Horlarhyinka/gator/internal/config"
	"github.com/Horlarhyinka/gator/internal/database"
	_ "github.com/lib/pq"
)


func main() {
	ctx := context.Context(context.Background())
	currentConfig, err := config.Read(); if err != nil{
		fmt.Printf("error reading config file: %v\n", err)
		return
	}
	currentConfig.DbURL = "postgres://gatoruser:gatorpassword@localhost:5432/gator"
	currentConfig.SetUser()
	config, err := config.Read(); if err != nil{
		fmt.Printf("error reading config file: %v\n", err)
		os.Exit(1)
		return
	}
	db, err := sql.Open("postgres", config.DbURL); if err != nil{
		fmt.Printf("error stating db: %v\n", err)
		os.Exit(1)
		return
	}

	defer db.Close()

	dbQueries := database.New(db)
	state := cli.State{
		Config: &config,
		Db: dbQueries,
		Ctx: &ctx,
	}

	handlers := make(map[string]func(*(cli.State), cli.Command)error)

	commands := cli.Commands{
		All: handlers,
	}

	commands.Register("login", cli.HandleLogin)
	commands.Register("register", cli.HandleRegister)
	commands.Register("reset", cli.HandleReset)
	commands.Register("users", cli.HandleGetUsers)
	commands.Register("agg", cli.HandleAggregate)
	commands.Register("addfeed", cli.HandleAddFeed)
	commands.Register("feeds", cli.HandleGetFeeds)
	commands.Register("follow", cli.HandleFollowFeed)
	commands.Register("following", cli.HandleGetUserFollowFeeds)
	commands.Register("unfollow", cli.HandleUnfollow)
	commands.Register("browse", cli.HandleBrowse)
	args := os.Args

	if len(args) < 2{
		fmt.Printf("provide a valid command.\n")
		os.Exit(1)
		return
	}
	commandName := args[1]
	commandArgs := args[2:]

	err = commands.Run(&state, cli.Command{
		Name: commandName,
		Arguments: commandArgs,
	}); if err != nil{
		fmt.Printf("%q execution failed: %v\n", commandName, err)
		os.Exit(1)
		return
	}
	
}