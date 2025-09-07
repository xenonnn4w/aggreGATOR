package state

import (
	"errors"
	"fmt"

	"github.com/xenonnn4w/aggreGATOR/internal/config"
)

type State struct {
	Config *config.Config
}

type Command struct {
	Name string
	Args []string
}

type Commands struct {
	Handlers map[string]func(*State, Command) error
}

func (c *Commands) Run(s *State, cmd Command) error {
	handler, exists := c.Handlers[cmd.Name]
	if !exists {
		return fmt.Errorf("unknown command: %s", cmd.Name)
	}
	return handler(s, cmd)
}

func (c *Commands) Register(name string, f func(*State, Command) error) {
	c.Handlers[name] = f
}

func NewCommands() *Commands {
	return &Commands{
		Handlers: map[string]func(*State, Command) error{
			"login": handlerLogin,
		},
	}
}

func handlerLogin(s *State, cmd Command) error {
	if len(cmd.Args) == 0 {
		return errors.New("signature needed")
	}
	username := cmd.Args[0]

	err := s.Config.SetUser(username)
	if err != nil {
		return fmt.Errorf("failed to set user: %w", err)
	}
	fmt.Printf("User has been set to: %s", username)
	return nil
}
