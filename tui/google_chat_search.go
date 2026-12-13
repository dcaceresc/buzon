package tui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
	overlay "github.com/floatpane/bubble-overlay"
)

type chatMessageSearch struct {
	options  googlechat.SearchOptions
	mentions bool
	input    textinput.Model
	cancel   context.CancelFunc
	query    string
	space    string
	labels   map[string]string
	results  googlechat.Page[googlechat.Message]
	selected int
	loading  bool
	err      error
}

func (m *GoogleChat) openMessageSearch() tea.Cmd {
	m.closeMessageSearch()
	input := textinput.New()
	input.Prompt = ""
	input.Placeholder = t("google_chat.search_messages")
	input.CharLimit = 300
	input.SetStyles(ThemedTextInputStyles())
	input.SetVirtualCursor(false)
	cmd := input.Focus()
	m.search = &chatMessageSearch{input: input, options: m.searchOptions, labels: make(map[string]string)}
	for _, space := range m.spaces.Items {
		m.search.labels[space.Name] = m.spaceTitle(space)
	}
	return cmd
}

func (m *GoogleChat) closeMessageSearch() {
	if m.search != nil && m.search.cancel != nil {
		m.search.cancel()
	}
	m.search = nil
}

func (m *GoogleChat) handleMessageSearch(msg tea.Msg) tea.Cmd {
	s := m.search
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "tab":
			if m.room != nil {
				if s.space == "" {
					s.space = m.room.Name
				} else {
					s.space = ""
				}
				m.resetMessageSearch(s)
			}
			return nil
		case "enter":
			text := strings.TrimSpace(s.input.Value())
			if text == "" && !s.mentions && s.options == (googlechat.SearchOptions{}) || s.loading {
				return nil
			}
			if s.query != text || s.err != nil || len(s.results.Items) == 0 {
				return m.fetchMessageSearch(s, text, "")
			}
			result := s.results.Items[s.selected]
			return m.openChatTarget(googlechat.Notification{
				AccountID: m.service.Account().ID, Space: googlechat.MessageSpace(result.Name),
				Message: result.Name, Created: result.CreateTime,
			})
		case "up", "down":
			delta := 1
			if key.String() == "up" {
				delta = -1
			}
			s.selected = min(max(0, s.selected+delta), max(0, len(s.results.Items)-1))
			return nil
		case "ctrl+n":
			if !s.loading && s.results.Next != "" {
				return m.fetchMessageSearch(s, s.query, s.results.Next)
			}
			return nil
		}
	}
	old := s.input.Value()
	var cmd tea.Cmd
	s.input, cmd = s.input.Update(msg)
	if s.input.Value() != old {
		m.resetMessageSearch(s)
	}
	return cmd
}

func (m *GoogleChat) resetMessageSearch(s *chatMessageSearch) {
	if s.cancel != nil {
		s.cancel()
	}
	s.query, s.loading, s.err, s.selected = "", false, nil, 0
	s.results = googlechat.Page[googlechat.Message]{}
}

func (m *GoogleChat) fetchMessageSearch(s *chatMessageSearch, query, page string) tea.Cmd {
	ctx, cancel := context.WithCancel(m.ctx)
	s.cancel, s.query, s.loading, s.err = cancel, query, true, nil
	service, scope, options := m.service, s.space, s.options
	options.MentionsMe = s.mentions
	return func() tea.Msg {
		results, err := service.SearchMessagesWithOptions(ctx, query, scope, page, options)
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if ctx.Err() != nil || m.search != s || m.service != service {
				return nil
			}
			cancel()
			s.loading, s.err = false, err
			if err != nil {
				return nil
			}
			if page == "" {
				s.results, s.selected = results, 0
			} else {
				first := len(s.results.Items)
				for _, item := range results.Items {
					if !slices.ContainsFunc(s.results.Items, func(existing googlechat.Message) bool { return existing.Name == item.Name }) {
						s.results.Items = append(s.results.Items, item)
					}
				}
				if len(s.results.Items) > first {
					s.selected = first
				}
				s.results.Next = results.Next
			}
			if page != "" && results.Next == page {
				s.results.Next = ""
			}
			return m.loadSearchSpaceLabels(s, results.Items)
		}}
	}
}

