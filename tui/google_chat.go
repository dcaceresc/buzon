package tui

import (
	"context"
	"errors"
	"fmt"
	"os"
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
	"github.com/dcaceresc/buzon/config"
	"github.com/dcaceresc/buzon/daemonclient"
	"github.com/dcaceresc/buzon/daemonrpc"
	"github.com/dcaceresc/buzon/view"
	"github.com/google/uuid"
)

type OpenGoogleChatMsg struct {
	FindConversation bool
}

type ChatPaletteMsg struct {
	View     *GoogleChat
	Commands []PaletteCommand
}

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
	files         []string
	missing       map[string]bool
	uploads       []googlechat.AttachmentDataRef
}

// GoogleChat reads and sends messages over a single OAuth connection.
type GoogleChat struct {
	ctx                           context.Context
	cancel                        context.CancelFunc
	service                       *googlechat.Service
	spaces                        googlechat.Page[googlechat.Space]
	activity                      *ChatActivity
	unreadOnly                    bool
	search                        *chatMessageSearch
	contextHistory                bool
	readLimit                     time.Time
	target                        *googlechat.Notification
	messages                      googlechat.Page[googlechat.Message]
	selected                      int
	room                          *googlechat.Space
	self                          string
	useDaemon                     bool
	watch                         *chatWatch
	openedAt                      time.Time
	body                          viewport.Model
	historyItems                  []chatHistoryItem
	historySelected               int
	editor                        textarea.Model
	composeFocus                  chatComposeFocus
	emoji                         *chatEmojiPicker
	attachmentDialog              *chatAttachmentDialog
	imageProtocol                 view.ImageProtocol
	inlineImages                  []chatImagePlacement
	inlinePreviews                *chatInlinePreviews
	attachmentHits                map[int]chatFileHit
	reactionHits                  map[int][]chatReactionHit
	reactionPeople                *chatReactionPeople
	setup                         *chatOAuthSetup
	disableImages, autoLoadRemote bool
	emojiRecent                   []emojiChoice
	drafts                        map[string]chatDraft
	importedGIFs                  map[string]struct{}
	importedGIFData               map[string][]byte
	draftLoaded                   map[chatActivityKey]bool
	draftWriters                  map[chatActivityKey]*chatDraftWriter
	draftStatus                   string
	accountDrafts                 map[string]map[string]chatDraft
	mailAccountEmails             []string
	linkedChatAccounts            []googlechat.Account
	accountTabs                   []chatAccountTab
	pendingChatEmail              string
	sending                       bool
	sendError                     error
	reacting                      bool
	reactionStatus                string
	width, height                 int
	loading                       bool
	loadingSpaces                 bool
	waitingForGoogle              bool
	findConversation              bool
	err                           error
	spacesErr                     error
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
	return &GoogleChat{ctx: ctx, cancel: cancel, body: body, historySelected: -1, editor: editor, imageProtocol: view.ActiveImageProtocol(), drafts: make(map[string]chatDraft), accountDrafts: make(map[string]map[string]chatDraft), importedGIFData: make(map[string][]byte), draftLoaded: make(map[chatActivityKey]bool), draftWriters: make(map[chatActivityKey]*chatDraftWriter)}
}

func (m *GoogleChat) SetDaemonEnabled(enabled bool) { m.useDaemon = enabled }

