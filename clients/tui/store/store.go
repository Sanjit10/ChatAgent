package store

import (
	"encoding/json"
	"os"

	"github.com/Sanjit10/ChatAgent/clients/tui/domain"
)

type ChatStore interface {
	LoadMessages() ([]domain.Message, error)
}

type JsonStore struct {
	Path string
}

func (js JsonStore) LoadMessages() ([]domain.Message, error) {
	bytes, err := os.ReadFile(js.Path)
	if err != nil {
		return []domain.Message{}, err
	}
	var value []domain.Message
	if err = json.Unmarshal(bytes, &value); err != nil {
		return []domain.Message{}, err
	}
	return value, nil
}
