package tui

import (
	"context"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/config"
)

// CanOpenCommands reports whether the Chat view can open a command palette.
func (m *GoogleChat) CanOpenCommands() bool {
	return m.actionPrompt == nil && !m.actionBusy && !m.filtering && m.search == nil && m.exitDialog == nil && !m.sending && m.attachmentDialog == nil && m.emoji == nil && m.reactionPeople == nil && m.setup == nil
}

type chatCommand struct {
	label, shortcut, keywords string
	run                       func() tea.Cmd
}

// chatCommands builds the inventory shared by the keyboard and command palette.
func (m *GoogleChat) chatCommands() []chatCommand {
	if !m.CanOpenCommands() || m.loading || m.service == nil {
		return nil
	}
	var commands []chatCommand
	add := func(label, shortcut, keywords string, action func() tea.Cmd) {
		commands = append(commands, chatCommand{label, shortcut, keywords, action})
	}
	kb := config.Keybinds

	if m.service.Connected() && (len(m.spaces.Items) > 0 || m.spaces.Next != "") {
		add("google_chat.find_conversation", "", "buscar search go contact contacto room", m.FindConversation)
	}
	if !m.reacting {
		add("google_chat.change_account", "", "cuenta account switch cambiar", m.chooseChatAccount)
	}
	if !m.service.Connected() {
		if !m.reacting {
			add("google_chat.connect", "", "vincular login signin google", m.authorize)
		}
		return commands
	}
	if !m.reacting {
		add("google_chat.disconnect", "", "disconnect desconectar", m.disconnect)
		add("google_chat.authorize", "", "permisos authorization google", m.authorize)
	}
	refresh, search := "", ""
	if m.listFocused() {
		refresh, search = config.Keybinds.Inbox.Refresh, searchKey()
	}
	add("google_chat.refresh", refresh, "recargar reload sync actualizar", m.refreshChatView)
	add("google_chat.search_messages", search, "buscar search texto text historial", m.openMessageSearch)
	if m.unreadOnly {
		add("google_chat.show_all", "", "all todos", m.toggleUnread)
	} else {
		add("google_chat.only_unread", "", "unread actividad", m.toggleUnread)
	}
	if m.contextHistory {
		add("google_chat.recent_messages", "", "recent recientes fin", m.openRecentChatMessages)
	}
	if m.room != nil && len(m.drafts[m.draftSlot(m.room.Name)].files) != 0 {
		add("google_chat.manage_draft_files", "", "quitar adjunto remove attachment borrador", m.manageDraftFiles)
	}
	m.addConversationCommands(add)
	if m.listFocused() {
		return commands
	}
	if m.room == nil {
		return commands
	}
	if item, ok := m.selectedHistoryItem(); m.composeFocus == chatHistoryFocus && ok && item.key.message != "" && !m.reacting && m.service.CanReact() {
		add("google_chat.add_reaction", kb.Chat.React, "emoji reaccion reaction", func() tea.Cmd {
			m.openChatReactionPicker()
			return nil
		})
	}
	if len(m.receivedChatFiles()) > 0 {
		hint := ""
		if m.composeFocus == chatHistoryFocus {
			hint = config.Keybinds.Email.FocusAttachments
		}
		add("google_chat.received_files", hint, "ver view files attachments adjuntos", func() tea.Cmd {
			m.showChatAttachments()
			return nil
		})
	}
	if m.composeFocus == chatHistoryFocus {
		m.addMessageCommands(add)
		if len(m.selectedReactionHits()) > 0 {
			add("google_chat.reaction_people", kb.Chat.ReactionPeople, "who quién", m.showSelectedReactionPeople)
		}
		add("email_controls.reply", config.Keybinds.Email.Reply, "reply responder", func() tea.Cmd { m.focusCompose(chatEditor); return nil })
		return commands
	}
	if m.service.CanReadMembers() {
		add("google_chat.mention", kb.Chat.Mention, "mención mention", func() tea.Cmd { return m.membersMenu(true) })
	}
	add("composer.attach", kb.Chat.Attach, "archivo file adjuntar gif attachment", func() tea.Cmd { m.selectChatFile(); return nil })
	add("google_chat.emoji", kb.Chat.Emoji, "emoji insertar insert smiley", func() tea.Cmd { m.openEmojiPicker(); return nil })
	if m.service.CanSend() && (m.quote != nil || strings.TrimSpace(m.editor.Value()) != "" || len(m.drafts[m.draftSlot(m.room.Name)].files) > 0) {
		add("google_chat.send", kb.Chat.Send, "enviar send draft borrador", m.sendMessage)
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

type addChatCommand func(label, shortcut, keywords string, action func() tea.Cmd)

func (m *GoogleChat) addConversationCommands(add addChatCommand) {
	if m.service.CanManageSpaces() {
		kb := config.Keybinds.Chat
		for _, kind := range []struct{ value, label, shortcut string }{
			{"DIRECT_MESSAGE", "new_chat", kb.NewConversation},
			{"GROUP_CHAT", "new_group", kb.NewGroup},
			{"SPACE", "new_space", kb.NewSpace},
		} {
			shortcut := ""
			if m.listFocused() {
				shortcut = kind.shortcut
			}
			add("google_chat."+kind.label, shortcut, "new nuevo crear create", func() tea.Cmd { return m.setupConversation(kind.value) })
		}
	}
	m.addOrganizationCommands(add)
	if m.service.CanManageCustomEmojis() {
		add("google_chat.custom_emojis", "", "emoji", m.customEmojisMenu)
	}
	if m.room == nil || m.listFocused() {
		return
	}
	room := m.room.Name
	if m.service.CanManageSpaceNotifications() {
		add("google_chat.notification_settings", "", "mute avisos", m.notificationSettingsMenu)
	}
	if m.service.CanReadMembers() {
		add("google_chat.members", "", "members miembros", func() tea.Cmd { return m.membersMenu(false) })
	}
	if m.service.CanManageMembers() {
		add("google_chat.invite_member", "", "invite invitar", func() tea.Cmd {
			return m.promptAction(t("google_chat.invite_member"), t("google_chat.email_list"), "", func(email string) tea.Cmd {
				return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
					return nil, s.Invite(ctx, room, email)
				})
			})
		})
	}
	add("google_chat.pinned_messages", "", "pin fijar", m.pinsMenu)
	if message, ok := m.selectedChatMessage(); m.composeFocus == chatHistoryFocus && m.service.CanSyncReadState() && ok && !message.CreateTime.IsZero() {
		add("google_chat.mark_unread", config.Keybinds.Chat.MarkUnread, "unread no leído", m.markChatUnread)
	}
	if m.thread != "" {
		add("google_chat.close_thread", "", "thread hilo", func() tea.Cmd { return m.changeThread("") })
	}
	if m.room.SpaceType == "DIRECT_MESSAGE" {
		return
	}
	leave := func() tea.Cmd {
		return m.confirmAction(t("google_chat.leave_space"), func() tea.Cmd {
			return m.removeChatSpace(room, func(ctx context.Context, s *googlechat.Service) error {
				return s.RemoveMember(ctx, room, room+"/members/me")
			})
		})
	}
	if m.service.CanManageMembers() {
		add("google_chat.leave_space", "", "leave salir", leave)
	}
	if m.room.SpaceType == "SPACE" && m.service.CanManageSpaces() {
		add("google_chat.rename_space", "", "rename renombrar", func() tea.Cmd {
			return m.promptAction(t("google_chat.rename_space"), "", m.room.DisplayName, func(title string) tea.Cmd {
				return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
					err := s.RenameSpace(ctx, room, title)
					return func() tea.Cmd { m.room.DisplayName = title; return m.loadSpaces("") }, err
				})
			})
		})
	}
	if m.room.SpaceType == "SPACE" && m.service.CanDeleteSpaces() {
		add("google_chat.delete_space", "", "delete eliminar", func() tea.Cmd {
			return m.confirmAction(t("google_chat.delete_space"), func() tea.Cmd {
				return m.removeChatSpace(room, func(ctx context.Context, s *googlechat.Service) error { return s.DeleteSpace(ctx, room) })
			})
		})
	}
}

