package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/daemonclient"
	"github.com/dcaceresc/buzon/daemonrpc"
	"github.com/google/uuid"
)

type OpenGoogleChatMsg struct{}

type GoogleChatResult struct {
	view  *GoogleChat
	apply func() tea.Cmd
}

type chatWatch struct {
	ctx     context.Context
	cancel  context.CancelFunc
	updates chan []googlechat.Message
}

type chatDraft struct {
	text          string
	lastSubmitted string
	requestID     string
}

// GoogleChat reads and sends text over a single OAuth connection.
type GoogleChat struct {
	ctx              context.Context
	cancel           context.CancelFunc
	service          *googlechat.Service
	spaces           googlechat.Page[googlechat.Space]
	messages         googlechat.Page[googlechat.Message]
	selected         int
	room             *googlechat.Space
	self             string
	useDaemon        bool
	watch            *chatWatch
	openedAt         time.Time
	body             viewport.Model
	editor           textarea.Model
	drafts           map[string]chatDraft
	sending          bool
	sendError        error
	width, height    int
	loading          bool
	waitingForGoogle bool
	err              error
}

func NewGoogleChat() *GoogleChat {
	ctx, cancel := context.WithCancel(context.Background())
	body := viewport.New()
	editor := textarea.New()
	editor.Placeholder = t("google_chat.compose_placeholder")
	editor.Prompt = ""
	editor.ShowLineNumbers = false
	editor.SetStyles(ThemedTextAreaStyles())
	editor.SetVirtualCursor(false)
	editor.CharLimit = 32000
	return &GoogleChat{ctx: ctx, cancel: cancel, body: body, editor: editor, drafts: make(map[string]chatDraft)}
}

func (m *GoogleChat) Init(autoAuthorize, useDaemon bool) tea.Cmd {
	m.loading = true
	m.useDaemon = useDaemon
	return func() tea.Msg {
		service, err := googlechat.Open(m.ctx)
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.loading = false
			m.service, m.err = service, err
			if err == nil {
				if autoAuthorize && service.NeedsAuthorization() {
					return m.authorize()
				}
				if service.Connected() {
					return m.loadSpaces("")
				}
			}
			return nil
		}}
	}
}

func (m *GoogleChat) Close() { m.cancel() }

func (m *GoogleChat) IsComposing() bool { return m.editor.Focused() }

func (m *GoogleChat) Back() bool {
	if m.editor.Focused() {
		if !m.sending {
			m.leaveEditor()
		}
		return true
	}
	if m.room == nil || m.loading {
		return false
	}
	m.stopWatch()
	m.room = nil
	m.err = nil
	m.messages = googlechat.Page[googlechat.Message]{}
	return true
}

func (m *GoogleChat) Resize(width, height int) {
	m.width, m.height = width, height
	m.resizeHistory()
}

func (m *GoogleChat) loadSpaces(page string) tea.Cmd {
	m.loading, m.err = true, nil
	return func() tea.Msg {
		spaces, err := m.service.Spaces(m.ctx, page)
		var self string
		if err == nil {
			ctx, cancel := context.WithTimeout(m.ctx, 3*time.Second)
			self = m.service.CurrentUser(ctx)
			cancel()
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.loading, m.err = false, err
			if err == nil {
				m.spaces = spaces
				m.self = self
				m.selected = 0
			}
			return nil
		}}
	}
}

func (m *GoogleChat) loadMessages(page string) tea.Cmd {
	m.loading, m.err = true, nil
	room := m.room.Name
	return func() tea.Msg {
		messages, err := m.service.Messages(m.ctx, room, page)
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.loading, m.err = false, err
			if err != nil {
				return nil
			}
			initial := m.watch == nil && len(m.messages.Items) == 0
			if initial || page != "" {
				m.messages.Next = messages.Next
			}
			m.applyMessages(messages.Items, page != "", initial)
			return m.startWatch()
		}}
	}
}

