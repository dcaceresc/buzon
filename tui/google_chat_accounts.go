package tui

import (
	"context"
	"slices"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

func chatAccountLabel(account googlechat.Account) string {
	if email := chatText(account.Email, false); email != "" {
		return email
	}
	if name := chatText(account.Name, false); name != "" {
		return name
	}
	label := t("google_chat.linked_account")
	if account.ID != "" && account.ID != "legacy" {
		label += " · " + account.ID[max(0, len(account.ID)-6):]
	}
	return label
}

func (m *GoogleChat) chooseChatAccount() tea.Cmd {
	if m.loading || m.sending || m.reacting || m.service == nil || m.attachmentDialog != nil || m.emoji != nil {
		return nil
	}
	service := m.service
	return func() tea.Msg {
		accounts, err := service.Accounts()
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if m.service != service || m.loading || m.sending || m.reacting || m.attachmentDialog != nil || m.emoji != nil {
				return nil
			}
			if err != nil {
				m.err = err
				return nil
			}
			m.linkedChatAccounts = accounts
			m.syncChatAccountTabs()
			return m.chatAccountPalette()
		}}
	}
}

func (m *GoogleChat) chatAccountPalette() tea.Cmd {
	commands := make([]PaletteCommand, 0, len(m.accountTabs)+1)
	for i, tab := range m.accountTabs {
		command := PaletteCommand{Title: tab.label}
		if i == m.activeChatAccountTab() {
			command.Hint = "✓"
		}
		command.Action = func() tea.Msg {
			return GoogleChatResult{view: m, apply: func() tea.Cmd { return m.selectChatAccountTab(i) }}
		}
		commands = append(commands, command)
	}
	commands = append(commands, PaletteCommand{Title: t("google_chat.add_account"), Action: func() tea.Msg {
		return GoogleChatResult{view: m, apply: m.addChatAccount}
	}})
	return func() tea.Msg { return ChatPaletteMsg{View: m, Commands: commands} }
}

func (m *GoogleChat) switchChatAccount(id string) tea.Cmd {
	if m.service == nil || m.service.Account().ID == id {
		return nil
	}
	path := m.service.ClientFile()
	return m.changeChatAccount(false, func(ctx context.Context) (*googlechat.Service, error) {
		service, err := googlechat.OpenAccount(ctx, path, id)
		if err == nil && !service.Connected() {
			err = googlechat.ErrAccess
		}
		return service, err
	})
}

func (m *GoogleChat) addChatAccount() tea.Cmd {
	if m.service == nil {
		return nil
	}
	next := m.service.NewAccount()
	returnText := t("google_chat.return_to_app")
	return m.changeChatAccount(true, func(ctx context.Context) (*googlechat.Service, error) {
		return next, next.Authorize(ctx, returnText)
	})
}

func (m *GoogleChat) changeChatAccount(authorize bool, load func(context.Context) (*googlechat.Service, error)) tea.Cmd {
	if m.loading || m.sending || m.reacting || m.emoji != nil || m.attachmentDialog != nil {
		return nil
	}
	m.closeMessageSearch()
	m.loading, m.waitingForGoogle, m.err = true, authorize, nil
	ctx := m.ctx
	return func() tea.Msg {
		service, err := load(ctx)
		if err == nil && !authorize {
			_ = service.RememberAccount()
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.loading, m.waitingForGoogle = false, false
			if err != nil {
				m.err = err
				return nil
			}
			cmd := m.activateChatAccount(service)
			if !authorize && m.shouldRenew(service) {
				return m.authorize()
			}
			return cmd
		}}
	}
}

func (m *GoogleChat) activateChatAccount(service *googlechat.Service) tea.Cmd {
	m.closeMessageSearch()
	m.searchOptions = googlechat.SearchOptions{}
	m.closeReactionPeople()
	m.unreadOnly = false
	m.stopWatch()
	m.resetInlinePreviews()
	if m.room != nil {
		m.leaveEditor()
	}
	if m.service != nil {
		m.accountDrafts[m.service.Account().ID] = m.drafts
	}
	m.drafts = m.accountDrafts[service.Account().ID]
	if m.drafts == nil {
		m.drafts = make(map[string]chatDraft)
	}
	m.service, m.room, m.self = service, nil, ""
	m.thread, m.threadNext, m.quote = "", "", nil
	m.actionStatus = ""
	m.pendingChatEmail = ""
	m.filter.Reset()
	m.filtering = false
	m.replying = false
	m.focusCompose(chatConversationList)
	if account := service.Account(); service.Connected() {
		i := slices.IndexFunc(m.linkedChatAccounts, func(a googlechat.Account) bool { return a.ID == account.ID })
		if i < 0 {
			m.linkedChatAccounts = append(m.linkedChatAccounts, account)
		} else {
			m.linkedChatAccounts[i] = account
		}
	} else if len(m.mailAccountEmails) > 0 {
		m.pendingChatEmail = m.mailAccountEmails[0]
	}
	m.syncChatAccountTabs()
	m.loading, m.waitingForGoogle, m.err = false, false, nil
	m.spacesErr = nil
	m.findConversation = false
	m.selected, m.historySelected = 0, -1
	m.spaces = googlechat.Page[googlechat.Space]{}
	m.messages = googlechat.Page[googlechat.Message]{}
	m.editor.Reset()
	m.emojiRecent = nil
	m.renderMessages()
	if service.Connected() {
		return m.loadSpaces("")
	}
	return nil
}

func (m *GoogleChat) SetRenewedAccounts(accounts map[string]bool) { m.renewedAccounts = accounts }

func (m *GoogleChat) shouldRenew(service *googlechat.Service) bool {
	return m.renewedAccounts != nil && !m.renewedAccounts[service.Account().ID] && service.NeedsAuthorization()
}
