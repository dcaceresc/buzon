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
	commands := make([]PaletteCommand, 0, len(m.spaces.Items)+2)
	for _, space := range m.spaces.Items {
		commands = append(commands, PaletteCommand{
			Title: m.spaceLabel(space),
			Action: func() tea.Msg {
				return GoogleChatResult{view: m, apply: func() tea.Cmd {
					if m.loading || m.sending || m.attachmentDialog != nil {
						return nil
					}
					for i, current := range m.spaces.Items {
						if current.Name == space.Name {
							m.selected = i
							if m.room != nil && m.room.Name == space.Name {
								return nil
							}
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
	commands = append(commands, PaletteCommand{Title: t("google_chat.accounts"), Action: func() tea.Msg {
		return GoogleChatResult{view: m, apply: m.chooseChatAccount}
	}})
	return func() tea.Msg { return ChatPaletteMsg{View: m, Commands: commands} }
}
