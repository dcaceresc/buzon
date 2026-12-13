package tui

import (
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

// Selection follows the message when wrapping or inline previews move its rows.
type chatHistoryKey struct {
	message      string
	unnamedIndex int
}

type chatHistoryItem struct {
	key        chatHistoryKey
	first, end int
	files      []googlechat.Attachment
}

// Cache the wrapped text independently of reactions and media so that a
// change to either can update row positions without wrapping old text again.
type chatHistoryTextCache struct {
	context chatHistoryTextContext
	rows    map[chatHistoryKey]chatHistoryText
}

type chatHistoryTextContext struct {
	room                         string
	peer                         googlechat.User
	width, year, day             int
	location                     *time.Location
	headingStyle, empty, unknown string
}

type chatHistoryTextInput struct {
	text          string
	sender        googlechat.User
	created       time.Time
	own, hasFiles bool
}

type chatHistoryText struct {
	input chatHistoryTextInput
	lines []string
}

func (m *GoogleChat) prepareHistoryText(width int, now time.Time) {
	if len(m.messages.Items) == 0 {
		m.historyText = chatHistoryTextCache{}
		return
	}
	ctx := chatHistoryTextContext{
		width: width, year: now.Year(), day: now.YearDay(), location: now.Location(),
		headingStyle: inboxStyles.unread.Render("heading") + inboxStyles.muted.Render("date"),
		empty:        t("google_chat.no_text"),
		unknown:      t("google_chat.unknown_sender"),
	}
	if m.room != nil {
		ctx.room, ctx.peer = m.room.Name, m.room.Peer
	}
	if m.historyText.context != ctx || m.historyText.rows == nil {
		m.historyText = chatHistoryTextCache{context: ctx, rows: make(map[chatHistoryKey]chatHistoryText, len(m.messages.Items))}
	}
}

func (m *GoogleChat) historyTextLines(key chatHistoryKey, message googlechat.Message, width, bubbleWidth int, own, hasFiles bool, now time.Time) []string {
	text := message.FormattedText
	if text == "" {
		text = message.Text
	}
	input := chatHistoryTextInput{
		text: text, sender: message.Sender, created: message.CreateTime, own: own, hasFiles: hasFiles,
	}
	if cached, ok := m.historyText.rows[key]; ok && cached.input == input {
		return cached.lines
	}

	var body []string
	if heading := m.messageHeading(message, own, now); heading != "" {
		body = append(body, heading)
	}
	bodyText := chatText(text, true)
	if bodyText == "" && !hasFiles {
		bodyText = m.historyText.context.empty
	}
	if bodyText != "" {
		for _, line := range strings.Split(bodyText, "\n") {
			body = append(body, formatChatLine(line))
		}
	}
	var lines []string
	if len(body) != 0 {
		wrapped := ansi.Hardwrap(ansi.Wrap(strings.Join(body, "\n"), bubbleWidth, ""), bubbleWidth, true)
		lines = strings.Split(wrapped, "\n")
		for i, line := range lines {
			lines[i] = alignChatLine(line, width, own)
		}
	}
	m.historyText.rows[key] = chatHistoryText{input: input, lines: lines}
	return lines
}

func (c *chatHistoryTextCache) prune(items []chatHistoryItem) {
	if len(c.rows) <= len(items) {
		return
	}
	active := make(map[chatHistoryKey]struct{}, len(items))
	for _, item := range items {
		active[item.key] = struct{}{}
	}
	for key := range c.rows {
		if _, ok := active[key]; !ok {
			delete(c.rows, key)
		}
	}
}

func (m *GoogleChat) historyBodyRect() (x, y, width, height int) {
	panel := m.historyPanel()
	x, y, width, height = panel.Inner()
	x += m.width - panel.Width
	y += m.accountBarRows() + m.listRowsAboveHistory()
	if width > 2 {
		x += 2
		width -= 2
	}
	return
}

func (m *GoogleChat) historyRowAt(x, y int) (int, bool) {
	panel := m.historyPanel()
	left, top, width, height := panel.Inner()
	left += m.width - panel.Width
	top += m.accountBarRows() + m.listRowsAboveHistory()
	if x < left || x >= left+width || y < top || y >= top+height {
		return 0, false
	}
	return m.body.YOffset() + y - top, true
}

func (m *GoogleChat) renderHistoryLines(panelWidth int) []string {
	lines := strings.Split(m.body.View(), "\n")
	top := m.body.YOffset()
	item, ok := m.selectedHistoryItem()
	focused := ok && m.composeFocus == chatHistoryFocus
	for i, line := range lines {
		row := top + i
		selected := focused && row >= item.first && row < item.end
		if panelWidth > 2 {
			marked := selected && row == max(top, item.first)
			line = selectionMarker(marked) + " " + line
		}
		// A text-cell background change can erase out-of-band Sixel.
		// The attachment label carries the selection color.
		lines[i] = paintRow(line, panelWidth, selected && !m.attachmentHits[row].preview, m.hover.indexOf(chatHistoryRow) == row && !m.attachmentHits[row].preview)
	}
	return lines
}

func (m *GoogleChat) selectedHistoryItem() (chatHistoryItem, bool) {
	if m.historySelected < 0 || m.historySelected >= len(m.historyItems) {
		return chatHistoryItem{}, false
	}
	return m.historyItems[m.historySelected], true
}

func (m *GoogleChat) restoreHistorySelection(key chatHistoryKey) {
	for i, item := range m.historyItems {
		if item.key == key {
			m.historySelected = i
			return
		}
	}
	m.historySelected = min(m.historySelected, len(m.historyItems)-1)
}

func (m *GoogleChat) focusHistory() {
	if _, ok := m.selectedHistoryItem(); !ok {
		m.selectLastVisibleHistoryItem()
	}
	m.keepHistorySelectionVisible(false)
}

func (m *GoogleChat) selectLastVisibleHistoryItem() {
	bottom := m.body.YOffset() + m.body.Height()
	m.historySelected = sort.Search(len(m.historyItems), func(i int) bool {
		return m.historyItems[i].first >= bottom
	}) - 1
}

func (m *GoogleChat) followingHistoryTail() bool {
	return m.composeFocus != chatHistoryFocus && m.body.AtBottom()
}

func (m *GoogleChat) selectedHistoryEndVisible() bool {
	item, ok := m.selectedHistoryItem()
	top := m.body.YOffset()
	return m.composeFocus == chatHistoryFocus && ok && item.end > top && item.end <= top+m.body.Height()
}

func (m *GoogleChat) keepHistorySelectionVisible(keepEnd bool) {
	if m.composeFocus != chatHistoryFocus {
		return
	}
	item, ok := m.selectedHistoryItem()
	if !ok {
		return
	}
	top, height := m.body.YOffset(), m.body.Height()
	fits := item.end-item.first <= height
	switch {
	case keepEnd && !fits && (item.end <= top || item.end > top+height):
		m.body.SetYOffset(item.end - height)
	case fits && item.first < top || item.end <= top:
		m.body.SetYOffset(item.first)
	case fits && item.end > top+height:
		m.body.SetYOffset(item.end - height)
	case item.first >= top+height:
		m.body.SetYOffset(item.first - height + 1)
	}
}

func (m *GoogleChat) moveHistorySelection(delta int) {
	m.readLimit = time.Time{}
	if len(m.historyItems) == 0 {
		return
	}
	if m.historySelected < 0 {
		m.focusHistory()
		m.readVisibleHistory()
		return
	}
	m.historySelected = max(0, min(m.historySelected+delta, len(m.historyItems)-1))
	m.keepHistorySelectionVisible(delta > 0 && m.historySelected == len(m.historyItems)-1)
	m.readVisibleHistory()
}

func (m *GoogleChat) scrollHistory(msg tea.Msg) {
	m.readLimit = time.Time{}
	m.body, _ = m.body.Update(msg)
	if m.composeFocus == chatHistoryFocus {
		item, ok := m.selectedHistoryItem()
		top := m.body.YOffset()
		if !ok || item.end <= top || item.first >= top+m.body.Height() {
			m.selectLastVisibleHistoryItem()
		}
		m.readVisibleHistory()
	}
}

func (m *GoogleChat) selectHistoryRow(row int) bool {
	index := sort.Search(len(m.historyItems), func(i int) bool {
		return m.historyItems[i].end > row
	})
	if index == len(m.historyItems) || row < m.historyItems[index].first {
		return false
	}
	m.historySelected = index
	m.readLimit = time.Time{}
	m.focusCompose(chatHistoryFocus)
	return true
}

func (m *GoogleChat) openHistoryAttachments() tea.Cmd {
	item, ok := m.selectedHistoryItem()
	if !ok {
		return nil
	}
	switch len(item.files) {
	case 0:
		return nil
	case 1:
		return m.openHistoryFile(item.files[0])
	default:
		m.attachmentDialog = &chatAttachmentDialog{files: item.files}
		return nil
	}
}

func (m *GoogleChat) openHistoryFile(file googlechat.Attachment) tea.Cmd {
	m.attachmentDialog = &chatAttachmentDialog{files: []googlechat.Attachment{file}}
	return m.openChatFile(m.attachmentDialog, file)
}