func (m *GoogleChat) startWatch() tea.Cmd {
	if m.watch != nil || m.room == nil || m.service == nil {
		return nil
	}
	ctx, cancel := context.WithCancel(m.ctx)
	watch := &chatWatch{ctx: ctx, cancel: cancel, updates: make(chan []googlechat.Message, 8)}
	m.watch = watch
	last := m.openedAt
	if len(m.messages.Items) > 0 {
		newest := m.messages.Items[len(m.messages.Items)-1].CreateTime
		if !newest.IsZero() {
			last = newest
		}
	}
	args := daemonrpc.WatchGoogleChatParams{ClientPath: m.service.ClientFile(), Space: m.room.Name, Since: last}
	useDaemon := m.useDaemon
	go func() {
		defer close(watch.updates)
		emit := func(messages []googlechat.Message) bool {
			select {
			case watch.updates <- messages:
				for _, message := range messages {
					if message.CreateTime.After(last) {
						last = message.CreateTime
					}
				}
				return true
			case <-ctx.Done():
				return false
			}
		}
		if useDaemon {
			daemonclient.WatchGoogleChat(ctx, args, emit)
		}
		if ctx.Err() != nil {
			return
		}
		service, err := googlechat.OpenPath(ctx, args.ClientPath)
		if err == nil {
			service.Watch(ctx, args.Space, last, emit)
		}
	}()
	return m.awaitWatch(watch)
}

func (m *GoogleChat) awaitWatch(watch *chatWatch) tea.Cmd {
	return func() tea.Msg {
		select {
		case <-watch.ctx.Done():
			return nil
		case messages, ok := <-watch.updates:
			return GoogleChatResult{view: m, apply: func() tea.Cmd {
				if m.watch != watch {
					return nil
				}
				if !ok {
					m.stopWatch()
					return nil
				}
				m.applyMessages(messages, false, false)
				return m.awaitWatch(watch)
			}}
		}
	}
}

func (m *GoogleChat) stopWatch() {
	if m.watch != nil {
		m.watch.cancel()
		m.watch = nil
	}
}

func (m *GoogleChat) applyMessages(incoming []googlechat.Message, older, forceBottom bool) {
	atBottom := m.body.AtBottom()
	offset, previousRows := m.body.YOffset(), m.body.TotalLineCount()
	m.messages.Items = mergeChatMessages(m.messages.Items, incoming)
	m.renderMessages()
	switch {
	case forceBottom || !older && atBottom:
		m.body.GotoBottom()
	case older:
		m.body.SetYOffset(offset + max(0, m.body.TotalLineCount()-previousRows))
	default:
		m.body.SetYOffset(offset)
	}
}

func mergeChatMessages(existing, incoming []googlechat.Message) []googlechat.Message {
	names := make(map[string]int, len(existing)+len(incoming))
	merged := make([]googlechat.Message, 0, len(existing)+len(incoming))
	for _, batch := range [][]googlechat.Message{existing, incoming} {
		for _, message := range batch {
			if index, found := names[message.Name]; message.Name != "" && found {
				message.LocalAuthor = message.LocalAuthor || merged[index].LocalAuthor
				merged[index] = message
				continue
			}
			if message.Name != "" {
				names[message.Name] = len(merged)
			}
			merged = append(merged, message)
		}
	}
	slices.SortStableFunc(merged, func(a, b googlechat.Message) int { return a.CreateTime.Compare(b.CreateTime) })
	return merged
}

func (m *GoogleChat) authorize() tea.Cmd {
	m.stopWatch()
	if m.editor.Focused() {
		m.leaveEditor()
	}
	m.loading, m.waitingForGoogle, m.err = true, true, nil
	returnText := t("google_chat.return_to_app")
	return func() tea.Msg {
		err := m.service.Authorize(m.ctx, returnText)
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.loading, m.waitingForGoogle, m.err = false, false, err
			if err == nil {
				m.room = nil
				m.self = ""
				m.messages = googlechat.Page[googlechat.Message]{}
				return m.loadSpaces("")
			}
			if m.service.Connected() && len(m.spaces.Items) == 0 {
				return m.loadSpaces("")
			}
			return m.startWatch()
		}}
	}
}

func (m *GoogleChat) disconnect() tea.Cmd {
	m.stopWatch()
	m.loading, m.err = true, nil
	return func() tea.Msg {
		err := m.service.Disconnect()
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.loading, m.err = false, err
			if err == nil {
				clear(m.drafts)
				m.spaces = googlechat.Page[googlechat.Space]{}
				m.messages = googlechat.Page[googlechat.Message]{}
				m.room = nil
				m.self = ""
				return nil
			}
			return m.startWatch()
		}}
	}
}

