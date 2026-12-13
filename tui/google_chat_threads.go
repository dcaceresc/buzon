package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/google/uuid"
)

func (m *GoogleChat) draftSlot(room string) string {
	if m.thread != "" && m.room != nil && m.room.Name == room {
		return m.thread
	}
	return room
}

func (m *GoogleChat) canOpenThread(message googlechat.Message) bool {
	return m.room != nil && m.thread == "" && message.Thread.Name != "" && m.room.SpaceThreadingState != "UNTHREADED_MESSAGES"
}

func quoteLabel(quote *googlechat.Quote, source googlechat.Message) string {
	label := t("google_chat.quoted_message")
	if quote.Type == "FORWARD" {
		label = t("google_chat.forwarded_message")
	}
	var author, excerpt string
	if quote.Snapshot != nil {
		author, excerpt = chatText(quote.Snapshot.Sender, false), chatText(quote.Snapshot.Text, false)
	}
	if author == "" {
		author = chatText(source.Sender.DisplayName, false)
	}
	if excerpt == "" {
		excerpt = chatText(source.Text, false)
	}
	if author != "" {
		label += " · " + author
	}
	if excerpt != "" {
		label += " · " + excerpt
	}
	return "› " + label
}

func (m *GoogleChat) openThread(message googlechat.Message) tea.Cmd {
	if !m.canOpenThread(message) {
		return nil
	}
	return m.changeThread(message.Thread.Name)
}

func (m *GoogleChat) changeThread(thread string) tea.Cmd {
	m.leaveEditor()
	m.thread, m.threadNext, m.quote = thread, "", nil
	if thread != "" {
		m.rememberOpenThread(thread, m.messages.Items)
		m.restoreSpaceSelection(thread)
	} else {
		m.restoreSpaceSelection(m.room.Name)
	}
	m.historySelected = -1
	m.attachmentCursor = 0
	m.prepareChatDraft()
	m.focusCompose(chatHistoryFocus)
	m.renderMessages()
	if thread == "" {
		m.body.GotoBottom()
		m.focusHistory()
		return nil
	}
	return m.fetchThread("")
}

func (m *GoogleChat) fetchThread(page string) tea.Cmd {
	return m.fetchThreadPage(page, false)
}

func (m *GoogleChat) fetchThreadPage(page string, loadRoom bool) tea.Cmd {
	room, thread, service := m.room.Name, m.thread, m.service
	key := m.draftKey(room)
	restore := key.account != "" && !m.draftLoaded[key]
	m.loading, m.err = true, nil
	return func() tea.Msg {
		messages, err := service.ThreadMessages(m.ctx, room, thread, page)
		var state googlechat.ReadState
		if page == "" && err == nil && service.CanSyncReadState() {
			state, _ = service.ReadState(m.ctx, room, thread)
		}
		var main googlechat.Page[googlechat.Message]
		if loadRoom && err == nil {
			main, _ = service.Messages(m.ctx, room, "")
		}
		var draft loadedChatDraft
		if restore {
			draft = loadChatDraft(m.ctx, key)
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if m.service != service || m.room == nil || m.room.Name != room || m.thread != thread {
				return nil
			}
			m.loading = false
			if err != nil {
				m.actionStatus = chatErrorText(err)
				return nil
			}
			if restore {
				m.applyLoadedChatDraft(key, draft)
			}
			if !state.LastReadTime.IsZero() {
				m.rememberChatRead(chatReadTarget{service.Account().ID, room, thread}, state.LastReadTime)
			}
			if loadRoom {
				m.messages.Next = main.Next
				messages.Items = mergeChatMessages(main.Items, messages.Items)
			}
			m.rememberOpenThread(thread, messages.Items)
			m.threadNext = messages.Next
			m.applyMessages(messages.Items, page != "", page == "")
			m.focusHistory()
			return m.startWatch()
		}}
	}
}

func (m *GoogleChat) quoteMessage(message googlechat.Message) tea.Cmd {
	if message.ThreadedReply && m.thread == "" {
		return m.openThread(message)
	}
	stamp := message.LastUpdateTime
	if stamp.IsZero() {
		stamp = message.CreateTime
	}
	m.quote = &googlechat.Quote{Name: message.Name, LastUpdateTime: stamp}
	draft := m.drafts[m.draftSlot(m.room.Name)]
	draft.requestID = ""
	m.drafts[m.draftSlot(m.room.Name)] = draft
	m.focusCompose(chatEditor)
	return m.debounceChatDraft()
}

type chatForwardDestination struct{ account, space, message string }

func (m *GoogleChat) forwardMessage(message googlechat.Message) tea.Cmd {
	var options []PaletteCommand
	for _, space := range m.spaces.Items {
		if space.Name == m.room.Name {
			continue
		}
		m.choices(&options, m.spaceLabel(space), func() tea.Cmd {
			return m.confirmAction(t("google_chat.forward_message")+" · "+m.spaceTitle(space), func() tea.Cmd {
				key := chatForwardDestination{m.service.Account().ID, space.Name, message.Name}
				requestID := m.forwardRequests[key]
				if requestID == "" {
					requestID = uuid.NewString()
					if m.forwardRequests == nil {
						m.forwardRequests = make(map[chatForwardDestination]string)
					}
					m.forwardRequests[key] = requestID
				}
				return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
					fresh, err := s.GetMessage(ctx, googlechat.MessageSpace(message.Name), message.Name)
					if err != nil {
						return nil, err
					}
					stamp := fresh.LastUpdateTime
					if stamp.IsZero() {
						stamp = fresh.CreateTime
					}
					_, err = s.SendTo(ctx, space.Name, "", requestID, googlechat.MessageDestination{Quote: &googlechat.Quote{Name: fresh.Name, LastUpdateTime: stamp, Type: "FORWARD"}})
					return func() tea.Cmd { delete(m.forwardRequests, key); return nil }, err
				})
			})
		})
	}
	return m.actionMenu(options)
}
