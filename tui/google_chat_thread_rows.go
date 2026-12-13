package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

const chatThreadIcon = "↳"

type chatConversationRow struct {
	space  googlechat.Space
	thread string
	title  string
}

func (row chatConversationRow) key() string {
	if row.thread != "" {
		return row.thread
	}
	return row.space.Name
}

func (m *GoogleChat) conversationRows() []chatConversationRow {
	var rows []chatConversationRow
	query := strings.ToLower(m.filter.Value())
	for _, space := range m.spaces.Items {
		if m.unreadOnly && !m.unread(space.Name) {
			continue
		}
		parentMatches := query == "" || strings.Contains(strings.ToLower(m.spaceLabel(space)), query)
		if parentMatches {
			rows = append(rows, chatConversationRow{space: space})
		}
		for _, thread := range m.openThreads[m.activityKey(space.Name)] {
			if parentMatches || strings.Contains(strings.ToLower(thread.title), query) {
				rows = append(rows, chatConversationRow{space: space, thread: thread.thread, title: thread.title})
			}
		}
	}
	return rows
}

func (m *GoogleChat) selectedConversationName() string {
	rows := m.conversationRows()
	if m.selected < len(rows) && m.selected >= 0 {
		return rows[m.selected].key()
	}
	return ""
}

func (m *GoogleChat) rememberOpenThread(thread string, messages []googlechat.Message) {
	if thread == "" || m.room == nil {
		return
	}
	key := m.activityKey(m.room.Name)
	rows := m.openThreads[key]
	index := slices.IndexFunc(rows, func(row chatConversationRow) bool { return row.thread == thread })
	title := t("google_chat.thread_label")
	if index >= 0 {
		title = rows[index].title
	}
	for _, msg := range messages {
		if msg.Thread.Name == thread && !msg.ThreadedReply && msg.DeleteTime.IsZero() {
			if excerpt := chatText(msg.Text, false); excerpt != "" {
				title = excerpt
			}
			break
		}
	}
	if index >= 0 {
		rows[index].title = title
		return
	}
	if m.openThreads == nil {
		m.openThreads = make(map[chatActivityKey][]chatConversationRow)
	}
	m.openThreads[key] = append(rows, chatConversationRow{thread: thread, title: title})
}

func (m *GoogleChat) openConversationRow(row chatConversationRow) tea.Cmd {
	if row.thread == "" {
		return m.openRoom(row.space)
	}
	if m.room != nil && m.room.Name == row.space.Name {
		if m.thread == row.thread {
			m.focusCompose(chatHistoryFocus)
			return nil
		}
		return m.changeThread(row.thread)
	}
	m.setOpenSpace(row.space)
	m.thread = row.thread
	m.prepareChatDraft()
	return m.fetchThreadPage("", true)
}