func (m *GoogleChat) Handle(msg tea.Msg) tea.Cmd {
	if result, ok := msg.(GoogleChatResult); ok {
		if result.view == m {
			return result.apply()
		}
		return nil
	}
	if m.sending {
		return nil
	}
	if click, ok := msg.(tea.MouseClickMsg); ok && click.Button == tea.MouseLeft {
		if click.Y == m.height-1 && m.footerRows() > 0 {
			_, hits := m.footer()
			if i := hintAt(hits, click.X); i >= 0 {
				return hintPressCmd(hits[i].Press)
			}
		}
		if !m.loading && m.listVisible() {
			panel := m.listPanel()
			x, y, width, height := panel.Inner()
			index := m.listOffset(height) + click.Y - y
			if click.X >= x && click.X < x+width && click.Y >= y && click.Y < y+height && index < len(m.spaces.Items) {
				m.selected = index
				return m.openSpace()
			}
		}
	}
	if m.loading || m.service == nil {
		return nil
	}
	if m.editor.Focused() {
		if key, ok := msg.(tea.KeyPressMsg); ok {
			switch key.String() {
			case "ctrl+s":
				return m.sendMessage()
			case "ctrl+o":
				return m.authorize()
			}
		}
		var cmd tea.Cmd
		m.editor, cmd = m.editor.Update(msg)
		return cmd
	}
	if wheel, ok := msg.(tea.MouseWheelMsg); ok && m.listVisible() && (m.room == nil || wheel.X < m.listPanel().Width) {
		switch wheel.Button {
		case tea.MouseWheelUp:
			m.moveSelection(-inboxWheelRows)
		case tea.MouseWheelDown:
			m.moveSelection(inboxWheelRows)
		}
		return nil
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "c":
			return m.authorize()
		case "i":
			if m.room != nil && m.service.Connected() {
				return m.beginCompose()
			}
		case "d":
			if m.service.Connected() {
				return m.disconnect()
			}
		case "r":
			if !m.service.Connected() {
				return nil
			}
			if m.room == nil {
				return m.loadSpaces("")
			}
			return m.loadMessages("")
		case "n":
			if m.room == nil && m.spaces.Next != "" {
				return m.loadSpaces(m.spaces.Next)
			}
			if m.room != nil && m.messages.Next != "" {
				return m.loadMessages(m.messages.Next)
			}
		case "enter":
			if m.room == nil && len(m.spaces.Items) != 0 {
				return m.openSpace()
			}
		}
		if m.room == nil {
			switch key.String() {
			case "up", "k":
				m.moveSelection(-1)
			case "down", "j":
				m.moveSelection(1)
			}
			return nil
		}
	}
	if m.room != nil {
		var cmd tea.Cmd
		m.body, cmd = m.body.Update(msg)
		return cmd
	}
	return nil
}

func (m *GoogleChat) openSpace() tea.Cmd {
	m.stopWatch()
	if m.editor.Focused() {
		m.leaveEditor()
	}
	space := m.spaces.Items[m.selected]
	m.room = &space
	m.openedAt = time.Now()
	m.messages = googlechat.Page[googlechat.Message]{}
	m.body.SetContent("")
	return m.loadMessages("")
}

func (m *GoogleChat) beginCompose() tea.Cmd {
	m.sendError = nil
	m.editor.SetValue(m.drafts[m.room.Name].text)
	m.editor.Focus()
	return nil
}

func (m *GoogleChat) leaveEditor() {
	room := m.room.Name
	draft := m.drafts[room]
	draft.text = m.editor.Value()
	m.drafts[room] = draft
	m.editor.Blur()
}

func (m *GoogleChat) sendMessage() tea.Cmd {
	room := m.room.Name
	draft := m.drafts[room]
	draft.text = m.editor.Value()
	submitted := strings.TrimSpace(draft.text)
	if submitted == "" {
		return nil
	}
	if m.service != nil && !m.service.CanSend() {
		m.sendError = googlechat.ErrScope
		return nil
	}
	if submitted != draft.lastSubmitted {
		draft.lastSubmitted, draft.requestID = submitted, uuid.NewString()
	}
	m.drafts[room] = draft
	m.sending, m.sendError = true, nil
	return func() tea.Msg {
		message, err := m.service.SendMessage(m.ctx, room, submitted, draft.requestID)
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.sending, m.sendError = false, err
			if err != nil {
				return nil
			}
			delete(m.drafts, room)
			m.editor.Reset()
			if message.Text == "" {
				message.Text = submitted
			}
			if message.Sender.DisplayName == "" && message.Sender.Email == "" {
				message.Sender.DisplayName = t("google_chat.you")
			}
			if message.CreateTime.IsZero() {
				message.CreateTime = time.Now()
			}
			message.LocalAuthor = true
			m.err = nil
			m.applyMessages([]googlechat.Message{message}, false, true)
			return nil
		}}
	}
}

