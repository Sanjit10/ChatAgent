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

func (screen *chatScreen) resizeViewport(windowSize tea.WindowSizeMsg) {

	screen.Viewport.SetWidth(windowSize.Width)
	screen.Viewport.SetHeight(chatViewportHeight(windowSize.Height))
	screen.Viewport.SetContent(renderMessage(screen.Messages))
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

func (screen chatScreen) View() string
func (screen chatScreen) Init() tea.Cmd {return nil} 

func NewChatScreen(messages []domain.Message) ScreenState {
	return chatScreen{
		Messages: messages,
	}
}