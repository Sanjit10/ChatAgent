package cmd

import (
	tea "charm.land/bubbletea/v2"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	var cmd tea.Cmd

	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.Viewport.SetWidth(ws.Width)
		m.Viewport.SetHeight(ws.Height)
		m.Viewport.SetContent(renderMessage(m.Messages))
	}
	switch m.CurrentScreen {
	case ScreenChat:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			switch msg.String() {
			case "ctrl+c", "q":
				return m, tea.Quit
			}
		case tea.WindowSizeMsg:
			m.Viewport.SetHeight(m.Viewport.Height() - 2)
		}
	case ScreenAuth:
		if keyPress, ok := msg.(tea.KeyPressMsg); ok {
			switch keyPress.String() {
			case "ctrl+c":
				return m, tea.Quit
			case "tab":
				switch true {
				case m.UsernameInput.Focused():
					cmd = m.PasswordInput.Focus()
					m.UsernameInput.Blur()
				case m.PasswordInput.Focused():
					cmd = m.UsernameInput.Focus()
					m.PasswordInput.Blur()
				}
			case "enter":
				err := m.Authenticator.Authenticate(m.UsernameInput.Value(), m.PasswordInput.Value())
				if err != nil {
					m.ErrorMessage = err.Error()
				} else {
					m.Viewport.GotoBottom()
					m.Viewport.SetHeight(m.Viewport.Height() - 2)
					m.CurrentScreen = ScreenChat
				}

			}
		}
		switch true {
		case m.UsernameInput.Focused():
			m.UsernameInput, cmd = m.UsernameInput.Update(msg)
		case m.PasswordInput.Focused():
			m.PasswordInput, cmd = m.PasswordInput.Update(msg)
		}
	}
	m.Viewport, cmd = m.Viewport.Update(msg)
	return m, cmd
}
