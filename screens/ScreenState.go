package screens

import (
	tea "charm.land/bubbletea/v2"
)

type ScreenState interface {
	Update(msg tea.Msg) (ScreenState, tea.Cmd)
	View() string
	Init() tea.Cmd
}




