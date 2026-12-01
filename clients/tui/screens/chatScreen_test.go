package screens

import (
	"fmt"
	"testing"

	"github.com/Sanjit10/ChatAgent/clients/tui/domain"
)

func TestNewChatScreenStartsAtBottom(t *testing.T) {
	var messages []domain.Message
	for i := range 20 {
		messages = append(messages, domain.Message{
			UserName: "user",
			Text:     fmt.Sprintf("message %d", i),
		})
	}

	screenState := NewChatScreen(messages, "user", 80, 6)
	screen, ok := screenState.(chatScreen)
	if !ok {
		t.Fatalf("expected chatScreen, got %T", screenState)
	}

	if !screen.Viewport.AtBottom() {
		t.Fatal("expected new chat screen viewport to start at bottom")
	}
}
