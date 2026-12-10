package tui

import (
	_ "embed"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	overlay "github.com/floatpane/bubble-overlay"
	shortcode "github.com/floatpane/go-emoji-shortcode"
)

//go:embed data/emoji-groups.txt
var emojiGroupsData string

type emojiChoice = shortcode.Match

type emojiCategory struct {
	label, icon string
	emojis      []emojiChoice
}

type chatEmojiPicker struct {
	query           textinput.Model
	group, selected int
	groups          []emojiCategory
	results         []emojiChoice
	categoryFocused bool
	reactionMessage string
}

const emojiCellWidth = 4

var emojiShortcodes = shortcode.All()
var emojiGroups = loadEmojiGroups()

func emojiKey(glyph string) string { return strings.ReplaceAll(glyph, "\uFE0F", "") }

func loadEmojiGroups() []emojiCategory {
	names := make(map[string]string, len(emojiShortcodes))
	for _, match := range emojiShortcodes {
		key := emojiKey(match.Emoji)
		if names[key] == "" {
			names[key] = match.Code
		}
	}
	groups := []emojiCategory{
		{label: "smileys", icon: "😀"},
		{label: "people", icon: "👋"},
		{label: "nature", icon: "🐻"},
		{label: "food", icon: "🍎"},
		{label: "travel", icon: "🚗"},
		{label: "activities", icon: "⚽"},
		{label: "objects", icon: "💡"},
		{label: "symbols", icon: "❤️"},
		{label: "flags", icon: "🏁"},
	}
	i := 0
	for line := range strings.SplitSeq(emojiGroupsData, "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		_, glyphs, _ := strings.Cut(line, "\t")
		for _, glyph := range strings.Fields(glyphs) {
			groups[i].emojis = append(groups[i].emojis, emojiChoice{Emoji: glyph, Code: names[emojiKey(glyph)]})
		}
		i++
	}
	return groups
}

func (m *GoogleChat) openEmojiPicker() {
	input := textinput.New()
	input.Prompt = ""
	input.Placeholder = t("google_chat.emoji_search")
	input.SetStyles(ThemedTextInputStyles())
	input.SetVirtualCursor(false)
	groups := append([]emojiCategory{{label: "recent", icon: "🕒", emojis: m.emojiRecent}}, emojiGroups...)
	group := 0
	if len(m.emojiRecent) == 0 {
		group = 1
	}
	m.emoji = &chatEmojiPicker{query: input, groups: groups, group: group}
}

func (p *chatEmojiPicker) selectGroup(index int) {
	p.group = (index + len(p.groups)) % len(p.groups)
	p.query.SetValue("")
	p.query.Blur()
	p.filter()
}

func (p *chatEmojiPicker) choices() []emojiChoice {
	if p.searchTerm() == "" {
		return p.groups[p.group].emojis
	}
	return p.results
}

func (p *chatEmojiPicker) searchTerm() string {
	return strings.ToLower(strings.Trim(strings.TrimSpace(p.query.Value()), ":"))
}

func (p *chatEmojiPicker) filter() {
	query := p.searchTerm()
	p.selected = 0
	if query == "" {
		p.results = nil
		return
	}
	p.results = shortcode.Suggest(query)
	if len(p.results) == 0 {
		for _, match := range emojiShortcodes {
			if match.Emoji == query || strings.Contains(match.Code, query) {
				p.results = append(p.results, match)
			}
		}
	}
}

func (m *GoogleChat) handleEmojiPicker(msg tea.Msg) tea.Cmd {
	p := m.emoji
	layout := m.emojiLayout()
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "tab":
			p.selectGroup(p.group + 1)
			p.categoryFocused = len(p.choices()) == 0
			return nil
		case "shift+tab":
			p.selectGroup(p.group - 1)
			p.categoryFocused = len(p.choices()) == 0
			return nil
		case "up":
			if p.categoryFocused {
				p.categoryFocused = false
				p.query.Focus()
			} else if p.selected == 0 || len(p.choices()) > layout.columns && p.selected < layout.columns {
				p.categoryFocused = true
				p.query.Blur()
			} else {
				p.move(-layout.columns, true)
			}
			return nil
		case "down":
			if p.categoryFocused {
				p.focusGrid()
			} else {
				p.move(layout.columns, true)
			}
			return nil
		case "left", "right":
			delta := 1
			if msg.String() == "left" {
				delta = -1
			}
			if p.categoryFocused {
				p.selectGroup(p.group + delta)
			} else {
				p.move(delta, false)
			}
			return nil
		case "enter":
			if p.categoryFocused {
				p.focusGrid()
			} else {
				return m.chooseEmoji()
			}
			return nil
		}
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft {
			return m.clickEmojiPicker(layout, msg.X, msg.Y)
		}
		return nil
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			p.move(-layout.columns, true)
		case tea.MouseWheelDown:
			p.move(layout.columns, true)
		}
		return nil
	case tea.PasteMsg:
	default:
		return nil
	}
	before := p.query.Value()
	p.categoryFocused = false
	if !p.query.Focused() {
		p.query.Focus()
	}
	var cmd tea.Cmd
	p.query, cmd = p.query.Update(msg)
	if p.query.Value() != before {
		p.filter()
	}
	return cmd
}

func (p *chatEmojiPicker) focusGrid() {
	if len(p.choices()) > 0 {
		p.categoryFocused = false
		p.query.Blur()
	}
}

func (p *chatEmojiPicker) move(delta int, vertical bool) {
	p.focusGrid()
	count := len(p.choices())
	// A single short row, common for Recientes and filtered results,
	// can also be traversed with Up and Down.
	if vertical && count <= max(delta, -delta) {
		delta /= max(delta, -delta)
	}
	p.selected = min(max(0, p.selected+delta), max(0, count-1))
}

