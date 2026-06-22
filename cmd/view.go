package cmd

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
)

func buildHeader(width int) string {
	appName := "ChatTUI"
	status := "Connected"
	spaces := width - len(appName) - len(status)
	if spaces <= 0 {
		return ""
	}
	return fmt.Sprintf("\n%s%s%s\n", appName, strings.Repeat(" ", spaces), status)
}

func buildFooter(width int) string {
	footerText := "---[ text input ]---"
	totalSpaces := width - len(footerText)
	if totalSpaces <= 0 {
		return ""
	}
	side := totalSpaces / 2
	return fmt.Sprintf("%s%s%s", strings.Repeat(" ", side), footerText, strings.Repeat(" ", side))
}

func buildAuthView(m Model) string {
	welcomeMessage := "ChatTUI — Login\n"
	usernameField := fmt.Sprintf("\nUsername:\n%v", m.UsernameInput.View())
	passwordField := fmt.Sprintf("\nPassword:\n%v", m.PasswordInput.View())
	errorMessage := fmt.Sprintf("\nError authenticating: %v", m.ErrorMessage)
	directionMessage := "\n Press Enter to login \n"

	finalString := welcomeMessage + usernameField + passwordField
	if m.ErrorMessage != "" {
		finalString = finalString + errorMessage + directionMessage
	} else {
		finalString += directionMessage
	}
	return finalString

}

func (m Model) View() tea.View {
	var currentView tea.View
	if m.CurrentScreen != ScreenAuth {
		currentView = tea.NewView(
			buildHeader(m.Viewport.Width()) +
				m.Viewport.View() + "\n" +
				buildFooter(m.Viewport.Width()),
		)
	} else {
		currentView = tea.NewView(buildAuthView(m))
	}
	return currentView
}