func (m *GoogleChat) Init(autoAuthorize, useDaemon bool) tea.Cmd {
	m.loading = true
	m.useDaemon = useDaemon
	return func() tea.Msg {
		service, err := googlechat.Open(m.ctx)
		var accounts []googlechat.Account
		if err == nil {
			accounts, err = service.Accounts()
		}
		var missingPath string
		if errors.Is(err, googlechat.ErrClient) {
			missingPath = googlechat.ClientPath()
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.loading = false
			m.service, m.err = service, err
			if errors.Is(err, googlechat.ErrClient) {
				if m.setup == nil {
					m.setup = &chatOAuthSetup{}
				} else {
					m.setup.status = t("google_chat.setup_client_invalid")
					m.setup.offset = 0
				}
				m.setup.path = missingPath
				return nil
			}
			finishedSetup := m.setup != nil
			m.setup = nil
			if err == nil {
				m.linkedChatAccounts = accounts
				m.syncChatAccountTabs()
				if !service.Connected() {
					if finishedSetup {
						return m.authorize()
					}
					if len(m.mailAccountEmails) > 0 {
						m.pendingChatEmail = m.mailAccountEmails[0]
						return nil
					}
				}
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

func (m *GoogleChat) Close() {
	if m.ctx.Err() != nil {
		return
	}
	m.saveChatDraftNow()
	m.closeMessageSearch()
	m.closeReactionPeople()
	m.cancel()
	for path := range m.importedGIFs {
		m.releaseImportedGIF(path)
	}
}

func (m *GoogleChat) IsComposing() bool { return !m.listFocused() }

func (m *GoogleChat) Back() bool {
	if m.reactionPeople != nil {
		m.closeReactionPeople()
		return true
	}
	if m.search != nil {
		m.closeMessageSearch()
		return true
	}
	if m.emoji != nil {
		focus := chatEmojiButton
		if m.emoji.reactionMessage != "" {
			focus = chatHistoryFocus
		}
		m.emoji = nil
		m.focusCompose(focus)
		return true
	}
	if m.sending {
		return true
	}
	if m.listFocused() {
		return false
	}
	m.leaveEditor()
	m.focusCompose(chatConversationList)
	return true
}

func (m *GoogleChat) Resize(width, height int) {
	m.width, m.height = width, height
	if dialog := m.attachmentDialog; dialog != nil && dialog.picker != nil {
		m.setChatFilePicker(dialog.picker)
	}
	m.resizeHistory()
}

func (m *GoogleChat) loadSpaces(page string) tea.Cmd {
	m.loading, m.loadingSpaces, m.spacesErr = true, true, nil
	if m.room == nil {
		m.err = nil
	}
	ctx, service := m.ctx, m.service
	return func() tea.Msg {
		spaces, err := service.Spaces(ctx, page)
		var self string
		if err == nil {
			ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			self = service.CurrentUser(ctx)
			cancel()
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			return m.applySpaces(page, spaces, self, err)
		}}
	}
}

func (m *GoogleChat) applySpaces(page string, spaces googlechat.Page[googlechat.Space], self string, err error) tea.Cmd {
	m.loading, m.loadingSpaces, m.spacesErr = false, false, err
	if err != nil {
		if target := m.target; target != nil {
			m.target = nil
			return m.openChatTarget(*target)
		}
		return nil
	}
	selected := m.selectedSpaceName()
	if page != "" || spaces.Next != "" {
		spaces.Items = mergeChatSpaces(m.spaces.Items, spaces.Items)
	}
	m.spaces, m.self, m.selected = spaces, self, 0
	m.sortSpaces()
	m.restoreSpaceSelection(selected)
	if target := m.target; target != nil {
		m.target = nil
		return m.openChatTarget(*target)
	}
	if m.findConversation {
		m.findConversation = false
		return m.conversationPalette()
	}
	if m.room == nil && page == "" && len(m.visibleSpaces()) > 0 {
		cmd := m.openSpace()
		m.focusCompose(chatConversationList)
		return cmd
	}
	return nil
}

func (m *GoogleChat) loadMessages(page string) tea.Cmd {
	return m.fetchChatMessages(page, "")
}

func (m *GoogleChat) refreshChatMessages() tea.Cmd {
	if m.contextHistory {
		return m.openRecentChatMessages()
	}
	if !m.reacting {
		m.reactionStatus = ""
	}
	var selected string
	if item, ok := m.selectedHistoryItem(); ok && m.composeFocus == chatHistoryFocus {
		selected = item.key.message
	}
	return m.fetchChatMessages("", selected)
}

func (m *GoogleChat) fetchChatMessages(page, selected string) tea.Cmd {
	m.loading, m.err = true, nil
	room, service, ctx := m.room.Name, m.service, m.ctx
	key := m.draftKey(room)
	restoreDraft := key.account != "" && !m.draftLoaded[key]
	return func() tea.Msg {
		var saved loadedChatDraft
		if restoreDraft {
			saved = loadChatDraft(ctx, key)
		}
		messages, err := service.Messages(ctx, room, page)
		var older *googlechat.Message
		if err == nil && selected != "" && !slices.ContainsFunc(messages.Items, func(message googlechat.Message) bool {
			return message.Name == selected
		}) {
			if message, getErr := service.GetMessage(ctx, room, selected); getErr == nil && message.Name == selected {
				older = &message
			}
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.loading, m.err = false, err
			if restoreDraft {
				m.applyLoadedChatDraft(key, saved)
			}
			if err != nil {
				return nil
			}
			initial := m.watch == nil && len(m.messages.Items) == 0
			if initial || page != "" {
				m.messages.Next = messages.Next
			}
			if older != nil {
				for i := range m.messages.Items {
					if m.messages.Items[i].Name == older.Name {
						m.messages.Items[i].Reactions = older.Reactions
						break
					}
				}
			}
			m.applyMessages(messages.Items, page != "", initial)
			if initial && m.composeFocus == chatHistoryFocus {
				m.focusHistory()
			}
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
	args := daemonrpc.WatchGoogleChatParams{ClientPath: m.service.ClientFile(), AccountID: m.service.Account().ID, Space: m.room.Name, Since: last}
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
		service, err := googlechat.OpenAccount(ctx, args.ClientPath, args.AccountID)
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
	atBottom := m.followingHistoryTail()
	keepSelectionEnd := m.selectedHistoryEndVisible()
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
	m.keepHistorySelectionVisible(keepSelectionEnd)
	m.readVisibleHistory()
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
	if m.reacting {
		return nil
	}
	m.stopWatch()
	if m.room != nil {
		m.leaveEditor()
	}
	m.loading, m.waitingForGoogle, m.err = true, true, nil
	returnText := t("google_chat.return_to_app")
	service, ctx, email := *m.service, m.ctx, m.pendingChatEmail
	return func() tea.Msg {
		err := service.AuthorizeEmail(ctx, returnText, email)
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.loading, m.waitingForGoogle, m.err = false, false, err
			if err == nil {
				find := m.findConversation
				cmd := m.activateChatAccount(&service)
				m.findConversation = find
				return cmd
			}
			if m.service.Connected() && len(m.spaces.Items) == 0 {
				return m.loadSpaces("")
			}
			if m.room != nil {
				m.focusCompose(m.composeFocus)
			}
			return m.startWatch()
		}}
	}
}

func (m *GoogleChat) disconnect() tea.Cmd {
	if m.reacting {
		return nil
	}
	m.stopWatch()
	m.loading, m.err = true, nil
	service, ctx := *m.service, m.ctx
	id := service.Account().ID
	return func() tea.Msg {
		err := service.Disconnect()
		var next *googlechat.Service
		if err == nil {
			next, err = googlechat.Open(ctx)
			if next == nil {
				next = service.NewAccount()
			}
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.loading, m.err = false, err
			if next == nil {
				return m.startWatch()
			}
			m.linkedChatAccounts = slices.DeleteFunc(m.linkedChatAccounts, func(account googlechat.Account) bool { return account.ID == id })
			cmd := m.activateChatAccount(next)
			if err != nil {
				m.err = err
			}
			return cmd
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
	if m.setup != nil {
		return m.handleChatSetup(msg)
	}
	if m.sending {
		return nil
	}
	if m.search != nil {
		return m.handleMessageSearch(msg)
	}
	if m.reactionPeople != nil {
		m.handleReactionPeople(msg)
		return nil
	}
	if m.attachmentDialog != nil {
		return m.handleAttachmentDialog(msg)
	}
	if m.emoji != nil {
		return m.handleEmojiPicker(msg)
	}
	if click, ok := msg.(tea.MouseClickMsg); ok && click.Button == tea.MouseLeft {
		if m.service != nil && m.conversationVisible() && m.err == nil && (!m.loading || m.loadingSpaces) {
			if row, visible := m.historyRowAt(click.X, click.Y); visible {
				if hit, ok := m.historyReactionAt(click.X, row); ok {
					m.selectHistoryRow(row)
					return m.openReactionPeople(hit)
				}
			}
		}
		if click.Y == 0 && m.accountBarRows() > 0 {
			first, spans := m.chatTabSpans()
			for i, span := range spans {
				if click.X >= span.x0 && click.X < span.x1 {
					return m.selectChatAccountTab(first + i)
				}
			}
			return nil
		}
		if click.Y == m.height-1 && m.footerRows() > 0 {
			_, hits := m.footer()
			if i := hintAt(hits, click.X); i >= 0 {
				return hintPressCmd(hits[i].Press)
			}
		}
		if !m.loading && m.listVisible() {
			panel := m.listPanel()
			x, y, width, height := panel.Inner()
			y += m.accountBarRows()
			index := m.listOffset(height) + click.Y - y
			if click.X >= x && click.X < x+width && click.Y >= y && click.Y < y+height && index < len(m.visibleSpaces()) {
				m.selected = index
				return m.openSpace()
			}
		}
	}
	if m.loading || m.service == nil {
		return nil
	}
	wheel, scrolling := msg.(tea.MouseWheelMsg)
	if scrolling && m.listVisible() {
		list := m.listPanel()
		if wheel.X < list.Width && wheel.Y < m.accountBarRows()+list.Height {
			switch wheel.Button {
			case tea.MouseWheelUp:
				m.moveSelection(-inboxWheelRows)
			case tea.MouseWheelDown:
				m.moveSelection(inboxWheelRows)
			}
			return nil
		}
	}
	click, clicking := msg.(tea.MouseClickMsg)
	if m.conversationVisible() && (!m.listFocused() || clicking || scrolling) {
		if clicking && click.Button == tea.MouseLeft && m.err == nil {
			if row, ok := m.historyRowAt(click.X, click.Y); ok && m.selectHistoryRow(row) {
				if hit, ok := m.historyAttachmentAt(click.X, click.Y); ok {
					return m.openHistoryFile(hit.file)
				}
				return nil
			}
		}
		return m.handleCompose(msg)
	}
	if key, ok := msg.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "c":
			return m.authorize()
		case "d":
			if m.service.Connected() {
				return m.disconnect()
			}
		case "r", "ctrl+r":
			return m.refreshChatView()
		case "n":
			if m.spaces.Next != "" {
				return m.loadSpaces(m.spaces.Next)
			}
		case "tab":
			if m.room != nil {
				m.focusCompose(chatHistoryFocus)
				return nil
			}
		case "enter":
			if m.pendingChatEmail != "" && !m.service.Connected() {
				return m.authorize()
			}
			if len(m.visibleSpaces()) != 0 {
				return m.openSpace()
			}
		}
		switch key.String() {
		case "up", "k":
			m.moveSelection(-1)
		case "down", "j":
			m.moveSelection(1)
		}
	}
	return nil
}

func (m *GoogleChat) openSpace() tea.Cmd {
	space := m.visibleSpaces()[m.selected]
	if m.room != nil && m.room.Name == space.Name && m.err == nil {
		m.focusCompose(chatEditor)
		return nil
	}
	m.setOpenSpace(space)
	return m.loadMessages("")
}

func (m *GoogleChat) setOpenSpace(space googlechat.Space) {
	m.closeReactionPeople()
	m.stopWatch()
	m.resetInlinePreviews()
	if m.room != nil {
		m.leaveEditor()
	}
	m.room = &space
	m.contextHistory = false
	m.readLimit = time.Time{}
	m.reactionStatus = ""
	m.openedAt = time.Now()
	m.messages = googlechat.Page[googlechat.Message]{}
	m.historyItems = m.historyItems[:0]
	m.historySelected = -1
	m.renderMessages()
	m.beginCompose()
}

func (m *GoogleChat) beginCompose() {
	m.sendError = nil
	m.draftStatus = ""
	m.editor.SetValue(m.drafts[m.room.Name].text)
	m.focusCompose(chatEditor)
}

func (m *GoogleChat) leaveEditor() {
	m.saveChatDraftNow()
	m.editor.Blur()
	m.emoji = nil
}

func (m *GoogleChat) sendMessage() tea.Cmd {
	room := m.room.Name
	draft := m.drafts[room]
	draft.text = m.editor.Value()
	submitted := strings.TrimSpace(draft.text)
	if submitted == "" && len(draft.files) == 0 {
		return nil
	}
	if m.service != nil && !m.service.CanSend() {
		m.sendError = googlechat.ErrScope
		return nil
	}
	if draft.requestID == "" || submitted != draft.lastSubmitted {
		draft.lastSubmitted, draft.requestID = submitted, uuid.NewString()
	}
	m.drafts[room] = draft
	m.sending, m.sendError = true, nil
	service, ctx := m.service, m.ctx
	save := m.draftSave(room, draft)
	key := m.draftKey(room)
	writer := m.draftWriters[key]
	var imports []string
	for _, path := range draft.files {
		if _, owned := m.importedGIFs[path]; owned {
			imports = append(imports, path)
		}
	}
	wasHistorical := m.contextHistory
	return func() tea.Msg {
		if save != nil {
			if err := save(); err != nil {
				return GoogleChatResult{view: m, apply: func() tea.Cmd {
					m.sending = false
					m.noteChatDraftSave(err)
					return nil
				}}
			}
		}
		uploads, message, err := sendChatDraft(ctx, service, room, submitted, draft)
		var clearErr error
		if err == nil {
			clearErr = finishPersistedChatSend(key, writer)
		}
		if ctx.Err() != nil {
			for _, path := range imports {
				_ = os.Remove(path)
			}
		}
		return GoogleChatResult{view: m, apply: func() tea.Cmd {
			m.finishChatSend(room, draft, uploads, message, err)
			if clearErr != nil {
				m.noteChatDraftSave(clearErr)
			}
			if err == nil && wasHistorical {
				return m.openRecentChatMessages()
			}
			return nil
		}}
	}
}

func (m *GoogleChat) finishChatSend(room string, draft chatDraft, uploads []googlechat.AttachmentDataRef, message googlechat.Message, err error) {
	m.sending, m.sendError = false, err
	if err != nil {
		draft.uploads = uploads
		m.drafts[room] = draft
		return
	}
	for _, path := range draft.files {
		m.releaseImportedGIF(path)
	}
	delete(m.drafts, room)
	m.editor.Reset()
	m.focusCompose(chatEditor)
	if message.Text == "" {
		message.Text = draft.lastSubmitted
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
}

func (m *GoogleChat) moveSelection(delta int) {
	m.selected = min(max(0, m.selected+delta), max(0, len(m.visibleSpaces())-1))
}

func (m *GoogleChat) View() tea.View {
	if m.width <= 0 || m.height <= 0 {
		return tea.NewView("")
	}
	if m.setup != nil {
		panel, _ := m.chatSetupPanel()
		return tea.NewView(panel.Render())
	}
	if m.attachmentDialog != nil {
		return m.renderAttachmentDialog()
	}
	if m.reactionPeople != nil {
		return m.renderReactionPeople()
	}
	if m.search != nil {
		return m.renderMessageSearch()
	}
	m.resizeHistory()

	var content string
	switch {
	case m.split():
		content = lipgloss.JoinHorizontal(lipgloss.Top, m.renderList(), m.renderConversation())
	case m.listRowsAboveHistory() > 0:
		content = lipgloss.JoinVertical(lipgloss.Left, m.renderList(), m.renderHistory())
	case m.conversationVisible():
		content = m.renderConversation()
	default:
		content = m.renderList()
	}
	if m.accountBarRows() > 0 {
		first, spans := m.chatTabSpans()
		content = renderAccountTabs(spans, m.activeChatAccountTab()-first, -1) + "\n" + content
	}
	if m.footerRows() > 0 {
		footer, _ := m.footer()
		content += "\n" + footer
	}
	screen := tea.NewView(fitBox(content, m.width, m.height))
	if m.emoji != nil {
		return m.renderEmojiPicker(screen)
	}
	if cursor := m.editor.Cursor(); cursor != nil && m.composeHeight() > 0 && !m.sending {
		panel := m.composePanel()
		x, y, width, height := panel.Inner()
		if cursor.Position.X < width && cursor.Position.Y < height {
			cursor.Position.X += x + m.width - panel.Width
			cursor.Position.Y += y + m.historyPanel().Height + m.accountBarRows()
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
	escape := "google_chat.back"
	if !m.listFocused() && m.emoji == nil {
		escape = "google_chat.focus_conversations"
	}
	var hints []helpEntry
	if m.CanOpenCommands() && config.Keybinds.Global.CommandPalette != "" {
		hints = append(hints, helpItem("", config.Keybinds.Global.CommandPalette, t("key_hints.commands")))
	}
	hints = append(hints, helpItem("", "esc", t(escape)))
	if len(m.selectedReactionHits()) != 0 {
		hints = append(hints, helpItem("", "v", t("google_chat.reaction_people")))
	}
	if item, ok := m.selectedHistoryItem(); m.composeFocus == chatHistoryFocus && ok && item.key.message != "" &&
		!m.loading && !m.reacting && m.service != nil && m.emoji == nil {
		hints = append(hints, helpItem("", "r", t("google_chat.add_reaction")))
	}
	if m.listFocused() && !m.loading {
		if len(m.visibleSpaces()) > 0 {
			hints = append(hints, helpItem("", "↑ ↓", t("google_chat.navigate_conversations")),
				helpItem("", "enter", t("google_chat.open")))
		}
		if m.room != nil {
			hints = append(hints, helpItem("", "tab", t("google_chat.history")))
		}
	}
	switch {
	case m.sending:
		hints = nil
	case m.emoji != nil:
		hints = []helpEntry{helpItem("", "esc", t("google_chat.back"))}
	case !m.listFocused() && !m.loading && m.service != nil:
		hints = append(hints, helpItem("", "tab", t("google_chat.controls")))
		if len(m.receivedChatFiles()) != 0 {
			hints = append(hints, helpItem("", "alt+a", t("google_chat.received_files")))
		}
		switch m.composeFocus {
		case chatEditor:
			hints = append(hints, helpItem("", "shift+tab", t("google_chat.history")))
		case chatHistoryFocus:
			hints = append(hints, helpItem("", "↑ ↓", t("google_chat.navigate_history")))
			if item, ok := m.selectedHistoryItem(); ok && len(item.files) > 0 {
				label := "google_chat.received_files"
				if len(item.files) == 1 && m.chatImagePreviewAllowed(item.files[0]) {
					label = "google_chat.open_image"
				}
				hints = append(hints, helpItem("", "enter", t(label)))
			}
		}
		if m.composeFocus == chatAttachButton && len(m.drafts[m.room.Name].files) != 0 {
			hints = append(hints, helpItem("", "delete", t("google_chat.remove_file")))
		}
		if m.messages.Next != "" && m.body.AtTop() {
			hints = append(hints, helpItem("", "pgup", t("google_chat.more")))
		}
		if errors.Is(m.sendError, googlechat.ErrScope) || errors.Is(m.sendError, googlechat.ErrAccess) {
			hints = append(hints, helpItem("", "ctrl+o", t("google_chat.authorize")))
		}
		if m.service.Connected() {
			hints = append(hints, helpItem("", "ctrl+r", t("google_chat.refresh")))
		}
	case !m.loading && m.service != nil:
		if !m.service.Connected() {
			key := "c"
			if m.pendingChatEmail != "" {
				key = "enter"
			}
			hints = append(hints, helpItem("", key, t("google_chat.connect")))
		} else {
			hints = append(hints, helpItem("", "c", t("google_chat.authorize")))
			if m.spaces.Next != "" {
				hints = append(hints, helpItem("", "n", t("google_chat.more")))
			}
			hints = append(hints,
				helpItem("", "ctrl+r", t("google_chat.refresh")),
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

func (m *GoogleChat) listFocused() bool {
	return m.room == nil || m.composeFocus == chatConversationList
}

func (m *GoogleChat) listVisible() bool { return m.listFocused() || m.split() }

func (m *GoogleChat) conversationVisible() bool {
	return m.room != nil && (!m.listFocused() || m.split() || m.listRowsAboveHistory() > 0)
}

// On narrow terminals, give the focused list a few rows above the history.
func (m *GoogleChat) listRowsAboveHistory() int {
	rows := m.height - m.footerRows() - m.accountBarRows()
	if m.room != nil && m.listFocused() && !m.split() && rows >= 6 {
		return min(7, max(3, rows/3))
	}
	return 0
}

func (m *GoogleChat) listPanel() Panel {
	panel := Panel{
		Title: t("google_chat.title"), Width: m.width,
		Height: m.height - m.footerRows() - m.accountBarRows(), Focused: m.listFocused(),
	}
	if m.split() {
		panel.Width = m.width / 3
	}
	if rows := m.listRowsAboveHistory(); rows > 0 {
		panel.Height = rows
	}
	if m.accountBarRows() == 0 && m.service != nil && m.service.Connected() {
		panel.Info = chatAccountLabel(m.service.Account())
	}
	if m.room != nil && m.listFocused() && (m.loadingSpaces || m.spacesErr != nil) {
		panel.Info = m.listStatus()
	}
	if total := len(m.visibleSpaces()); total > 0 {
		panel.Footer = inboxCount(m.selected+1) + "/" + inboxCount(total)
	}
	return panel
}

func (m *GoogleChat) historyPanel() Panel {
	panel := Panel{
		Title: t("google_chat.history"), Width: m.width,
		Height:  m.height - m.footerRows() - m.accountBarRows() - m.composeHeight() - m.listRowsAboveHistory(),
		Focused: m.room != nil && m.composeFocus == chatHistoryFocus,
		PadX:    1,
		Footer:  m.reactionStatus,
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
	_, _, width, height := m.historyBodyRect()
	width, height = max(1, width), max(1, height)
	if width == m.body.Width() && height == m.body.Height() {
		return
	}
	atBottom := m.followingHistoryTail()
	keepSelectionEnd := m.selectedHistoryEndVisible()
	widthChanged := width != m.body.Width()
	m.body.SetWidth(width)
	m.body.SetHeight(height)
	if widthChanged || m.inlinePreviews != nil {
		m.renderMessages()
	}
	if atBottom {
		m.body.GotoBottom()
	}
	m.keepHistorySelectionVisible(keepSelectionEnd)
	m.readVisibleHistory()
}

func (m *GoogleChat) composeHeight() int {
	if m.room == nil || m.listFocused() && !m.split() {
		return 0
	}
	rows := m.height - m.footerRows() - m.accountBarRows()
	historyRows := min(5, max(1, rows-1))
	if m.composeFocus == chatHistoryFocus {
		return min(3, max(0, rows-historyRows))
	}
	return min(7, max(0, rows-historyRows))
}

func (m *GoogleChat) composePanel() Panel {
	return Panel{
		Title: t("google_chat.compose"), Height: m.composeHeight(),
		Width: m.historyPanel().Width, PadX: 1, Focused: !m.listFocused() && m.composeFocus != chatHistoryFocus,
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
		if m.sendError != nil && rows > 2 {
			status = strings.Split(ansi.Wrap(m.sendErrorText(), max(1, width), ""), "\n")
			status = status[:min(len(status), rows-2)]
		}
		if m.draftStatus != "" && len(status) == 0 && rows > 2 {
			status = []string{inboxFit(m.draftStatus, width)}
		}
		var files string
		draft := m.drafts[m.room.Name]
		if paths := draft.files; len(paths) != 0 && rows-len(status) > 2 {
			names := make([]string, 0, len(paths))
			for _, path := range paths {
				names = append(names, m.draftFileLabel(draft, path))
			}
			files = ansi.Truncate("📎 "+strings.Join(names, " · "), width, "…")
		}
		m.editor.SetWidth(max(1, width))
		if rows > 0 {
			editorRows := rows - len(status) - 1
			if files != "" {
				editorRows--
			}
			m.editor.SetHeight(max(1, editorRows))
			if rows > 1 {
				editorLines := fitLines(strings.Split(m.editor.View(), "\n"), width, editorRows)
				if files != "" {
					editorLines = append(editorLines, files)
				}
				editorLines = append(editorLines, status...)
				buttons, _ := m.composeButtons(width)
				panel.Lines = append(fitLines(editorLines, width, rows-1), buttons)
			} else {
				panel.Lines = []string{m.editor.View()}
			}
		}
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
	case errors.Is(m.sendError, googlechat.ErrAttachmentSize):
		key = "google_chat.file_too_large"
	case errors.Is(m.sendError, googlechat.ErrAttachment):
		key = "google_chat.file_invalid"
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
	spaces := m.visibleSpaces()
	total := len(spaces)
	if total == 0 || m.room == nil && (m.loading || m.err != nil || m.spacesErr != nil) {
		status := m.listStatus()
		if m.unreadOnly && !m.loading && m.spacesErr == nil && m.err == nil {
			status = t("google_chat.no_unread")
		}
		panel.Lines = chatCenteredLines(status, width, height)
		return panel.Render()
	}
	start := m.listOffset(height)
	panel.Scroll = &Scrollbar{Offset: start, Total: total, Visible: height}
	for index := start; index < min(start+height, total); index++ {
		label := m.spaceLabel(spaces[index])
		if m.unread(spaces[index].Name) {
			label = "● " + label
		}
		name := inboxFit(label, max(0, width-2))
		panel.Lines = append(panel.Lines, paintRow(" "+name, width, index == m.selected, false))
	}
	return panel.Render()
}

func (m *GoogleChat) listStatus() string {
	switch {
	case m.waitingForGoogle:
		return t("google_chat.consent")
	case m.spacesErr != nil:
		return chatErrorText(m.spacesErr)
	case m.err != nil:
		return chatErrorText(m.err)
	case m.loading:
		return inboxBusyGlyph + " " + t("google_chat.loading")
	case m.service != nil && !m.service.Connected():
		if m.pendingChatEmail != "" {
			return fmt.Sprintf(t("google_chat.connect_mail_account"), m.pendingChatEmail)
		}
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
		status = chatErrorText(m.err)
	case m.loading && !m.loadingSpaces:
		status = inboxBusyGlyph + " " + t("google_chat.loading")
	case len(m.messages.Items) == 0:
		status = t("google_chat.empty_messages")
	default:
		panel.Lines = m.renderHistoryLines(width)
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

func chatErrorText(err error) string {
	switch {
	case errors.Is(err, googlechat.ErrClient):
		return fmt.Sprintf(t("google_chat.missing_client"), chatText(googlechat.ClientPath(), false))
	case errors.Is(err, googlechat.ErrAccountMismatch):
		return t("google_chat.account_mismatch")
	case errors.Is(err, googlechat.ErrStore):
		return t("google_chat.keyring")
	case errors.Is(err, googlechat.ErrScope):
		return chatErrorDiagnostic(err) + t("google_chat.grant_required")
	case errors.Is(err, googlechat.ErrAppConfig):
		return chatErrorDiagnostic(err) + t("google_chat.app_config")
	case errors.Is(err, googlechat.ErrAccess):
		return chatErrorDiagnostic(err) + t("google_chat.denied")
	case errors.Is(err, googlechat.ErrQuota):
		return t("google_chat.quota")
	case errors.Is(err, googlechat.ErrBrowser):
		return t("google_chat.browser")
	case errors.Is(err, context.DeadlineExceeded):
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
	selected, hadSelection := m.selectedHistoryItem()
	m.historyItems = m.historyItems[:0]
	var lines []string
	m.attachmentHits = make(map[int]chatFileHit)
	m.reactionHits = make(map[int][]chatReactionHit)
	m.inlineImages = m.inlineImages[:0]
	width := max(1, m.body.Width())
	bubbleWidth := max(1, width*3/4)
	now := time.Now()
	for index, message := range m.messages.Items {
		own := message.LocalAuthor || m.self != "" && message.Sender.Name == m.self
		heading := m.messageHeading(message, own, now)
		text := chatText(message.Text, true)
		files := chatMessageFiles(message)
		if text == "" && len(files) == 0 {
			text = t("google_chat.no_text")
		}
		var body []string
		if heading != "" {
			body = append(body, inboxStyles.activeTab.Render(heading))
		}
		if text != "" {
			body = append(body, text)
		}
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		key := chatHistoryKey{message: message.Name}
		if message.Name == "" {
			key.unnamedIndex = index
		}
		first := len(lines)
		if len(body) != 0 {
			block := strings.Join(body, "\n")
			wrapped := ansi.Hardwrap(ansi.Wrap(block, bubbleWidth, ""), bubbleWidth, true)
			for _, line := range strings.Split(wrapped, "\n") {
				lines = append(lines, alignChatLine(line, width, own))
			}
		}
		for _, file := range files {
			lines = m.appendChatAttachment(lines, file, width, bubbleWidth, own)
		}
		lines = m.appendChatReactions(lines, message, width, bubbleWidth, own)
		m.historyItems = append(m.historyItems, chatHistoryItem{key: key, first: first, end: len(lines), files: files})
	}
	m.body.SetContent(strings.Join(lines, "\n"))
	if hadSelection {
		m.restoreHistorySelection(selected.key)
	}
}

func (m *GoogleChat) messageHeading(message googlechat.Message, own bool, now time.Time) string {
	stamp := ""
	if !message.CreateTime.IsZero() {
		sent := message.CreateTime.In(now.Location())
		pattern := "2006-01-02"
		if sent.Year() == now.Year() && sent.YearDay() == now.YearDay() {
			pattern = "15:04"
		}
		stamp = sent.Format(pattern)
	}
	if own {
		return stamp
	}
	who := chatUserLabel(message.Sender)
	if who == "" && m.room != nil && m.room.Peer.Name != "" && message.Sender.Name == m.room.Peer.Name {
		who = chatUserLabel(m.room.Peer)
	}
	if who == "" {
		who = t("google_chat.unknown_sender")
	}
	if stamp != "" {
		return who + " · " + stamp
	}
	return who
}
func alignChatLine(line string, width int, own bool) string {
	if own {
		return strings.Repeat(" ", max(0, width-ansi.StringWidth(line))) + line
	}
	return line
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
