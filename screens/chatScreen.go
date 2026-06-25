package screens

import (
	"fmt"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/Sanjit10/ChatTUI/domain"
)

type chatScreen struct {
	Messages []domain.Message
	Viewport viewport.Model
}

func chatViewportHeight(windowHeight int) int {
	height := windowHeight - 2
	if height < 0 {
		return 0
	}

	return height
}

func (screen *chatScreen) setViewportSize(width, height int) {
	screen.Viewport.SetWidth(width)
	screen.Viewport.SetHeight(chatViewportHeight(height))
	screen.Viewport.SetContent(renderMessage(screen.Messages))
}

func (screen *chatScreen) resizeViewport(windowSize tea.WindowSizeMsg) {
	screen.setViewportSize(windowSize.Width, windowSize.Height)
}

func isQuitKey(keyPress tea.KeyPressMsg) bool {
	switch keyPress.String() {
	case "ctrl+c", "q":
		return true
	default:
		return false
	}
}

func (screen chatScreen) updateViewport(msg tea.Msg) (ScreenState, tea.Cmd) {
	var cmd tea.Cmd
	screen.Viewport, cmd = screen.Viewport.Update(msg)
	return screen, cmd
}

func initials(name string) string {
	words := strings.Fields(name)
	var sb strings.Builder
	for i, w := range words {
		if i >= 3 {
			break
		}
		for _, r := range w {
			sb.WriteRune(unicode.ToUpper(r))
			break
		}
	}
	return sb.String()
}

func renderMessage(messages []domain.Message) string {
	var sb strings.Builder
	for _, message := range messages {
		fmt.Fprintf(&sb, "%-3s  %s\n", initials(message.UserName), message.Text)
	}
	return sb.String()
}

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

func (screen chatScreen) Update(msg tea.Msg) (ScreenState, tea.Cmd) {
	if windowSize, ok := msg.(tea.WindowSizeMsg); ok {
		screen.resizeViewport(windowSize)
	}

	keyPress, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return screen.updateViewport(msg)
	}

	if isQuitKey(keyPress) {
		return screen, tea.Quit
	}

	return screen.updateViewport(msg)
}

func (screen chatScreen) View() string {
	return buildHeader(screen.Viewport.Width()) +
		screen.Viewport.View() + "\n" +
		buildFooter(screen.Viewport.Width())
}

func (screen chatScreen) Init() tea.Cmd {
	return nil
}

func NewChatScreen(messages []domain.Message, width, height int) ScreenState {
	chatViewport := viewport.New()
	screen := chatScreen{
		Messages: messages,
		Viewport: chatViewport,
	}
	screen.setViewportSize(width, height)
	return screen
}
