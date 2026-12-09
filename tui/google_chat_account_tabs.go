package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/config"
)

type chatAccountTab struct {
	label string
	email string
	id    string
}

// SetEmailAccounts only imports the account addresses, never the mail
// credentials. Google still authorizes Chat separately for each address.
func (m *GoogleChat) SetEmailAccounts(accounts []config.Account) {
	m.mailAccountEmails = m.mailAccountEmails[:0]
	seen := make(map[string]bool, len(accounts))
	for _, account := range accounts {
		email := chatText(account.Email, false)
		key := strings.ToLower(email)
		if email != "" && !seen[key] {
			m.mailAccountEmails = append(m.mailAccountEmails, email)
			seen[key] = true
		}
	}
	m.syncChatAccountTabs()
}

func (m *GoogleChat) syncChatAccountTabs() {
	m.accountTabs = m.accountTabs[:0]
	taken := make(map[string]bool, len(m.linkedChatAccounts))
	for _, email := range m.mailAccountEmails {
		tab := chatAccountTab{label: email, email: email}
		for _, account := range m.linkedChatAccounts {
			if tab.id == "" && strings.EqualFold(email, account.Email) {
				tab.id = account.ID
				taken[account.ID] = true
			}
		}
		m.accountTabs = append(m.accountTabs, tab)
	}
	for _, account := range m.linkedChatAccounts {
		if !taken[account.ID] {
			m.accountTabs = append(m.accountTabs, chatAccountTab{label: chatAccountLabel(account), email: account.Email, id: account.ID})
		}
	}
}

func (m *GoogleChat) activeChatAccountTab() int {
	for i, tab := range m.accountTabs {
		if m.pendingChatEmail != "" {
			if strings.EqualFold(tab.email, m.pendingChatEmail) && tab.id == "" {
				return i
			}
		} else if m.service != nil && tab.id != "" && tab.id == m.service.Account().ID {
			return i
		}
	}
	return -1
}

func (m *GoogleChat) accountBarRows() int {
	if len(m.accountTabs) > 0 && m.height > 1 {
		return 1
	}
	return 0
}

func (m *GoogleChat) chatTabSpans() (int, []inboxTabSpan) {
	active := max(0, m.activeChatAccountTab())
	count := min(len(m.accountTabs), max(1, (m.width+1)/(inboxTabMinLabel+3)))
	first := min(max(0, active-count+1), len(m.accountTabs)-count)
	labels := make([]string, count)
	limit := 0
	for i, tab := range m.accountTabs[first : first+count] {
		labels[i] = tab.label
		limit = max(limit, ansi.StringWidth(tab.label))
	}
	if count == 1 {
		limit = min(limit, max(0, m.width-2))
	}
	return first, layoutAccountTabs(labels, make([]string, count), limit, m.width)
}

func (m *GoogleChat) chatAccountKeyDelta(key string) int {
	switch key {
	case "alt+left":
		return -1
	case "alt+right":
		return 1
	}
	if m.room == nil || m.composeFocus == chatHistoryFocus {
		switch key {
		case "left", config.Keybinds.Inbox.PrevTab:
			return -1
		case "right", config.Keybinds.Inbox.NextTab:
			return 1
		}
	}
	return 0
}

func (m *GoogleChat) selectChatAccountTab(index int) tea.Cmd {
	if index < 0 || index >= len(m.accountTabs) || m.service == nil || m.loading || m.sending {
		return nil
	}
	tab := m.accountTabs[index]
	if tab.id != "" {
		return m.switchChatAccount(tab.id)
	}
	if m.pendingChatEmail != tab.email {
		m.activateChatAccount(m.service.NewAccount())
		m.pendingChatEmail = tab.email
	}
	return nil
}
