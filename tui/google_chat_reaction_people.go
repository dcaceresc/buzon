package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/config"
)

type chatReactionHit struct {
	left, right int
	message     string
	emoji       googlechat.ReactionEmoji
}

func reactionEmojiLabel(emoji googlechat.ReactionEmoji) string {
	if label := chatText(emoji.Unicode, false); label != "" {
		return label
	}
	return chatText(emoji.CustomEmoji.EmojiName, false)
}

func (m *GoogleChat) appendChatReactions(lines []string, message googlechat.Message, width, bubbleWidth int, own bool) []string {
	const separator = " · "
	separatorWidth := ansi.StringWidth(separator)
	var line string
	var used int
	var hits []chatReactionHit
	flush := func() {
		if own {
			for i := range hits {
				hits[i].left += width - used
				hits[i].right += width - used
			}
		}
		if len(hits) > 0 {
			m.reactionHits[len(lines)] = hits
		}
		lines = append(lines, alignChatLine(line, width, own))
		line, used, hits = "", 0, nil
	}
	for _, reaction := range message.Reactions {
		label := reactionEmojiLabel(reaction.Emoji)
		if label == "" || reaction.ReactionCount <= 0 {
			continue
		}
		token := ansi.Truncate(fmt.Sprintf("%s %d", label, reaction.ReactionCount), bubbleWidth, "…")
		cells := ansi.StringWidth(token)
		if used > 0 && used+separatorWidth+cells > bubbleWidth {
			flush()
		}
		if used > 0 {
			line += separator
			used += separatorWidth
		}
		if message.Name == "" {
			line += token
		} else {
			line += inboxStyles.accent.Underline(true).Render(token)
			hits = append(hits, chatReactionHit{used, used + cells, message.Name, reaction.Emoji})
		}
		used += cells
	}
	if used > 0 {
		flush()
	}
	return lines
}

func (m *GoogleChat) historyReactionAt(x, row int) (chatReactionHit, bool) {
	left, _, _, _ := m.historyBodyRect()
	for _, hit := range m.reactionHits[row] {
		if x >= left+hit.left && x < left+hit.right {
			return hit, true
		}
	}
	return chatReactionHit{}, false
}

func (m *GoogleChat) selectedReactionHits() []chatReactionHit {
	if m.composeFocus != chatHistoryFocus {
		return nil
	}
	item, ok := m.selectedHistoryItem()
	if !ok {
		return nil
	}
	var hits []chatReactionHit
	for row := item.first; row < item.end; row++ {
		hits = append(hits, m.reactionHits[row]...)
	}
	return hits
}

func (m *GoogleChat) showSelectedReactionPeople() tea.Cmd {
	hits := m.selectedReactionHits()
	switch len(hits) {
	case 0:
		return nil
	case 1:
		return m.openReactionPeople(hits[0])
	}
	commands := make([]PaletteCommand, 0, len(hits))
	for _, hit := range hits {
		commands = append(commands, PaletteCommand{
			Title: reactionEmojiLabel(hit.emoji),
			Action: func() tea.Msg {
				return GoogleChatResult{view: m, apply: func() tea.Cmd { return m.openReactionPeople(hit) }}
			},
		})
	}
	return func() tea.Msg { return ChatPaletteMsg{View: m, Commands: commands} }
}

type chatReactionPeople struct {
	emoji  string
	status string
	names  []string
	offset int
	cancel context.CancelFunc
}

var fetchChatReactionUsers = (*googlechat.Service).ReactionUsers

func (m *GoogleChat) openReactionPeople(hit chatReactionHit) tea.Cmd {
	if m.service == nil || m.room == nil {
		return nil
	}
	m.closeReactionPeople()
	service, room := m.service, m.room.Name
	ctx, cancel := context.WithTimeout(m.ctx, 20*time.Second)
	dialog := &chatReactionPeople{
		emoji: reactionEmojiLabel(hit.emoji), status: t("google_chat.loading"), cancel: cancel,
	}
	m.reactionPeople = dialog
	return func() tea.Msg {
		defer cancel()
		users, err := fetchChatReactionUsers(service, ctx, room, hit.message, hit.emoji)
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if m.reactionPeople != dialog || m.room == nil || m.room.Name != room {
				return nil
			}
			switch {
			case err != nil:
				dialog.status = chatErrorDiagnostic(err) + t("google_chat.reaction_people_failed")
			case len(users) == 0:
				dialog.status = t("google_chat.reaction_people_empty")
			default:
				dialog.status = ""
				dialog.names = m.reactorNames(users)
			}
			return nil
		}}
	}
}