func (m *GoogleChat) moveSelection(delta int) {
	m.selected = min(max(0, m.selected+delta), max(0, len(m.spaces.Items)-1))
}

func (m *GoogleChat) View() tea.View {
	if m.width <= 0 || m.height <= 0 {
		return tea.NewView("")
	}
	m.resizeHistory()

	var content string
	switch {
	case m.split():
		content = lipgloss.JoinHorizontal(lipgloss.Top, m.renderList(), m.renderConversation())
	case m.room != nil:
		content = m.renderConversation()
	default:
		content = m.renderList()
	}
	if m.footerRows() > 0 {
		footer, _ := m.footer()
		content += "\n" + footer
	}
	screen := tea.NewView(fitBox(content, m.width, m.height))
	if cursor := m.editor.Cursor(); cursor != nil && m.composeHeight() > 0 && !m.sending {
		panel := m.composePanel()
		x, y, width, height := panel.Inner()
		if cursor.Position.X < width && cursor.Position.Y < height {
			cursor.Position.X += x + m.width - panel.Width
			cursor.Position.Y += y + m.historyPanel().Height
			screen.Cursor = cursor
		}
	}
	return screen
}

func (m *GoogleChat) footerRows() int {
	if isUIVisible("status_bar") {
		return 1
	}
	return 0
}

func (m *GoogleChat) footer() (string, []hintHit) {
	hints := []helpEntry{helpItem("", "esc", t("google_chat.back"))}
	switch {
	case m.sending:
		hints = nil
	case m.editor.Focused():
		hints = append(hints, helpItem("", "ctrl+s", t("google_chat.send")))
		if errors.Is(m.sendError, googlechat.ErrScope) || errors.Is(m.sendError, googlechat.ErrAccess) {
			hints = append(hints, helpItem("", "ctrl+o", t("google_chat.authorize")))
		}
	case !m.loading && m.service != nil:
		if !m.service.Connected() {
			hints = append(hints, helpItem("", "c", t("google_chat.connect")))
		} else {
			hints = append(hints, helpItem("", "c", t("google_chat.authorize")))
			if m.room != nil {
				hints = append(hints, helpItem("", "i", t("google_chat.compose")))
			}
			if m.room == nil && len(m.spaces.Items) > 0 {
				hints = append(hints, helpItem("", "enter", t("google_chat.open")))
			}
			if m.room == nil && m.spaces.Next != "" || m.room != nil && m.messages.Next != "" {
				hints = append(hints, helpItem("", "n", t("google_chat.more")))
			}
			hints = append(hints,
				helpItem("", "r", t("google_chat.refresh")),
				helpItem("", "d", t("google_chat.disconnect")),
			)
		}
	}
	line, hits := renderHints(hintsFromEntries(hints), max(1, m.width-2), -1)
	for i := range hits {
		hits[i].X0++
		hits[i].X1++
	}
	return fitBox(" "+line, m.width, 1), hits
}

func (m *GoogleChat) split() bool {
	return m.width >= 76 && len(m.spaces.Items) > 0
}

func (m *GoogleChat) listVisible() bool { return m.room == nil || m.split() }

func (m *GoogleChat) listPanel() Panel {
	panel := Panel{
		Title: t("google_chat.title"), Width: m.width,
		Height: m.height - m.footerRows(), Focused: m.room == nil,
	}
	if m.split() {
		panel.Width = m.width / 3
	}
	if total := len(m.spaces.Items); total > 0 {
		panel.Footer = inboxCount(m.selected+1) + "/" + inboxCount(total)
	}
	return panel
}

func (m *GoogleChat) historyPanel() Panel {
	panel := Panel{
		Title: t("google_chat.history"), Width: m.width,
		Height: m.height - m.footerRows() - m.composeHeight(), Focused: m.room != nil && !m.editor.Focused(),
		PadX: 1,
	}
	if m.split() {
		panel.Width -= m.listPanel().Width
	}
	if m.room != nil {
		title := m.spaceTitle(*m.room)
		panel.Title = fmt.Sprintf(t("google_chat.conversation_with"), title)
		if email := chatText(m.room.Peer.Email, false); email != title {
			panel.Info = email
		}
	}
	return panel
}

