package cmd

import (
	"encoding/json"
	"os"
)

type ChatStore interface {
	LoadMessages() ([]Message, error)
}

type JsonStore struct {
	Path string
}

func (js JsonStore) LoadMessages() ([]Message, error) {
	bytes, err := os.ReadFile(js.Path)
	if err != nil {
		return []Message{}, err
	}
	var value []Message
	if err = json.Unmarshal(bytes, &value); err != nil {
		return []Message{}, err
	}
	return value, nil
}
