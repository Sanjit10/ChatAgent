package cmd

import tea "charm.land/bubbletea/v2"

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		}
	case tea.WindowSizeMsg:
		isFirst := m.Viewport.Width() == 0
		m.Viewport.SetWidth(msg.Width)
		m.Viewport.SetHeight(msg.Height)
		m.Viewport.SetContent(renderMessage(m.Messages))
		m.Viewport.SetHeight(m.Viewport.Height() - 2)
		if isFirst {
			m.Viewport.GotoBottom()
		}
	}

	var cmd tea.Cmd
	m.Viewport, cmd = m.Viewport.Update(msg)
	return m, cmd
}
