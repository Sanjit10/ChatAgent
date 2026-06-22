package cmd

import (
	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

type Screen int

const (
	ScreenAuth Screen = iota
	ScreenChat
)

type Model struct {
	Messages      []Message
	Viewport      viewport.Model
	Authenticator Authenticator
	CurrentScreen Screen
	UsernameInput textinput.Model
	PasswordInput textinput.Model
	ErrorMessage  string
}

func InitModel(store ChatStore) (Model, error) {
	chat, err := store.LoadMessages()
	if err != nil {
		return Model{}, err
	}
	passwordTextInput := textinput.New()
	passwordTextInput.EchoMode = textinput.EchoPassword

	model := Model{
		Messages:      chat,
		Viewport:      viewport.New(),
		Authenticator: HardCodedAuth{},
		CurrentScreen: ScreenAuth,
		UsernameInput: textinput.New(),
		PasswordInput: passwordTextInput,
	}
	_ = model.UsernameInput.Focus()
	return model, nil
}

func (m Model) Init() tea.Cmd {
	cmd := m.UsernameInput.Focus()
	return cmd
}
