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

func (m Model) View() tea.View {
	return tea.NewView(
		buildHeader(m.Viewport.Width()) +
			m.Viewport.View() + "\n" +
			buildFooter(m.Viewport.Width()),
	)
}
