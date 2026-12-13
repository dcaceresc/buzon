package tui

import (
	"context"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

type chatActivityKey struct{ account, space string }

type ChatActivity struct {
	newest      map[chatActivityKey]time.Time
	read        map[chatActivityKey]time.Time
	openThreads map[chatActivityKey][]chatConversationRow
}

func (a *ChatActivity) Add(notices []googlechat.Notification) {
	if a.newest == nil {
		a.newest = make(map[chatActivityKey]time.Time)
	}
	for _, notice := range notices {
		key := chatActivityKey{notice.AccountID, notice.Space}
		if notice.Created.After(a.newest[key]) {
			a.newest[key] = notice.Created
		}
	}
}

func (m *GoogleChat) SetActivity(activity *ChatActivity) {
	m.activity = activity
	if activity != nil {
		if activity.openThreads == nil {
			activity.openThreads = make(map[chatActivityKey][]chatConversationRow)
		}
		m.openThreads = activity.openThreads
	}
}

func (m *GoogleChat) activityKey(space string) chatActivityKey {
	if m.service != nil {
		return chatActivityKey{m.service.Account().ID, space}
	}
	return chatActivityKey{space: space}
}

func (m *GoogleChat) unread(space string) bool {
	key := m.activityKey(space)
	return m.activity != nil && m.activity.newest[key].After(m.activity.read[key])
}

func (m *GoogleChat) selectedSpaceName() string {
	if rows := m.conversationRows(); m.selected >= 0 && m.selected < len(rows) {
		return rows[m.selected].space.Name
	}
	return ""
}

func (m *GoogleChat) restoreSpaceSelection(name string) {
	rows := m.conversationRows()
	index := slices.IndexFunc(rows, func(row chatConversationRow) bool { return row.key() == name })
	if index < 0 && m.room != nil && m.thread != "" && name == m.thread {
		index = slices.IndexFunc(rows, func(row chatConversationRow) bool { return row.key() == m.room.Name })
	}
	m.selected = max(0, index)
}

func (m *GoogleChat) lastActivity(space googlechat.Space) time.Time {
	if m.activity != nil {
		if incoming := m.activity.newest[m.activityKey(space.Name)]; incoming.After(space.LastActiveTime) {
			return incoming
		}
	}
	return space.LastActiveTime
}

func (m *GoogleChat) sortSpaces() {
	slices.SortStableFunc(m.spaces.Items, func(a, b googlechat.Space) int {
		return m.lastActivity(b).Compare(m.lastActivity(a))
	})
}

func mergeChatSpaces(existing, incoming []googlechat.Space) []googlechat.Space {
	spaces := slices.Clone(existing)
	indexes := make(map[string]int, len(spaces)+len(incoming))
	for i, space := range spaces {
		indexes[space.Name] = i
	}
	for _, space := range incoming {
		if index, ok := indexes[space.Name]; ok {
			spaces[index] = space
		} else {
			indexes[space.Name] = len(spaces)
			spaces = append(spaces, space)
		}
	}
	return spaces
}

func (m *GoogleChat) ApplyActivity(notices []googlechat.Notification) tea.Cmd {
	selected := m.selectedConversationName()
	if m.activity != nil {
		m.activity.Add(notices)
	}
	m.sortSpaces()
	m.restoreSpaceSelection(selected)
	m.readVisibleHistory()
	return m.loadUnreadSpaces()
}

func (m *GoogleChat) toggleUnread() tea.Cmd {
	selected := m.selectedConversationName()
	m.unreadOnly = !m.unreadOnly
	m.restoreSpaceSelection(selected)
	m.focusCompose(chatConversationList)
	return m.loadUnreadSpaces()
}

func (m *GoogleChat) loadUnreadSpaces() tea.Cmd {
	if !m.unreadOnly || m.activity == nil || m.service == nil || !m.service.Connected() {
		return nil
	}
	service, ctx := m.service, m.ctx
	var missing []string
	for key := range m.activity.newest {
		if key.account == service.Account().ID && m.unread(key.space) &&
			!slices.ContainsFunc(m.spaces.Items, func(space googlechat.Space) bool { return space.Name == key.space }) {
			missing = append(missing, key.space)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		var spaces []googlechat.Space
		for _, name := range missing {
			if ctx.Err() != nil {
				break
			}
			if space, err := service.Space(ctx, name); err == nil {
				spaces = append(spaces, space)
			}
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if m.service == service {
				selected := m.selectedConversationName()
				m.spaces.Items = mergeChatSpaces(m.spaces.Items, spaces)
				m.sortSpaces()
				m.restoreSpaceSelection(selected)
			}
			return nil
		}}
	}
}

func (m *GoogleChat) readVisibleHistory() {
	if m.actionBusy || m.activity == nil || m.room == nil || m.loading || m.err != nil || m.composeFocus != chatHistoryFocus {
		return
	}
	selected := m.selectedConversationName()
	key := m.activityKey(m.room.Name)
	read := m.activity.read[key]
	if m.thread != "" && m.service != nil {
		read = m.readSync.confirmed[chatReadTarget{m.service.Account().ID, m.room.Name, m.thread}]
	}
	top := m.body.YOffset()
	bottom := top + m.body.Height()
	visible := make(map[string]bool)
	for _, item := range m.historyItems {
		if item.first >= bottom {
			break
		}
		if item.end <= top || item.key.message == "" {
			continue
		}
		visible[item.key.message] = true
	}
	var latest time.Time
	for _, msg := range m.messages.Items {
		if visible[msg.Name] && msg.CreateTime.After(read) && (m.readLimit.IsZero() || !msg.CreateTime.After(m.readLimit)) {
			read = msg.CreateTime
			latest = read
		}
	}
	if m.activity.read == nil {
		m.activity.read = make(map[chatActivityKey]time.Time)
	}
	if m.thread == "" {
		m.activity.read[key] = read
	}
	m.enqueueChatRead(latest)
	m.restoreSpaceSelection(selected)
}
