package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/config"
)

func (m *GoogleChat) PaletteCommands() []PaletteCommand {
	actions := m.effectiveChatCommands()
	commands := make([]PaletteCommand, 0, len(actions))
	service, room, focus, selected := m.service, m.room, m.composeFocus, m.selectedConversationName()
	thread := m.thread
	item, _ := m.selectedHistoryItem()
	for _, action := range actions {
		commands = append(commands, PaletteCommand{Title: t(action.label), Hint: action.shortcut, Keywords: action.keywords, Action: func() tea.Msg {
			return GoogleChatResult{view: m, apply: func() tea.Cmd {
				if !m.CanOpenCommands() || m.loading || m.service != service || m.room != room || m.thread != thread ||
					m.composeFocus != focus || m.listFocused() && selected != m.selectedConversationName() {
					return nil
				}
				if focus == chatHistoryFocus {
					current, _ := m.selectedHistoryItem()
					if current.key != item.key {
						return nil
					}
				}
				return action.run()
			}}
		}})
	}
	return commands
}

// Shared navigation and actions win over Chat-specific shortcuts in the same pane.
func (m *GoogleChat) effectiveChatCommands() []chatCommand {
	actions := m.chatCommands()
	if len(actions) == 0 {
		return nil
	}
	kb := config.Keybinds
	occupied := map[string]bool{
		"esc": true, kb.Global.Cancel: true, kb.Global.Quit: true, kb.Global.CommandPalette: true,
		"up": true, "down": true, kb.Global.NavUp: true, kb.Global.NavDown: true, "enter": true,
	}
	if m.listFocused() {
		for _, key := range []string{"left", "right", "n", kb.Inbox.Open, filterKey(), kb.Inbox.NextTab, kb.Inbox.PrevTab, kb.Folder.FocusPreview} {
			occupied[key] = true
		}
	} else if m.composeFocus == chatHistoryFocus {
		for _, key := range []string{"pgup", "pgdown", kb.Folder.FocusInbox, replySplitSwitchKey} {
			occupied[key] = true
		}
		if m.replying {
			occupied[kb.Folder.FocusPreview] = true
		}
		// Reserve the shared keys even when the current message cannot use the action.
		for _, label := range []string{"email_controls.reply", "google_chat.received_files", "google_chat.forward_message", "google_chat.delete_message"} {
			for i := range actions {
				if actions[i].label == label {
					key := actions[i].shortcut
					if occupied[key] {
						actions[i].shortcut = ""
					} else if key != "" {
						occupied[key] = true
					}
				}
			}
		}
		occupied[kb.Email.Reply] = true
		occupied[kb.Email.FocusAttachments] = true
		occupied[kb.Email.Forward] = true
		occupied[kb.Email.Delete] = true
	} else {
		for _, key := range []string{kb.Composer.NextField, kb.Composer.PrevField, kb.Composer.Delete, replySplitSwitchKey,
			kb.Folder.FocusInbox, kb.Folder.FocusPreview} {
			occupied[key] = true
		}
	}
	for i := range actions {
		action := &actions[i]
		if !m.listFocused() && m.composeFocus == chatHistoryFocus && sharedChatHistoryAction(action.label) {
			continue
		}
		key := action.shortcut
		if key == "" {
			continue
		}
		if occupied[key] || (!m.listFocused() && m.composeFocus != chatHistoryFocus && IsTypeableKey(key)) {
			action.shortcut = ""
			continue
		}
		occupied[key] = true
	}
	return actions
}

func sharedChatHistoryAction(label string) bool {
	switch label {
	case "email_controls.reply", "google_chat.received_files", "google_chat.forward_message", "google_chat.delete_message":
		return true
	default:
		return false
	}
}

func (m *GoogleChat) runChatShortcut(key string) (bool, tea.Cmd) {
	if key != "" && (m.listFocused() || m.composeFocus == chatHistoryFocus || !IsTypeableKey(key)) {
		for _, action := range m.effectiveChatCommands() {
			if action.shortcut == key {
				return true, action.run()
			}
		}
	}
	return false, nil
}
