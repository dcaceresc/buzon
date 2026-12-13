package tui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/config"
)

type chatComposeFocus int

const (
	chatEditor chatComposeFocus = iota
	chatAttachButton
	chatEmojiButton
	chatSendButton
	chatHistoryFocus
	chatConversationList
)

func (m *GoogleChat) focusCompose(focus chatComposeFocus) {
	m.composeFocus = focus
	if focus == chatConversationList {
		m.replying = false
	} else if focus != chatHistoryFocus {
		m.replying = true
	}
	if focus == chatEditor {
		m.editor.Focus()
	} else {
		m.editor.Blur()
	}
	if focus == chatHistoryFocus {
		m.readLimit = time.Time{}
		m.focusHistory()
		m.readVisibleHistory()
	}
}

func (m *GoogleChat) handleCompose(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		kb := config.Keybinds
		key := msg.String()
		if m.replying && isReplyPaneSwitch(msg) {
			if m.composeFocus == chatHistoryFocus {
				m.focusCompose(chatEditor)
			} else {
				m.focusCompose(chatHistoryFocus)
			}
			return nil
		}
		if m.composeFocus == chatHistoryFocus {
			switch key {
			case kb.Folder.FocusInbox:
				m.leaveEditor()
				m.focusCompose(chatConversationList)
			case kb.Email.Reply:
				m.focusCompose(chatEditor)
			case kb.Email.FocusAttachments:
				m.showChatAttachments()
			case keyEnter:
				return m.openHistoryAttachments()
			case "up", kb.Global.NavUp:
				m.moveHistorySelection(-1)
			case "down", kb.Global.NavDown:
				m.moveHistorySelection(1)
			case kb.Chat.ReactionPeople:
				if key != "" && (m.service == nil || !m.service.Connected()) {
					return m.showSelectedReactionPeople()
				}
			case "pgup", "pgdown":
				if key == "pgup" && m.body.AtTop() && m.thread != "" && m.threadNext != "" {
					return m.fetchThread(m.threadNext)
				}
				if key == "pgup" && m.thread == "" && m.body.AtTop() && m.messages.Next != "" {
					return m.loadMessages(m.messages.Next)
				}
				m.scrollHistory(msg)
			}
			return nil
		}
		if n := len(m.drafts[m.draftSlot(m.room.Name)].files); m.composeFocus == chatAttachButton && n > 0 {
			switch key {
			case "up", kb.Global.NavUp:
				m.attachmentCursor = (m.attachmentCursor + n - 1) % n
				return nil
			case "down", kb.Global.NavDown:
				m.attachmentCursor = (m.attachmentCursor + 1) % n
				return nil
			}
		}
		switch key {
		case kb.Composer.NextField, kb.Composer.PrevField:
			order := m.composeOrder()
			step := 1
			if key == kb.Composer.PrevField {
				step = -1
			}
			m.focusCompose(cycleVisibleFocus(order, m.composeFocus, step))
			return nil
		case keyEnter:
			if m.composeFocus != chatEditor {
				return m.activateChatButton(m.composeFocus)
			}
		case kb.Composer.Delete:
			if m.composeFocus == chatAttachButton {
				m.removeChatFile()
				return nil
			}
		}
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft {
			return m.clickComposer(msg.X, msg.Y)
		}
	case tea.MouseWheelMsg:
		m.scrollHistory(msg)
		return nil
	}
	if m.composeFocus == chatEditor {
		before := m.editor.Value()
		var cmd tea.Cmd
		m.editor, cmd = m.editor.Update(msg)
		if before != m.editor.Value() {
			cmd = tea.Batch(cmd, m.debounceChatDraft())
		}
		return cmd
	}
	return nil
}

func (m *GoogleChat) composeOrder() []chatComposeFocus {
	order := []chatComposeFocus{chatEditor}
	_, _, width, rows := m.composePanel().Inner()
	if rows > 1 && width > 0 {
		_, buttons := m.composeButtons(width)
		for _, button := range buttons {
			order = append(order, button.focus)
		}
	}
	return order
}

func (m *GoogleChat) activateChatButton(focus chatComposeFocus) tea.Cmd {
	m.focusCompose(focus)
	switch focus {
	case chatSendButton:
		return m.sendMessage()
	case chatEmojiButton:
		m.openEmojiPicker()
	case chatAttachButton:
		m.selectChatFile()
	}
	return nil
}

type chatButtonSpan struct {
	x0, x1 int
	focus  chatComposeFocus
}

func (m *GoogleChat) composeButtons(width int) (string, []chatButtonSpan) {
	button := func(label string, focus chatComposeFocus) string {
		return renderComposerButton(label, m.composeFocus == focus && !m.sending, m.hover.kind == chatButton && m.hover.index == int(focus))
	}
	send := ansi.Truncate(button(t("composer.send"), chatSendButton), width, "")
	attach := button("+ "+t("composer.attach"), chatAttachButton)
	emoji := button(t("google_chat.emoji"), chatEmojiButton)
	sendStart := width - ansi.StringWidth(send)
	left, right := "", send
	var spans []chatButtonSpan
	if w := ansi.StringWidth(attach); w < sendStart {
		left = attach
		spans = append(spans, chatButtonSpan{0, w, chatAttachButton})
	}
	if start := sendStart - ansi.StringWidth(emoji) - 1; start > ansi.StringWidth(left) {
		right = emoji + " " + send
		spans = append(spans, chatButtonSpan{start, sendStart - 1, chatEmojiButton})
	}
	spans = append(spans, chatButtonSpan{sendStart, width, chatSendButton})
	return left + strings.Repeat(" ", max(0, width-ansi.StringWidth(left)-ansi.StringWidth(right))) + right, spans
}

func (m *GoogleChat) clickComposer(x, y int) tea.Cmd {
	panel := m.composePanel()
	left, top, width, rows := panel.Inner()
	x -= m.width - panel.Width + left
	y -= m.historyPanel().Height + top + m.accountBarRows()
	if x < 0 || x >= width || y < 0 || y >= rows {
		return nil
	}
	if rows > 1 && y == rows-1 {
		_, buttons := m.composeButtons(width)
		for _, button := range buttons {
			if x < button.x0 || x >= button.x1 {
				continue
			}
			return m.activateChatButton(button.focus)
		}
		return nil
	}
	m.focusCompose(chatEditor)
	return nil
}
