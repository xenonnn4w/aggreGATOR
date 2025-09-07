package main

import (
	"fmt"
	"log"
	"os"

	"github.com/xenonnn4w/aggreGATOR/internal/config"
	"github.com/xenonnn4w/aggreGATOR/internal/state"
)

func main() {
	fmt.Println("Starting Gator...")
	cfg, err := config.Read()
	if err != nil {
		log.Fatal("Error reading config:", err)
		return
	}
	appState := &state.State{
		Config: &cfg,
	}
	cmds := state.NewCommands()
	if len(os.Args) < 2 {
		log.Fatal(err)
		fmt.Println("Usage: aggreGATOR <command> [args]")
		return
	}
	cmd := state.Command{
		Name: os.Args[1],
		Args: os.Args[2:],
	}
	err = cmds.Run(appState, cmd)
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Printf("Inital config: %+v\n", cfg)

	fmt.Printf("State created with config: %+v\n", appState.Config)
}
