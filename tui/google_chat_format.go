package tui

import (
	"regexp"
	"strings"

	"charm.land/lipgloss/v2"
)

var chatInlineMarkup = regexp.MustCompile("`[^`\\n]+`|\\*[^*\\n]+\\*|_[^_\\n]+_|~[^~\\n]+~")

func formatChatLine(line string) string {
	return chatInlineMarkup.ReplaceAllStringFunc(line, func(span string) string {
		style := lipgloss.NewStyle()
		switch span[0] {
		case '*':
			style = style.Bold(true)
		case '_':
			style = style.Italic(true)
		case '~':
			style = style.Strikethrough(true)
		default:
			style = inboxStyles.muted
		}
		return style.Render(strings.TrimSuffix(span[1:], span[:1]))
	})
}