func (m *GoogleChat) resizeHistory() {
	_, _, width, height := m.historyPanel().Inner()
	width, height = max(1, width), max(1, height)
	if width == m.body.Width() && height == m.body.Height() {
		return
	}
	atBottom := m.body.AtBottom()
	widthChanged := width != m.body.Width()
	m.body.SetWidth(width)
	m.body.SetHeight(height)
	if widthChanged {
		m.renderMessages()
	}
	if atBottom {
		m.body.GotoBottom()
	}
}

func (m *GoogleChat) composeHeight() int {
	if !m.editor.Focused() {
		return 0
	}
	return min(6, max(0, m.height-m.footerRows()-2))
}

func (m *GoogleChat) composePanel() Panel {
	return Panel{
		Title: t("google_chat.compose"), Height: m.composeHeight(),
		Width: m.historyPanel().Width, PadX: 1, Focused: true,
	}
}

func (m *GoogleChat) renderConversation() string {
	history := m.renderHistory()
	if panel := m.composePanel(); panel.Height > 0 {
		if m.sending {
			panel.Info = t("google_chat.sending")
		}
		_, _, width, rows := panel.Inner()
		var status []string
		if m.sendError != nil && rows > 1 {
			status = strings.Split(ansi.Wrap(m.sendErrorText(), max(1, width), ""), "\n")
			status = status[:min(len(status), rows-1)]
		}
		m.editor.SetWidth(max(1, width))
		m.editor.SetHeight(max(1, rows-len(status)))
		panel.Lines = append(strings.Split(m.editor.View(), "\n"), status...)
		history = lipgloss.JoinVertical(lipgloss.Left, history, panel.Render())
	}
	return history
}

func (m *GoogleChat) sendErrorText() string {
	key := "google_chat.send_failed"
	switch {
	case errors.Is(m.sendError, googlechat.ErrScope):
		key = "google_chat.send_scope"
	case errors.Is(m.sendError, googlechat.ErrAppConfig):
		key = "google_chat.app_config"
	case errors.Is(m.sendError, googlechat.ErrAccess):
		key = "google_chat.send_denied"
	case errors.Is(m.sendError, googlechat.ErrMessageSize):
		key = "google_chat.send_too_long"
	case errors.Is(m.sendError, googlechat.ErrQuota):
		key = "google_chat.quota"
	case errors.Is(m.sendError, googlechat.ErrRejected):
		key = "google_chat.send_rejected"
	}
	return chatErrorDiagnostic(m.sendError) + t(key)
}

func chatErrorDiagnostic(err error) string {
	var response *googlechat.ResponseError
	if errors.As(err, &response) {
		return "[" + response.Diagnostic() + "] "
	}
	return ""
}

func (m *GoogleChat) listOffset(rows int) int {
	return max(0, m.selected-max(1, rows)+1)
}

func (m *GoogleChat) renderList() string {
	panel := m.listPanel()
	_, _, width, height := panel.Inner()
	total := len(m.spaces.Items)
	if total == 0 || m.room == nil && (m.loading || m.err != nil) {
		panel.Lines = chatCenteredLines(m.listStatus(), width, height)
		return panel.Render()
	}
	start := m.listOffset(height)
	panel.Scroll = &Scrollbar{Offset: start, Total: total, Visible: height}
	for index := start; index < min(start+height, total); index++ {
		name := inboxFit(m.spaceLabel(m.spaces.Items[index]), max(0, width-2))
		panel.Lines = append(panel.Lines, paintRow(" "+name, width, index == m.selected, false))
	}
	return panel.Render()
}

func (m *GoogleChat) listStatus() string {
	switch {
	case m.waitingForGoogle:
		return t("google_chat.consent")
	case m.err != nil:
		return m.errorText()
	case m.loading:
		return inboxBusyGlyph + " " + t("google_chat.loading")
	case m.service != nil && !m.service.Connected():
		return t("google_chat.connect_prompt")
	default:
		return t("google_chat.empty_spaces")
	}
}

func (m *GoogleChat) renderHistory() string {
	panel := m.historyPanel()
	_, _, width, height := panel.Inner()
	var status string
	switch {
	case m.room == nil:
		status = t("google_chat.select_conversation")
	case m.err != nil:
		status = m.errorText()
	case m.loading:
		status = inboxBusyGlyph + " " + t("google_chat.loading")
	case len(m.messages.Items) == 0:
		status = t("google_chat.empty_messages")
	default:
		panel.Lines = strings.Split(m.body.View(), "\n")
		panel.Scroll = &Scrollbar{
			Offset: m.body.YOffset(), Total: m.body.TotalLineCount(), Visible: height,
		}
	}
	if status != "" {
		panel.Lines = chatCenteredLines(status, width, height)
	}
	return panel.Render()
}

