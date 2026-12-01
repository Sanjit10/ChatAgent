package screens

import (
	"fmt"
	"strings"
	"unicode"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/Sanjit10/ChatAgent/clients/tui/domain"
)

type chatScreen struct {
	UserName         string
	Messages         []domain.Message
	Viewport         viewport.Model
	UserMessageInput textinput.Model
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

func (screen chatScreen) updateFocusedInput(msg tea.Msg) (chatScreen, tea.Cmd) {
	var cmd tea.Cmd
	screen.UserMessageInput, cmd = screen.UserMessageInput.Update(msg)
	return screen, cmd
}

func sendMessage(message domain.Message) tea.Cmd {
	return nil
}

func (screen chatScreen) submitMessage() (ScreenState, tea.Cmd) {
	messageText := strings.TrimSpace(screen.UserMessageInput.Value())
	if messageText == "" {
		return screen, nil
	}

	message := domain.Message{
		UserName: screen.UserName,
		Text:     messageText,
	}

	screen.Messages = append(screen.Messages, message)
	screen.Viewport.SetContent(renderMessage(screen.Messages))
	screen.Viewport.GotoBottom()
	screen.UserMessageInput.Reset()

	return screen, sendMessage(message)
}

func (screen chatScreen) BuildFooter() string {
	footerText := "Message >>"
	return fmt.Sprintf("%s%s", footerText, screen.UserMessageInput.View())
}

func (screen chatScreen) Update(msg tea.Msg) (ScreenState, tea.Cmd) {
	if windowSize, ok := msg.(tea.WindowSizeMsg); ok {
		screen.resizeViewport(windowSize)
	}

	keyPress, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return screen.updateViewport(msg)
	}

	if keyPress.String() == "ctrl+c" {
		return screen, tea.Quit
	}

	switch keyPress.Code {
	case tea.KeyEnter:
		return screen.submitMessage()
	case tea.KeyUp, tea.KeyDown, tea.KeyPgUp, tea.KeyPgDown:
		return screen.updateViewport(msg)
	default:
		return screen.updateFocusedInput(msg)
	}
}

func (screen chatScreen) View() string {
	return buildHeader(screen.Viewport.Width()) +
		screen.Viewport.View() + "\n" +
		screen.BuildFooter()
}

func (screen chatScreen) Init() tea.Cmd {
	return nil
}

func NewChatScreen(messages []domain.Message, userName string, width, height int) ScreenState {
	chatViewport := viewport.New()
	userMessageTextInput := textinput.New()
	_ = userMessageTextInput.Focus()
	screen := chatScreen{
		UserName:         userName,
		Messages:         messages,
		Viewport:         chatViewport,
		UserMessageInput: userMessageTextInput,
	}
	screen.setViewportSize(width, height)
	screen.Viewport.GotoBottom()
	return screen
}