func (m *GoogleChat) clickEmojiPicker(layout chatEmojiLayout, x, y int) tea.Cmd {
	innerX, innerY, _, _ := layout.panel.Inner()
	columnX := x - layout.left - innerX
	rowY := y - layout.top - innerY
	if columnX < 0 || columnX >= layout.columns*emojiCellWidth {
		return nil
	}
	column := columnX / emojiCellWidth
	if rowY == 0 {
		m.emoji.categoryFocused = false
		m.emoji.query.Focus()
		return nil
	}
	if rowY == 1 && column < layout.tabs {
		m.emoji.selectGroup(layout.firstTab + column)
		m.emoji.categoryFocused = true
		return nil
	}
	if rowY < 2 || rowY >= 2+layout.gridRows {
		return nil
	}
	index := layout.firstItem + (rowY-2)*layout.columns + column
	if index < len(m.emoji.choices()) {
		m.emoji.selected = index
		return m.chooseEmoji()
	}
	return nil
}

func (m *GoogleChat) chooseEmoji() tea.Cmd {
	if len(m.emoji.choices()) == 0 {
		return nil
	}
	choice := m.emoji.choices()[m.emoji.selected]
	reactionMessage := m.emoji.reactionMessage
	recent := slices.DeleteFunc(m.emojiRecent, func(previous emojiChoice) bool {
		return emojiKey(previous.Emoji) == emojiKey(choice.Emoji)
	})
	m.emojiRecent = append([]emojiChoice{choice}, recent[:min(len(recent), 23)]...)
	m.emoji = nil
	if reactionMessage != "" {
		return m.addChatReaction(reactionMessage, choice.Emoji)
	}
	m.focusCompose(chatEditor)
	m.editor.InsertString(choice.Emoji)
	return nil
}

type chatEmojiLayout struct {
	panel                        Panel
	left, top                    int
	columns, gridRows, firstItem int
	firstTab, tabs               int
}

func (m *GoogleChat) emojiLayout() chatEmojiLayout {
	p := m.emoji
	composer := m.composePanel()
	x, y, width, rows := composer.Inner()
	anchorX := m.width - composer.Width + x
	anchorY := m.accountBarRows() + m.historyPanel().Height + y + max(0, rows-1)
	_, spans := m.composeButtons(width)
	for _, span := range spans {
		if span.focus == chatEmojiButton {
			anchorX += (span.x0 + span.x1) / 2
			break
		}
	}
	panel := Panel{
		Title: t("google_chat.emoji"), Info: t("google_chat.emoji_group_" + p.groups[p.group].label),
		Width: min(48, m.width), Height: min(14, max(1, anchorY)),
		PadX: 1, Focused: true,
	}
	if p.reactionMessage != "" {
		panel.Title = t("google_chat.add_reaction")
	}
	_, _, innerWidth, innerHeight := panel.Inner()
	columns := max(1, innerWidth/emojiCellWidth)
	gridRows := max(0, innerHeight-3)
	tabs := min(columns, len(p.groups))
	return chatEmojiLayout{
		panel:   panel,
		left:    min(max(0, anchorX-panel.Width/2), max(0, m.width-panel.Width)),
		top:     max(0, anchorY-panel.Height),
		columns: columns, gridRows: gridRows,
		firstItem: max(0, p.selected/columns-max(0, gridRows-1)) * columns,
		firstTab:  max(0, p.group-tabs+1), tabs: tabs,
	}
}

func (m *GoogleChat) renderEmojiPicker(screen tea.View) tea.View {
	p := m.emoji
	choices := p.choices()
	layout := m.emojiLayout()
	panel := layout.panel
	x, y, width, rows := panel.Inner()
	p.query.SetWidth(max(1, width))
	panel.Lines = []string{p.query.View()}

	var tabs strings.Builder
	for index := layout.firstTab; index < layout.firstTab+layout.tabs; index++ {
		marker := " "
		if index == p.group && p.categoryFocused {
			marker = "›"
		}
		tabs.WriteString(paintRow(marker+p.groups[index].icon, emojiCellWidth, index == p.group, false))
	}
	panel.Lines = append(panel.Lines, tabs.String())

	for row := 0; row < layout.gridRows; row++ {
		var line strings.Builder
		first := layout.firstItem + row*layout.columns
		for idx := first; idx < min(len(choices), first+layout.columns); idx++ {
			marker := " "
			selected := idx == p.selected && !p.categoryFocused
			if selected {
				marker = "›"
			}
			line.WriteString(paintRow(marker+choices[idx].Emoji, emojiCellWidth, selected, false))
		}
		if row == 0 && len(choices) == 0 {
			key := "google_chat.emoji_empty"
			if p.groups[p.group].label == "recent" && p.searchTerm() == "" {
				key = "google_chat.emoji_recent_empty"
			}
			line.WriteString(t(key))
		}
		panel.Lines = append(panel.Lines, line.String())
	}
	footer := t("google_chat.emoji_grid_keys")
	if p.reactionMessage != "" {
		footer = t("google_chat.reaction_grid_keys")
	}
	if p.categoryFocused {
		footer = t("google_chat.emoji_category_keys")
	} else if len(choices) > 0 && choices[p.selected].Code != "" {
		footer = ":" + choices[p.selected].Code + ":  " + footer
	}
	panel.Lines = append(panel.Lines, footer)
	screen.Content = overlay.Block(screen.Content, strings.Split(panel.Render(), "\n"), layout.top, layout.left)
	if cursor := p.query.Cursor(); cursor != nil && rows > 0 && cursor.Position.X < width {
		cursor.Position.X += layout.left + x
		cursor.Position.Y += layout.top + y
		screen.Cursor = cursor
	}
	return screen
}
