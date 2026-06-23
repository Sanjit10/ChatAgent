package cmd

import (
	tea "charm.land/bubbletea/v2"
	"github.com/Sanjit10/ChatTUI/screens"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := msg.(screens.AuthSuccessMsg); ok {
		m.Screen = screens.NewChatScreen(m.StartupMessages)
	}
	screenState, cmd := m.Screen.Update(msg)
	m.Screen = screenState
	return m, cmd
}
