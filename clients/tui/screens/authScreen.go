package screens

import (
	"fmt"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/Sanjit10/ChatAgent/clients/tui/auth"
)

type authScreen struct {
	UsernameInput textinput.Model
	PasswordInput textinput.Model
	ErrorMessage  string
	Authenticator auth.Authenticator
}
type AuthSuccessMsg struct {
	Username string
}

func (screen authScreen) toggleFocusedInput() (ScreenState, tea.Cmd) {
	if screen.UsernameInput.Focused() {
		screen.UsernameInput.Blur()
		return screen, screen.PasswordInput.Focus()
	}

	screen.PasswordInput.Blur()
	return screen, screen.UsernameInput.Focus()
}

func (screen authScreen) authenticate() (ScreenState, tea.Cmd) {
	err := screen.Authenticator.Authenticate(screen.UsernameInput.Value(), screen.PasswordInput.Value())
	if err != nil {
		screen.ErrorMessage = err.Error()
		return screen, nil
	}

	screen.ErrorMessage = ""
	return screen, func() tea.Msg {
		return AuthSuccessMsg{Username: screen.UsernameInput.Value()}
	}
}

func (screen authScreen) updateFocusedInput(msg tea.Msg) (ScreenState, tea.Cmd) {
	if screen.UsernameInput.Focused() {
		var cmd tea.Cmd
		screen.UsernameInput, cmd = screen.UsernameInput.Update(msg)
		return screen, cmd
	}

	if screen.PasswordInput.Focused() {
		var cmd tea.Cmd
		screen.PasswordInput, cmd = screen.PasswordInput.Update(msg)
		return screen, cmd
	}

	return screen, nil
}

func (screen authScreen) Update(msg tea.Msg) (ScreenState, tea.Cmd) {
	keyPress, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return screen.updateFocusedInput(msg)
	}

	switch keyPress.String() {
	case "ctrl+c":
		return screen, tea.Quit
	case "tab":
		return screen.toggleFocusedInput()
	case "enter":
		return screen.authenticate()
	default:
		return screen.updateFocusedInput(msg)
	}
}

func (screen authScreen) View() string {
	welcomeMessage := "ChatTUI - Login\n"
	usernameField := fmt.Sprintf("\nUsername:\n%v", screen.UsernameInput.View())
	passwordField := fmt.Sprintf("\nPassword:\n%v", screen.PasswordInput.View())
	directionMessage := "\n Press Enter to login \n"

	if screen.ErrorMessage == "" {
		return welcomeMessage + usernameField + passwordField + directionMessage
	}

	errorMessage := fmt.Sprintf("\nError authenticating: %v", screen.ErrorMessage)
	return welcomeMessage + usernameField + passwordField + errorMessage + directionMessage
}

func (screen authScreen) Init() tea.Cmd {
	return screen.UsernameInput.Focus()
}

func NewAuthScreen(authenticator auth.Authenticator) ScreenState {
	passwordTextInput := textinput.New()
	passwordTextInput.EchoMode = textinput.EchoPassword

	usernameTextInput := textinput.New()
	_ = usernameTextInput.Focus()

	screen := authScreen{
		Authenticator: authenticator,
		UsernameInput: usernameTextInput,
		PasswordInput: passwordTextInput,
	}
	return screen
}
