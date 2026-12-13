package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/config"
)

func (m *GoogleChat) handleListKey(msg tea.KeyPressMsg) tea.Cmd {
	kb := config.Keybinds
	switch msg.String() {
	case searchKey():
		if m.service.Connected() {
			return m.openMessageSearch()
		}
	case filterKey():
		if len(m.spaces.Items) > 0 {
			m.filtering = true
			return m.filter.Focus()
		}
	case "left", kb.Inbox.PrevTab, "right", kb.Inbox.NextTab:
		if n := len(m.accountTabs); n > 1 {
			step := 1
			if msg.String() == "left" || msg.String() == kb.Inbox.PrevTab {
				step = -1
			}
			return m.selectChatAccountTab((max(0, m.activeChatAccountTab()) + step + n) % n)
		}
	case kb.Inbox.Refresh:
		return m.refreshChatView()
	case kb.Folder.FocusPreview:
		if m.room != nil {
			m.focusCompose(chatHistoryFocus)
		}
	case kb.Inbox.Open:
		if len(m.conversationRows()) > 0 {
			return m.openSpace()
		}
		if !m.service.Connected() {
			return m.authorize()
		}
	case "up", kb.Global.NavUp:
		m.moveSelection(-1)
	case "down", kb.Global.NavDown:
		m.moveSelection(1)
	case "n":
		if m.spaces.Next != "" {
			return m.loadSpaces(m.spaces.Next)
		}
	}
	return nil
}

func (m *GoogleChat) clearFilter() {
	selected := m.selectedConversationName()
	m.filtering = false
	m.filter.Blur()
	m.filter.Reset()
	m.restoreSpaceSelection(selected)
}

func (m *GoogleChat) handleFilter(msg tea.Msg) tea.Cmd {
	if key, ok := msg.(tea.KeyPressMsg); ok && key.String() == keyEnter {
		m.filtering = false
		m.filter.Blur()
		return nil
	}
	selected := m.selectedConversationName()
	var cmd tea.Cmd
	m.filter, cmd = m.filter.Update(msg)
	m.restoreSpaceSelection(selected)
	return cmd
}

func (m *GoogleChat) handleExitDialog(msg tea.Msg) tea.Cmd {
	switch event := msg.(type) {
	case tea.KeyPressMsg:
		switch event.String() {
		case "n", "N", "esc":
			m.exitDialog = nil
			return nil
		case "y", "Y":
		default:
			return nil
		}
	case tea.MouseClickMsg:
		if event.Button != tea.MouseLeft {
			return nil
		}
		hit, ok := m.exitDialog.hitAt(event.X, event.Y)
		if ok && hit.kind != hitDialogButton {
			return nil
		}
		if !ok || hit.index != dialogYes {
			m.exitDialog = nil
			return nil
		}
	default:
		return nil
	}
	m.exitDialog = nil
	m.saveChatDraftNow()
	if m.draftStatus != t("google_chat.draft_save_failed") {
		m.replying = false
		m.focusCompose(chatHistoryFocus)
	}
	return nil
}

