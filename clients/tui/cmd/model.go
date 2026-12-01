package cmd

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/Sanjit10/ChatTUI/auth"
	"github.com/Sanjit10/ChatTUI/domain"
	"github.com/Sanjit10/ChatTUI/screens"
	"github.com/Sanjit10/ChatTUI/store"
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
