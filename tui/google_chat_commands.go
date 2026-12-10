package tui

import (
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

// CanOpenCommands reports whether the Chat view can open a command palette.
func (m *GoogleChat) CanOpenCommands() bool {
	return !m.sending && m.attachmentDialog == nil && m.emoji == nil && m.reactionPeople == nil && m.setup == nil
}

// PaletteCommands returns the actions available in the current Chat view.
func (m *GoogleChat) PaletteCommands() []PaletteCommand {
	if !m.CanOpenCommands() || m.loading || m.service == nil {
		return nil
	}
	var commands []PaletteCommand
	add := func(label, hint, keywords string, action func() tea.Cmd) {
		commands = append(commands, PaletteCommand{Title: t(label), Hint: hint, Keywords: keywords, Action: func() tea.Msg {
			return GoogleChatResult{view: m, apply: func() tea.Cmd {
				if !m.CanOpenCommands() || m.loading {
					return nil
				}
				return action()
			}}
		}})
	}
	if m.service.Connected() && (len(m.spaces.Items) > 0 || m.spaces.Next != "") {
		add("google_chat.find_conversation", "", "buscar search go contact contacto room", m.FindConversation)
	}
	if !m.reacting {
		add("google_chat.change_account", "", "cuenta account switch cambiar", m.chooseChatAccount)
	}
	if !m.service.Connected() {
		if !m.reacting {
			add("google_chat.connect", "c", "vincular login signin google", m.authorize)
		}
		return commands
	}
	add("google_chat.refresh", "ctrl+r", "recargar reload sync actualizar", m.refreshChatView)
	add("google_chat.search_messages", "", "buscar search texto text historial", m.openMessageSearch)
	if m.unreadOnly {
		add("google_chat.show_all", "", "all todos", m.toggleUnread)
	} else {
		add("google_chat.only_unread", "", "unread actividad", m.toggleUnread)
	}
	if m.contextHistory {
		add("google_chat.recent_messages", "", "recent recientes fin", m.openRecentChatMessages)
	}
	if m.room != nil && len(m.drafts[m.room.Name].files) != 0 {
		add("google_chat.manage_draft_files", "", "quitar adjunto remove attachment borrador", m.manageDraftFiles)
	}
	if m.room == nil || m.listFocused() {
		return commands
	}
	if item, ok := m.selectedHistoryItem(); m.composeFocus == chatHistoryFocus && ok && item.key.message != "" && !m.reacting {
		add("google_chat.add_reaction", "r", "emoji reaccion reaction", func() tea.Cmd {
			m.openChatReactionPicker()
			return nil
		})
	}
	if len(m.receivedChatFiles()) > 0 {
		add("google_chat.received_files", "alt+a", "ver view files attachments adjuntos", func() tea.Cmd {
			m.showChatAttachments()
			return nil
		})
	}
	add("composer.attach", "", "archivo file adjuntar gif attachment", func() tea.Cmd {
		m.focusCompose(chatAttachButton)
		m.selectChatFile()
		return nil
	})
	add("google_chat.emoji", "", "emoji insertar insert smiley", func() tea.Cmd {
		m.focusCompose(chatEmojiButton)
		m.openEmojiPicker()
		return nil
	})
	if m.service.CanSend() && (strings.TrimSpace(m.editor.Value()) != "" || len(m.drafts[m.room.Name].files) > 0) {
		add("google_chat.send", "", "enviar send draft borrador", m.sendMessage)
	}
	if !m.reacting && (!m.service.CanSend() || errors.Is(m.sendError, googlechat.ErrScope) || errors.Is(m.sendError, googlechat.ErrAccess)) {
		add("google_chat.authorize", "ctrl+o", "permisos authorization google", m.authorize)
	}
	return commands
}

func (m *GoogleChat) refreshChatView() tea.Cmd {
	if m.service == nil || !m.service.Connected() {
		return nil
	}
	if m.listFocused() {
		return m.loadSpaces("")
	}
	return m.refreshChatMessages()
}
