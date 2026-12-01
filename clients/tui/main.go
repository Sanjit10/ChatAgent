package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/Sanjit10/ChatAgent/clients/tui/cmd"
	"github.com/Sanjit10/ChatAgent/clients/tui/store"
)

func main() {
	jsStore := store.JsonStore{
		Path: "./data.json",
	}
	intitialModel, err := cmd.InitModel(jsStore)
	if err != nil {
		fmt.Printf("Error : %v", err)
		os.Exit(1)
	}
	p := tea.NewProgram(intitialModel)
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
}
