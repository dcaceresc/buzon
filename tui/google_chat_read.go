package tui

import (
	"context"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

type chatReadTarget struct {
	account, space, thread string
}

type chatReadSync struct {
	pending   map[chatReadTarget]time.Time
	confirmed map[chatReadTarget]time.Time
	busy      bool
	polling   bool
	revision  uint64
}

func (m *GoogleChat) enqueueChatRead(at time.Time) {
	if m.service == nil || !m.service.CanSyncReadState() || m.room == nil || at.IsZero() {
		return
	}
	key := chatReadTarget{m.service.Account().ID, m.room.Name, m.thread}
	if at.After(m.readSync.confirmed[key]) && at.After(m.readSync.pending[key]) {
		if m.readSync.pending == nil {
			m.readSync.pending = make(map[chatReadTarget]time.Time)
		}
		m.readSync.pending[key] = at
	}
}

func (m *GoogleChat) SyncChatRead() tea.Cmd {
	if m.actionBusy || m.readSync.busy || m.service == nil || !m.service.CanSyncReadState() {
		return nil
	}
	service := m.service
	for key, at := range m.readSync.pending {
		if key.account != service.Account().ID {
			continue
		}
		delete(m.readSync.pending, key)
		if !at.After(m.readSync.confirmed[key]) {
			continue
		}
		m.readSync.busy = true
		return func() tea.Msg {
			ctx, cancel := context.WithTimeout(m.ctx, 10*time.Second)
			defer cancel()
			state, err := service.ReadState(ctx, key.space, key.thread)
			if err == nil && at.After(state.LastReadTime) {
				err = service.SetReadState(ctx, key.space, key.thread, at)
			}
			return GoogleChatResult{view: m, apply: func() tea.Cmd {
				m.readSync.busy = false
				if err == nil {
					if state.LastReadTime.After(at) {
						at = state.LastReadTime
					}
					m.rememberChatRead(key, at)
				}
				return nil
			}}
		}
	}
	return nil
}

func (m *GoogleChat) rememberChatRead(key chatReadTarget, at time.Time) {
	m.readSync.revision++
	if m.readSync.confirmed == nil {
		m.readSync.confirmed = make(map[chatReadTarget]time.Time)
	}
	m.readSync.confirmed[key] = at
	if m.activity != nil && key.thread == "" {
		if m.activity.read == nil {
			m.activity.read = make(map[chatActivityKey]time.Time)
		}
		m.activity.read[chatActivityKey{key.account, key.space}] = at
	}
}

func (m *GoogleChat) markChatUnread() tea.Cmd {
	if m.room == nil || m.readSync.busy {
		return nil
	}
	message, ok := m.selectedChatMessage()
	if !ok || message.CreateTime.IsZero() {
		return nil
	}
	key := chatReadTarget{m.service.Account().ID, m.room.Name, m.thread}
	delete(m.readSync.pending, key)
	at := message.CreateTime.Add(-time.Millisecond)
	return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
		err := s.SetReadState(ctx, key.space, key.thread, at)
		return func() tea.Cmd {
			delete(m.readSync.pending, key)
			m.rememberChatRead(key, at)
			if m.activity != nil && key.thread == "" && message.CreateTime.After(m.activity.newest[chatActivityKey{key.account, key.space}]) {
				m.activity.Add([]googlechat.Notification{{AccountID: key.account, Space: key.space, Created: message.CreateTime}})
			}
			m.leaveEditor()
			m.focusCompose(chatConversationList)
			return nil
		}, err
	})
}

// PollChatRead picks up reading done from another client while the user is idle.
func (m *GoogleChat) PollChatRead() tea.Cmd {
	if m.readSync.polling || m.service == nil || !m.service.CanSyncReadState() {
		return nil
	}
	m.readSync.polling = true
	return tea.Tick(25*time.Second, func(time.Time) tea.Msg {
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.readSync.polling = false
			if m.service == nil || !m.service.CanSyncReadState() || m.actionBusy || m.readSync.busy {
				return nil
			}
			return m.refreshRemoteRead()
		}}
	})
}

func (m *GoogleChat) refreshRemoteRead() tea.Cmd {
	service := m.service
	account := service.Account().ID
	revision := m.readSync.revision
	targets := make(map[chatReadTarget]struct{})
	if m.room != nil {
		targets[chatReadTarget{account, m.room.Name, ""}] = struct{}{}
		if m.thread != "" {
			targets[chatReadTarget{account, m.room.Name, m.thread}] = struct{}{}
		}
	}
	spaces := m.spaces.Items
	selected := m.selectedSpaceName()
	at := slices.IndexFunc(spaces, func(space googlechat.Space) bool { return space.Name == selected })
	start := max(0, at-10)
	for _, space := range spaces[start:min(len(spaces), start+20)] {
		targets[chatReadTarget{account, space.Name, ""}] = struct{}{}
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(m.ctx, 5*time.Second)
		defer cancel()
		states := make(map[chatReadTarget]time.Time, len(targets))
		for key := range targets {
			if ctx.Err() != nil {
				break
			}
			if state, err := service.ReadState(ctx, key.space, key.thread); err == nil {
				states[key] = state.LastReadTime
			}
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if m.service != service || m.readSync.revision != revision || m.readSync.busy || m.actionBusy {
				return nil
			}
			selected := m.selectedConversationName()
			for key, at := range states {
				if _, pending := m.readSync.pending[key]; !pending {
					m.rememberChatRead(key, at)
				}
			}
			m.restoreSpaceSelection(selected)
			return nil
		}}
	}
}
