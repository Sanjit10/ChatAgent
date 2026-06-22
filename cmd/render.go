package cmd

import (
	"fmt"
	"strings"
	"unicode"
)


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

func renderMessage(messages []Message) string {
	var sb strings.Builder
	for _, message := range messages {
		fmt.Fprintf(&sb, "%-3s  %s\n", initials(message.UserName), message.Text)
	}
	return sb.String()
}