func (m *GoogleChat) loadSearchSpaceLabels(s *chatMessageSearch, messages []googlechat.Message) tea.Cmd {
	var names []string
	for _, msg := range messages {
		name := googlechat.MessageSpace(msg.Name)
		if _, known := s.labels[name]; !known && name != "" {
			s.labels[name] = t("google_chat.group")
			names = append(names, name)
		}
	}
	if len(names) == 0 {
		return nil
	}
	service, ctx := m.service, m.ctx
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		var spaces []googlechat.Space
		for _, name := range names {
			if ctx.Err() != nil {
				break
			}
			if space, err := service.Space(ctx, name); err == nil {
				spaces = append(spaces, space)
			}
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			if m.search == s && m.service == service {
				for _, space := range spaces {
					s.labels[space.Name] = m.spaceTitle(space)
				}
			}
			return nil
		}}
	}
}

func (m *GoogleChat) renderMessageSearch(base tea.View) tea.View {
	s := m.search
	scope := t("google_chat.search_all")
	if s.space != "" && m.room != nil {
		scope = m.spaceTitle(*m.room)
	}
	if m.room != nil {
		scope = "Tab · " + scope
	}
	w, h := min(searchBoxMaxWidth, m.width), min(m.height, 5+min(searchMaxResults, len(s.results.Items)))
	panel := Panel{Title: t("google_chat.search_messages"), Info: scope, Width: w, Height: h, Focused: true, PadX: searchPadX}
	if s.options != (googlechat.SearchOptions{}) {
		panel.Title = t("google_chat.search_filters")
	}
	if s.mentions {
		panel.Title = t("google_chat.mentions")
	}
	x, y, width, height := panel.Inner()
	s.input.SetWidth(max(1, width))
	panel.Lines = []string{s.input.View()}
	if height >= 3 {
		panel.Lines = []string{"", s.input.View()}
		y++
		if len(s.results.Items) > 0 {
			panel.Dividers = []int{2}
			panel.Lines = append(panel.Lines, "")
		}
	}
	status := ""
	switch {
	case s.loading:
		status = t("google_chat.loading")
	case s.err != nil:
		status = chatErrorText(s.err)
	case s.query != "" && len(s.results.Items) == 0:
		status = t("google_chat.search_empty")
	}
	if status != "" && height >= 2 {
		panel.Lines = append(panel.Lines, inboxFit(status, width))
	}
	rows := max(0, height-len(panel.Lines))
	start := max(0, s.selected-rows+1)
	for i := start; i < min(len(s.results.Items), start+rows); i++ {
		msg := s.results.Items[i]
		sender := chatUserLabel(msg.Sender)
		if sender == "" {
			sender = t("google_chat.unknown_sender")
		}
		snippet := strings.Join(strings.Fields(chatText(msg.Text, false)), " ")
		if snippet == "" && len(chatMessageFiles(msg)) != 0 {
			snippet = t("google_chat.received_files")
		}
		label := fmt.Sprintf("%s · %s · %s · %s", sender, s.labels[googlechat.MessageSpace(msg.Name)], msg.CreateTime.Local().Format("2006-01-02 15:04"), snippet)
		panel.Lines = append(panel.Lines, paintRow(selectionMarker(s.selected == i)+inboxFit(label, width-1), width, s.selected == i, false))
	}
	hint := fmt.Sprintf(t("google_chat.search_hint"), cancelKey())
	if s.results.Next != "" {
		hint += " · Ctrl+N " + t("google_chat.more")
	}
	panel.Footer = hint
	result := tea.NewView(overlay.Center(base.Content, panel.Render(), m.width, m.height))
	if cursor := s.input.Cursor(); cursor != nil && height > 0 && cursor.Position.X < width {
		cursor.Position.X += x + (m.width-w)/2
		cursor.Position.Y += y + (m.height-h)/2
		result.Cursor = cursor
	}
	return result
}
