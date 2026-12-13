package tui

import tea "charm.land/bubbletea/v2"

func (m *GoogleChat) FindConversation() tea.Cmd {
	if m.sending || m.emoji != nil || m.attachmentDialog != nil {
		return nil
	}
	switch {
	case m.loading && m.room == nil:
		m.findConversation = true
	case !m.loading && (len(m.spaces.Items) != 0 || m.spaces.Next != ""):
		m.findConversation = false
		return m.conversationPalette()
	case !m.loading && m.service != nil && m.service.Connected():
		m.findConversation = true
		return m.loadSpaces("")
	case !m.loading && m.service != nil:
		return m.chooseChatAccount()
	}
	return nil
}

func (m *GoogleChat) conversationPalette() tea.Cmd {
	rows := m.conversationRows()
	commands := make([]PaletteCommand, 0, len(rows)+1)
	for _, row := range rows {
		label := m.spaceLabel(row.space)
		if row.thread != "" {
			label = chatThreadIcon + " " + row.title + " · " + label
		}
		commands = append(commands, PaletteCommand{
			Title: label,
			Action: func() tea.Msg {
				return GoogleChatResult{view: m, apply: func() tea.Cmd {
					if m.loading || m.sending || m.attachmentDialog != nil {
						return nil
					}
					for i, current := range m.conversationRows() {
						if current.key() == row.key() {
							m.selected = i
							return m.openSpace()
						}
					}
					return nil
				}}
			},
		})
	}
	if page := m.spaces.Next; page != "" {
		commands = append(commands, PaletteCommand{
			Title: t("google_chat.more"),
			Action: func() tea.Msg {
				return GoogleChatResult{view: m, apply: func() tea.Cmd {
					m.findConversation = true
					return m.loadSpaces(page)
				}}
			},
		})
	}
	return func() tea.Msg { return ChatPaletteMsg{View: m, Commands: commands} }
}
