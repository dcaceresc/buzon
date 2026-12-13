package tui

import tea "charm.land/bubbletea/v2"

type chatHoverKind int

const (
	chatNone chatHoverKind = iota
	chatTab
	chatHint
	chatListRow
	chatHistoryRow
	chatButton
	chatListBar
	chatHistoryBar
)

type chatHover struct {
	kind  chatHoverKind
	index int
}

func (h chatHover) indexOf(kind chatHoverKind) int {
	if h.kind == kind {
		return h.index
	}
	return -1
}

func (m *GoogleChat) Hover(x, y int) bool {
	if m.exitDialog != nil {
		return m.exitDialog.Hover(x, y)
	}
	before := m.hover
	m.hover = m.targetAt(x, y)
	return before != m.hover
}

func (m *GoogleChat) PointerShape() string {
	if m.exitDialog != nil {
		return m.exitDialog.PointerShape()
	}
	if m.hover.kind != chatNone {
		return "pointer"
	}
	return ""
}

func (m *GoogleChat) targetAt(x, y int) chatHover {
	if x < 0 || y < 0 || m.setup != nil || m.actionPrompt != nil || m.actionBusy || m.search != nil || m.emoji != nil || m.attachmentDialog != nil || m.reactionPeople != nil || m.sending {
		return chatHover{}
	}
	if !m.filtering && y == 0 && m.accountBarRows() > 0 {
		_, tabs := m.chatTabSpans()
		for i, tab := range tabs {
			if x >= tab.x0 && x < tab.x1 {
				return chatHover{chatTab, i}
			}
		}
		return chatHover{}
	}
	if y == m.height-1 && m.footerRows() > 0 {
		_, hits := m.footer()
		if i := hintAt(hits, x); i >= 0 && hits[i].Press != "" {
			return chatHover{chatHint, i}
		}
		return chatHover{}
	}
	if m.filtering || m.loading || m.service == nil {
		return chatHover{}
	}
	if m.listVisible() {
		panel := m.listPanel()
		panel.Scroll = &m.listScroll
		left, top, width, height := panel.Inner()
		if m.filter.Value() != "" {
			top++
			height--
			panel.ScrollTop = 1
		}
		if row, ok := panel.HitScrollbar(x, y-m.accountBarRows()); ok {
			return chatHover{chatListBar, row}
		}
		offset := y - m.accountBarRows() - top
		index := m.listOffset(height) + offset
		if x >= left && x < left+width && offset >= 0 && offset < height && index < len(m.conversationRows()) {
			return chatHover{chatListRow, index}
		}
	}
	if !m.conversationVisible() {
		return chatHover{}
	}
	history := m.historyPanel()
	history.Scroll = &m.historyScroll
	if row, ok := history.HitScrollbar(x-m.width+history.Width, y-m.accountBarRows()-m.listRowsAboveHistory()); ok {
		return chatHover{chatHistoryBar, row}
	}
	if row, ok := m.historyRowAt(x, y); ok && row < m.body.TotalLineCount() && m.err == nil {
		return chatHover{chatHistoryRow, row}
	}
	panel := m.composePanel()
	left, top, width, rows := panel.Inner()
	if rows > 1 && y == m.accountBarRows()+history.Height+top+rows-1 {
		_, buttons := m.composeButtons(width)
		local := x - m.width + panel.Width - left
		for _, button := range buttons {
			if local >= button.x0 && local < button.x1 {
				return chatHover{chatButton, int(button.focus)}
			}
		}
	}
	return chatHover{}
}

func (m *GoogleChat) handleScrollbar(msg tea.Msg) bool {
	switch event := msg.(type) {
	case tea.MouseClickMsg:
		if event.Button != tea.MouseLeft {
			return false
		}
		hit := m.targetAt(event.X, event.Y)
		switch hit.kind {
		case chatListBar:
			m.scrollToList(m.listScroll.Press(hit.index))
		case chatHistoryBar:
			m.scrollToHistory(m.historyScroll.Press(hit.index))
		default:
			return false
		}
	case tea.MouseMotionMsg:
		if m.listScroll.Dragging() {
			top, _ := m.listPanel().ScrollTrack()
			if m.filter.Value() != "" {
				top++
			}
			offset := m.listScroll.Drag(event.Y - m.accountBarRows() - top)
			m.scrollToList(offset)
		} else if m.historyScroll.Dragging() {
			top, _ := m.historyPanel().ScrollTrack()
			m.scrollToHistory(m.historyScroll.Drag(event.Y - m.accountBarRows() - m.listRowsAboveHistory() - top))
		} else {
			return false
		}
	case tea.MouseReleaseMsg:
		m.listScroll.Release()
		m.historyScroll.Release()
	default:
		return false
	}
	return true
}

func (m *GoogleChat) scrollToList(offset int) {
	if offset != m.listOffset(m.listScroll.Visible) {
		m.selected = min(max(0, len(m.conversationRows())-1), offset+max(0, m.listScroll.Visible-1))
	}
}

func (m *GoogleChat) scrollToHistory(offset int) {
	m.body.SetYOffset(offset)
	if m.composeFocus == chatHistoryFocus {
		m.selectLastVisibleHistoryItem()
		m.readVisibleHistory()
	}
}
