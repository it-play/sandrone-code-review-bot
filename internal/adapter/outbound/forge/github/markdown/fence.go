package markdown

import (
	"strings"

	"github.com/it-play/sandrone-code-review-bot/internal/core/redaction"
)

func fenceFor(content string) string {
	longest := 0
	current := 0
	for _, symbol := range content {
		if symbol == '`' {
			current++
			if current > longest {
				longest = current
			}
			continue
		}
		current = 0
	}
	if longest < 3 {
		return "```"
	}
	return strings.Repeat("`", longest+1)
}

func normalizeSuggestion(content string) string {
	if strings.Contains(content, redaction.Marker) {
		return ""
	}
	trimmed := strings.TrimLeft(content, "\r\n")
	return strings.TrimRight(trimmed, " \t\r\n")
}