func chatCenteredLines(text string, width, height int) []string {
	if width <= 0 || height <= 0 {
		return nil
	}
	lines := strings.Split(ansi.Wrap(text, width, ""), "\n")
	if len(lines) == 1 {
		return inboxCenteredLines(inboxStyles.muted.Render(lines[0]), width, height)
	}
	lines = lines[:min(len(lines), height)]
	rows := make([]string, height)
	for i, line := range lines {
		rows[(height-len(lines))/2+i] = strings.Repeat(" ", max(0, (width-ansi.StringWidth(line))/2)) + inboxStyles.muted.Render(line)
	}
	return rows
}

func (m *GoogleChat) errorText() string {
	switch {
	case errors.Is(m.err, googlechat.ErrClient):
		return fmt.Sprintf(t("google_chat.missing_client"), chatText(googlechat.ClientPath(), false))
	case errors.Is(m.err, googlechat.ErrStore):
		return t("google_chat.keyring")
	case errors.Is(m.err, googlechat.ErrScope):
		return chatErrorDiagnostic(m.err) + t("google_chat.grant_required")
	case errors.Is(m.err, googlechat.ErrAppConfig):
		return chatErrorDiagnostic(m.err) + t("google_chat.app_config")
	case errors.Is(m.err, googlechat.ErrAccess):
		return chatErrorDiagnostic(m.err) + t("google_chat.denied")
	case errors.Is(m.err, googlechat.ErrQuota):
		return t("google_chat.quota")
	case errors.Is(m.err, googlechat.ErrBrowser):
		return t("google_chat.browser")
	case errors.Is(m.err, context.DeadlineExceeded):
		return t("google_chat.timeout")
	default:
		return t("google_chat.network")
	}
}

func (m *GoogleChat) spaceTitle(space googlechat.Space) string {
	if name := chatText(space.Peer.DisplayName, false); name != "" {
		return name
	}
	if email := chatText(space.Peer.Email, false); email != "" {
		return email
	}
	if name := chatText(space.DisplayName, false); name != "" {
		return name
	}
	if space.SpaceType == "GROUP_CHAT" || space.SpaceType == "SPACE" {
		return t("google_chat.group")
	}
	return t("google_chat.unknown_contact")
}

func (m *GoogleChat) spaceLabel(space googlechat.Space) string {
	label := m.spaceTitle(space)
	if email := chatText(space.Peer.Email, false); email != "" && email != label {
		label += " <" + email + ">"
	}
	return label
}

func chatUserLabel(user googlechat.User) string {
	name := chatText(user.DisplayName, false)
	email := chatText(user.Email, false)
	switch {
	case name == "":
		return email
	case email != "" && email != name:
		return name + " <" + email + ">"
	default:
		return name
	}
}

func (m *GoogleChat) renderMessages() {
	blocks := make([]string, 0, len(m.messages.Items))
	for _, message := range m.messages.Items {
		who := chatUserLabel(message.Sender)
		if who == "" && m.room != nil && m.room.Peer.Name != "" && message.Sender.Name == m.room.Peer.Name {
			who = chatUserLabel(m.room.Peer)
		}
		if who == "" {
			who = t("google_chat.unknown_sender")
		}
		if !message.CreateTime.IsZero() {
			who += " · " + message.CreateTime.Local().Format("2006-01-02 15:04")
		}
		text := chatText(message.Text, true)
		if text == "" {
			text = t("google_chat.no_text")
		}
		width := max(1, m.body.Width())
		bubbleWidth := max(1, width*3/4)
		block := inboxStyles.activeTab.Render(who) + "\n" + text
		lines := strings.Split(ansi.Hardwrap(ansi.Wrap(block, bubbleWidth, ""), bubbleWidth, true), "\n")
		if message.LocalAuthor || m.self != "" && message.Sender.Name == m.self {
			for i, line := range lines {
				lines[i] = strings.Repeat(" ", max(0, width-ansi.StringWidth(line))) + line
			}
		}
		blocks = append(blocks, strings.Join(lines, "\n"))
	}
	m.body.SetContent(strings.Join(blocks, "\n\n"))
}

func chatText(value string, multiline bool) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			if multiline && r == '\n' {
				return r
			}
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, ansi.Strip(value)))
}