func (m *GoogleChat) removeChatSpace(room string, remove func(context.Context, *googlechat.Service) error) tea.Cmd {
	return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
		err := remove(ctx, s)
		return func() tea.Cmd {
			m.leaveEditor()
			m.stopWatch()
			m.spaces.Items = slices.DeleteFunc(m.spaces.Items, func(space googlechat.Space) bool { return space.Name == room })
			m.room = nil
			m.thread, m.quote = "", nil
			m.messages = googlechat.Page[googlechat.Message]{}
			m.focusCompose(chatConversationList)
			return m.loadSpaces("")
		}, err
	})
}

func (m *GoogleChat) addMessageCommands(add addChatCommand) {
	message, ok := m.selectedChatMessage()
	if !ok {
		return
	}
	if m.canOpenThread(message) {
		add("google_chat.thread", config.Keybinds.Chat.OpenThread, "thread hilo", func() tea.Cmd { return m.openThread(message) })
	}
	add("google_chat.quote_message", config.Keybinds.Chat.Quote, "quote citar", func() tea.Cmd { return m.quoteMessage(message) })
	if m.service.CanSend() {
		add("google_chat.forward_message", config.Keybinds.Email.Forward, "forward reenviar", func() tea.Cmd { return m.forwardMessage(message) })
	}
	if m.service.CanManageMessages() && (message.LocalAuthor || m.self != "" && message.Sender.Name == m.self) {
		add("google_chat.edit_message", config.Keybinds.Chat.Edit, "edit editar", func() tea.Cmd { return m.editMessage(message) })
		add("google_chat.delete_message", config.Keybinds.Email.Delete, "delete eliminar", func() tea.Cmd { return m.removeMessage(message) })
	}
	if m.service.CanManageSpaces() {
		add("google_chat.pin_message", "", "pin fijar", func() tea.Cmd {
			room := m.room.Name
			return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
				return nil, s.Pin(ctx, room, message.Name)
			})
		})
	}
	if len(message.Reactions) > 0 && m.service.CanRemoveReaction() {
		add("google_chat.remove_reaction", "", "reaction quitar reacción", func() tea.Cmd { return m.removeReactionMenu(message) })
	}
}
