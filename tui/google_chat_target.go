package tui

import (
	"maps"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

func (m *GoogleChat) CanOpenNotification() bool {
	return !m.sending && !m.loading && !m.reacting && !m.actionBusy && m.actionPrompt == nil && m.exitDialog == nil && !m.filtering
}

func (m *GoogleChat) OpenNotification(service *googlechat.Service, target googlechat.Notification) tea.Cmd {
	if !m.CanOpenNotification() {
		return nil
	}
	if m.attachmentDialog != nil {
		m.closeAttachmentDialog(m.attachmentDialog)
	}
	m.emoji = nil
	if m.service != nil && m.service.Account().ID == target.AccountID && m.service.Connected() {
		return m.openChatTarget(target)
	}
	m.target = &target
	return m.activateChatAccount(service)
}

func (m *GoogleChat) openChatTarget(target googlechat.Notification) tea.Cmd {
	m.closeMessageSearch()
	m.loading, m.err = true, nil
	service, ctx := m.service, m.ctx
	key := m.activityKey(target.Space)
	if !service.Connected() {
		key = chatActivityKey{}
	}
	loadedKeys := maps.Clone(m.draftLoaded)
	var space googlechat.Space
	if index := slices.IndexFunc(m.spaces.Items, func(space googlechat.Space) bool { return space.Name == target.Space }); index >= 0 {
		space = m.spaces.Items[index]
	}
	return func() tea.Msg {
		var err error
		if space.Name == "" {
			space, err = service.Space(ctx, target.Space)
		}
		var messages googlechat.Page[googlechat.Message]
		var historical, missing bool
		if err == nil {
			messages, historical, missing, err = service.MessageContext(ctx, space.Name, target.Message)
		}
		targetThread := ""
		for _, message := range messages.Items {
			if message.Name == target.Message && message.ThreadedReply {
				targetThread = message.Thread.Name
				break
			}
		}
		if targetThread != "" && key.account != "" {
			key.space = targetThread
		}
		restoreDraft := key.account != "" && !loadedKeys[key]
		var saved loadedChatDraft
		if err == nil && restoreDraft {
			saved = loadChatDraft(ctx, key)
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.loading = false
			if err != nil {
				m.err = err
				return nil
			}
			if !slices.ContainsFunc(m.spaces.Items, func(item googlechat.Space) bool { return item.Name == space.Name }) {
				m.spaces.Items = append(m.spaces.Items, space)
				m.sortSpaces()
			}
			m.restoreSpaceSelection(space.Name)
			m.setOpenSpace(space)
			if targetThread != "" {
				m.thread = targetThread
				m.rememberOpenThread(targetThread, messages.Items)
				m.restoreSpaceSelection(targetThread)
				m.prepareChatDraft()
			}
			if restoreDraft {
				m.applyLoadedChatDraft(key, saved)
			}
			m.contextHistory = historical
			m.readLimit = target.Created
			if targetThread != "" {
				m.threadNext = ""
			}
			m.messages.Next = messages.Next
			m.applyMessages(messages.Items, false, true)
			m.restoreHistorySelection(chatHistoryKey{message: target.Message})
			m.editor.Blur()
			m.composeFocus = chatHistoryFocus
			m.resizeHistory()
			m.focusHistory()
			m.keepHistorySelectionVisible(true)
			m.readVisibleHistory()
			if missing {
				m.reactionStatus = t("google_chat.message_missing")
			}
			if historical {
				return nil
			}
			return m.startWatch()
		}}
	}
}

func (m *GoogleChat) openRecentChatMessages() tea.Cmd {
	if m.thread != "" {
		m.changeThread("")
	}
	m.contextHistory = false
	m.readLimit = time.Time{}
	m.messages = googlechat.Page[googlechat.Message]{}
	m.historySelected = -1
	return m.loadMessages("")
}
