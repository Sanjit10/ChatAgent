package cmd

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/Sanjit10/ChatAgent/clients/tui/auth"
	"github.com/Sanjit10/ChatAgent/clients/tui/domain"
	"github.com/Sanjit10/ChatAgent/clients/tui/screens"
	"github.com/Sanjit10/ChatAgent/clients/tui/store"
)

type Model struct {
	Screen          screens.ScreenState
	StartupMessages []domain.Message
	Width           int
	Height          int
}

func InitModel(chatStore store.ChatStore) (Model, error) {
	chat, err := chatStore.LoadMessages()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		chat = []domain.Message{}
	}
	model := Model{
		Screen:          screens.NewAuthScreen(auth.HardCodedAuth{}),
		StartupMessages: chat,
	}
	return model, nil
}

func (m Model) Init() tea.Cmd {
	return m.Screen.Init()
}
