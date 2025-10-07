package cli

import (
	"context"
	"fmt"

	"github.com/Horlarhyinka/gator/internal/config"
	"github.com/Horlarhyinka/gator/internal/database"
)

type State struct{
	Config *(config.Config)
	Db *(database.Queries)
	Ctx *(context.Context)
}

type Command struct{
	Name string
	Arguments []string
}

type Commands struct{
	All map[string]func(*State, Command)error
}



func (c *Commands) Run(state *State, cmd Command) error{
	targetFunc, ok := c.All[cmd.Name] 
	if !ok {
		return fmt.Errorf("%s command is not recognised", cmd.Name)
	}
	err := targetFunc(state, cmd); if err != nil {
		return fmt.Errorf("error running command %q: %w", cmd.Name, err)
	}
	return nil
}

func (c *Commands) Register(name string, handler func(*State, Command)error) error{
	c.All[name] = handler
	return nil
}