func (m *GoogleChat) chatHints() []helpEntry {
	kb := config.Keybinds
	var hints []helpEntry
	add := func(key, label string) {
		if key != "" {
			hints = append(hints, helpItem("", key, t(label)))
		}
	}
	if m.filtering {
		add(keyEnter, "folder_inbox.hint_apply_filter")
		add(cancelKey(), "folder_inbox.hint_cancel")
		return hints
	}
	if m.sending || m.actionBusy {
		return nil
	}
	if m.emoji != nil {
		add("esc", "google_chat.back")
		return hints
	}
	back := "key_hints.back"
	if m.filter.Value() != "" {
		back = "folder_inbox.hint_clear_filter"
	}
	if !m.listFocused() {
		back = "google_chat.focus_conversations"
		if m.replying {
			back = "email_controls.back_to_reply"
		}
		if m.composeFocus != chatHistoryFocus {
			back = "google_chat.save_exit"
		}
	}
	narrow := m.width < 76
	if !m.loading && m.service != nil && !m.listFocused() && m.composeFocus == chatHistoryFocus {
		if item, ok := m.selectedHistoryItem(); ok && len(item.files) > 0 {
			add(keyEnter, "google_chat.short_files")
		}
	}
	if narrow {
		add(commandPaletteKey(), "key_hints.commands")
		add(cancelKey(), "key_hints.back")
	}

	if !m.loading && m.service != nil {
		switch {
		case m.listFocused():
			if len(m.conversationRows()) > 0 {
				add(navArrowsLabel(), "key_hints.navigate")
				add(kb.Inbox.Open, "key_hints.open")
			} else if !m.service.Connected() {
				add(kb.Inbox.Open, "google_chat.connect")
			}
			if len(m.spaces.Items) > 0 {
				add(filterKey(), "inbox.filter")
			}
			if m.service.Connected() {
				add(searchKey(), "google_chat.search_short")
			}
			if m.room != nil {
				add(kb.Folder.FocusPreview, "key_hints.switch_pane")
			}
		case m.composeFocus == chatHistoryFocus:
			if m.replying {
				add(replySplitSwitchKey, "google_chat.compose")
			} else {
				add(kb.Folder.FocusInbox, "key_hints.switch_pane")
			}
			if m.messages.Next != "" && m.body.AtTop() {
				add("pgup", "google_chat.more")
			}
		default:
			switch m.composeFocus {
			case chatSendButton:
				add(keyEnter, "composer.send")
			case chatEmojiButton:
				add(keyEnter, "google_chat.emoji")
			case chatAttachButton:
				add(keyEnter, "composer.attach")
				if len(m.drafts[m.draftSlot(m.room.Name)].files) > 0 {
					add(kb.Composer.Delete, "google_chat.remove_file")
					if len(m.drafts[m.draftSlot(m.room.Name)].files) > 1 {
						add(navArrowsLabel(), "key_hints.navigate")
					}
				}
			}
			add(joinKeys(kb.Composer.NextField, kb.Composer.PrevField), "key_hints.navigate")
			add(replySplitSwitchKey, "google_chat.history")
		}
	}
	if !narrow {
		add(commandPaletteKey(), "key_hints.commands")
		add(cancelKey(), back)
	}
	if m.listFocused() && !m.loading {
		if len(m.accountTabs) > 1 {
			add(inboxTabKeysLabel(), "key_hints.accounts")
		}
		if m.service != nil && m.service.Connected() {
			add(kb.Inbox.Refresh, "google_chat.refresh")
		}
		if m.spaces.Next != "" {
			add("n", "google_chat.more")
		}
	}
	return hints
}

func (m *GoogleChat) conversationRow(item chatConversationRow, index, width int) string {
	space := item.space
	cursor := m.listFocused() && index == m.selected
	mark := selectionMarker(cursor)
	if !cursor && m.room != nil && space.Name == m.room.Name && item.thread == m.thread {
		mark = inboxStyles.accent.Render("›")
	}
	unread := " "
	nameStyle, dateStyle := inboxStyles.read, inboxStyles.readDate
	if item.thread == "" && m.unread(space.Name) {
		unread = inboxStyles.unreadMark
		nameStyle, dateStyle = inboxStyles.unread, inboxStyles.unreadDate
	}
	date := ""
	if item.thread == "" {
		date = formatRowDate(m.lastActivity(space), "", false, true)
	}
	room := max(0, width-4)
	if date != "" && room >= ansi.StringWidth(date)+12 {
		room -= ansi.StringWidth(date) + 2
	} else {
		date = ""
	}
	name := m.spaceTitle(space)
	if item.thread != "" {
		name = chatThreadIcon + " " + item.title
	}
	label := nameStyle.Render(inboxFit(name, room))
	if email := chatText(space.Peer.Email, false); item.thread == "" && email != "" && email != name && ansi.StringWidth(name+email)+3 <= room {
		label += inboxStyles.muted.Render(" <" + email + ">")
	}
	row := mark + unread + " " + label
	if date != "" {
		row += strings.Repeat(" ", max(0, room-ansi.StringWidth(label)+2)) + dateStyle.Render(date)
	}
	return paintRow(row, width, cursor, m.hover.indexOf(chatListRow) == index)
}