func (m *GoogleChat) reactorNames(users []googlechat.User) []string {
	known := make(map[string]string)
	for _, message := range m.messages.Items {
		if label := chatUserLabel(message.Sender); message.Sender.Name != "" && label != "" {
			known[message.Sender.Name] = label
		}
	}
	if peer := m.room.Peer; peer.Name != "" {
		if label := chatUserLabel(peer); label != "" {
			known[peer.Name] = label
		}
	}
	names := make([]string, 0, len(users))
	for _, user := range users {
		name := chatUserLabel(user)
		if user.Name != "" && user.Name == m.self {
			name = t("google_chat.you")
		}
		if name == "" {
			name = known[user.Name]
		}
		if name == "" {
			name = chatText(user.Name, false)
		}
		if name == "" {
			name = t("google_chat.unknown_contact")
		}
		names = append(names, name)
	}
	slices.SortFunc(names, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return names
}

func (m *GoogleChat) closeReactionPeople() {
	if dialog := m.reactionPeople; dialog != nil {
		dialog.cancel()
		m.reactionPeople = nil
	}
}

func (m *GoogleChat) reactionPeoplePanel() Panel {
	return Panel{
		Title: m.reactionPeople.emoji + " · " + t("google_chat.reaction_people"),
		Width: m.width, Height: m.height, PadX: 1, Focused: true,
	}
}

func (m *GoogleChat) handleReactionPeople(msg tea.Msg) {
	dialog := m.reactionPeople
	panel := m.reactionPeoplePanel()
	x, y, width, rows := panel.Inner()
	visible := max(1, rows-1)
	delta := 0
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			m.closeReactionPeople()
		case "up", config.Keybinds.Global.NavUp:
			delta = -1
		case "down", config.Keybinds.Global.NavDown:
			delta = 1
		case "pgup":
			delta = -visible
		case "pgdown":
			delta = visible
		}
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			delta = -inboxWheelRows
		case tea.MouseWheelDown:
			delta = inboxWheelRows
		}
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft && rows > 1 && msg.Y == y+rows-1 {
			_, hits := renderHints(hintsFromEntries(reactionPeopleHints()), width, -1)
			if hintAt(hits, msg.X-x) >= 0 {
				m.closeReactionPeople()
			}
		}
	}
	dialog.offset = max(0, min(dialog.offset+delta, len(dialog.names)-visible))
}

func reactionPeopleHints() []helpEntry {
	return []helpEntry{helpItem("", cancelKey(), t("google_chat.back"))}
}

func (m *GoogleChat) renderReactionPeople() tea.View {
	dialog := m.reactionPeople
	panel := m.reactionPeoplePanel()
	_, _, width, rows := panel.Inner()
	visible := max(1, rows-1)
	start := min(dialog.offset, max(0, len(dialog.names)-visible))
	if dialog.status != "" {
		panel.Lines = []string{dialog.status}
	} else {
		panel.Lines = slices.Clone(dialog.names[start:min(len(dialog.names), start+visible)])
		if len(dialog.names) > visible {
			panel.Info = fmt.Sprintf("%d–%d / %d", start+1, start+len(panel.Lines), len(dialog.names))
		}
	}
	if rows > 1 {
		footer, _ := renderHints(hintsFromEntries(reactionPeopleHints()), width, -1)
		panel.Lines = append(panel.Lines, make([]string, rows-1-len(panel.Lines))...)
		panel.Lines = append(panel.Lines, footer)
	}
	return tea.NewView(panel.Render())
}
