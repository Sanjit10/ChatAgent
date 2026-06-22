package cmd

import (
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

type Model struct {
	Messages []Message
	Viewport viewport.Model
}

func InitModel( store ChatStore) (Model, error) {
	chat, err := store.LoadMessages()
	if err != nil {
		return Model{}, err		
	}

	model := Model{
		Messages: chat,
		Viewport: viewport.New(),
	}
	return model, nil
}

func (m Model) Init () tea.Cmd {
	return nil
}