package cmd

import (
	tea "charm.land/bubbletea/v2"
	"github.com/Sanjit10/ChatAgent/clients/tui/screens"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if windowSize, ok := msg.(tea.WindowSizeMsg); ok {
		m.Width = windowSize.Width
		m.Height = windowSize.Height
	}

	if authSuccessMsg, ok := msg.(screens.AuthSuccessMsg); ok {
		m.Screen = screens.NewChatScreen(m.StartupMessages, authSuccessMsg.Username, m.Width, m.Height)
		return m, m.Screen.Init()
	}

	screenState, cmd := m.Screen.Update(msg)
	m.Screen = screenState
	return m, cmd
}
