package tui

import (
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type chatComposeFocus int

const (
	chatEditor chatComposeFocus = iota
	chatSendButton
	chatEmojiButton
	chatAttachButton
	chatHistoryFocus
	chatComposeFocusCount
	chatConversationList
)

func (m *GoogleChat) focusCompose(focus chatComposeFocus) {
	m.composeFocus = focus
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
		switch msg.String() {
		case "tab":
			m.focusCompose((m.composeFocus + 1) % chatComposeFocusCount)
			return nil
		case "shift+tab":
			m.focusCompose((m.composeFocus + chatComposeFocusCount - 1) % chatComposeFocusCount)
			return nil
		case "enter":
			switch m.composeFocus {
			case chatSendButton:
				return m.sendMessage()
			case chatEmojiButton:
				m.openEmojiPicker()
				return nil
			case chatHistoryFocus:
				return m.openHistoryAttachments()
			case chatAttachButton:
				m.selectChatFile()
				return nil
			}
		case "up", "down":
			if m.composeFocus == chatHistoryFocus {
				delta := 1
				if msg.String() == "up" {
					delta = -1
				}
				m.moveHistorySelection(delta)
				return nil
			}
		case "r":
			if m.composeFocus == chatHistoryFocus {
				m.openChatReactionPicker()
				return nil
			}
		case "v":
			if m.composeFocus == chatHistoryFocus {
				return m.showSelectedReactionPeople()
			}
		case "alt+a":
			m.showChatAttachments()
			return nil
		case "delete":
			if m.composeFocus == chatAttachButton {
				m.removeChatFile()
				return nil
			}
		case "ctrl+o":
			return m.authorize()
		case "ctrl+r":
			return m.refreshChatView()
		case "pgup", "pgdown":
			if msg.String() == "pgup" && m.body.AtTop() && m.messages.Next != "" {
				return m.loadMessages(m.messages.Next)
			}
			m.scrollHistory(msg)
			return nil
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

type chatButtonSpan struct {
	x0, x1 int
	focus  chatComposeFocus
}

func (m *GoogleChat) composeButtons(width int) (string, []chatButtonSpan) {
	send := renderComposerButton(t("google_chat.send"), m.composeFocus == chatSendButton && !m.sending, false)
	emoji := renderComposerButton(t("google_chat.emoji"), m.composeFocus == chatEmojiButton && !m.sending, false)
	sendWidth, emojiWidth := ansi.StringWidth(send), ansi.StringWidth(emoji)
	sendStart := max(0, width-sendWidth)
	spans := []chatButtonSpan{{sendStart, width, chatSendButton}}
	row := strings.Repeat(" ", sendStart) + ansi.Truncate(send, width, "")
	start := sendStart
	if emojiWidth+1 <= sendStart {
		emojiStart := sendStart - emojiWidth - 1
		row = strings.Repeat(" ", emojiStart) + emoji + " " + send
		spans = append(spans, chatButtonSpan{emojiStart, emojiStart + emojiWidth, chatEmojiButton})
		start = emojiStart
	}
	attach := renderComposerButton("+ "+t("composer.attach"), m.composeFocus == chatAttachButton && !m.sending, false)
	attachWidth := ansi.StringWidth(attach)
	if attachWidth+1 <= start {
		left := start - attachWidth - 1
		row = strings.Repeat(" ", left) + attach + " " + row[start:]
		spans = append(spans, chatButtonSpan{left, left + attachWidth, chatAttachButton})
	}
	return row, spans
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
			m.focusCompose(button.focus)
			switch button.focus {
			case chatSendButton:
				return m.sendMessage()
			case chatEmojiButton:
				m.openEmojiPicker()
			case chatAttachButton:
				m.selectChatFile()
			}
			return nil
		}
		return nil
	}
	m.focusCompose(chatEditor)
	return nil
}
