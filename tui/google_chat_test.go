package tui

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

func (m *GoogleChat) beginCompose() {
	m.prepareChatDraft()
	m.focusCompose(chatEditor)
}

func TestChatOpensFirstConversationWhenListLoads(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.service = &googlechat.Service{}
	spaces := googlechat.Page[googlechat.Space]{Items: []googlechat.Space{
		{Name: "spaces/first", DisplayName: "First conversation"},
		{Name: "spaces/second", DisplayName: "Second conversation"},
	}}
	if m.applySpaces("", googlechat.Page[googlechat.Space]{}, "", nil) != nil || m.room != nil {
		t.Fatal("an empty account should leave the conversation list visible")
	}
	if cmd := m.applySpaces("", spaces, "", nil); cmd == nil ||
		m.room == nil || m.room.Name != spaces.Items[0].Name || m.selected != 0 ||
		m.composeFocus != chatConversationList {
		t.Fatal("loading the first page should open the first conversation and queue its history")
	}
}

func TestChatEscapeFocusesListAndKeepsConversation(t *testing.T) {
	for _, width := range []int{100, 48} {
		t.Run(fmt.Sprintf("width_%d", width), func(t *testing.T) {
			m := NewGoogleChat()
			defer m.Close()
			m.Resize(width, 20)
			m.service = &googlechat.Service{}
			m.spaces.Items = []googlechat.Space{
				{Name: "spaces/first", DisplayName: "First conversation"},
				{Name: "spaces/second", DisplayName: "Second conversation"},
			}
			m.openSpace()
			m.loading = false // Simulate the first history response without contacting Google.
			m.applyMessages([]googlechat.Message{{Text: "Existing message"}}, false, true)
			m.editor.SetValue("Unsent draft")
			ctx, cancel := context.WithCancel(m.ctx)
			defer cancel()
			watch := &chatWatch{ctx: ctx, cancel: cancel}
			m.watch = watch
			first := m.room

			if !m.Back() || !m.listPanel().Focused || m.editor.Focused() || m.room != first || m.watch != watch {
				t.Fatal("Escape should move focus to the list and keep the chat and watch active")
			}
			frame := ansi.Strip(m.View().Content)
			if !strings.Contains(frame, "Second conversation") || !strings.Contains(frame, "Existing message") {
				t.Fatalf("the conversation list and active history should both be visible:\n%s", frame)
			}
			if m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter}) != nil || m.room != first ||
				m.watch != watch || m.composeFocus != chatHistoryFocus || m.editor.Value() != "Unsent draft" {
				t.Fatal("selecting the active row should return to its history without reloading")
			}

			m.Back()
			m.Handle(tea.KeyPressMsg{Code: tea.KeyDown})
			if m.selected != 1 || m.room != first || ctx.Err() != nil {
				t.Fatal("moving the selection should leave the original conversation open")
			}
			if m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter}) == nil || m.room.Name != "spaces/second" ||
				m.listFocused() || ctx.Err() == nil || m.drafts[first.Name].text != "Unsent draft" {
				t.Fatal("Enter should open the selected conversation and save the previous draft")
			}
		})
	}
}

func TestChatTextRemovesTerminalSequences(t *testing.T) {
	text := "first\x1b]52;c;not-clipboard\x07\nsecond\x00"
	if got := chatText(text, true); got != "first\nsecond" {
		t.Fatalf("unexpected message text %q", got)
	}
	if got := chatText(text, false); got != "first second" {
		t.Fatalf("unexpected single-line text %q", got)
	}
}

func TestGoogleChatUsesInboxPanelsAtEachWidth(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	space := googlechat.Space{Name: "spaces/example", DisplayName: "Support", SpaceType: "SPACE"}
	m.spaces.Items = []googlechat.Space{space}
	m.room = &space
	m.messages.Items = []googlechat.Message{{Text: "Message for testing"}}
	m.renderMessages()
	for _, tc := range []struct {
		width  int
		panels int
	}{{100, 2}, {48, 1}} {
		m.Resize(tc.width, 16)
		rows := strings.Split(ansi.Strip(m.View().Content), "\n")
		if len(rows) != 16 || strings.Count(rows[0], "╭") != tc.panels {
			t.Fatalf("unexpected layout at width %d: %s", tc.width, rows[0])
		}
		for _, row := range rows {
			if ansi.StringWidth(row) != tc.width {
				t.Fatalf("row width %d, want %d", ansi.StringWidth(row), tc.width)
			}
		}
		if !strings.Contains(strings.Join(rows, "\n"), "Message for testing") {
			t.Fatalf("message hidden at width %d", tc.width)
		}
	}
}

func TestChatShowsContactNameAndEmailWithoutIDs(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	space := googlechat.Space{
		Name: "spaces/internalID", SpaceType: "DIRECT_MESSAGE",
		Peer: googlechat.User{Name: "users/privateID", DisplayName: "Ada", Email: "ada@example.com"},
	}
	m.spaces.Items = []googlechat.Space{space}
	m.room = &space
	m.messages.Items = []googlechat.Message{{Text: "Hola", Sender: googlechat.User{Name: "users/privateID"}}}
	m.renderMessages()
	m.Resize(120, 20)
	view := ansi.Strip(m.View().Content)
	for _, want := range []string{"Ada <ada@example.com>", "Conversation with: Ada", "Hola"} {
		if !strings.Contains(view, want) {
			t.Errorf("chat view is missing %q", want)
		}
	}
	if strings.Contains(view, "privateID") || strings.Contains(view, "internalID") {
		t.Fatal("chat view exposes a resource ID")
	}
}

func TestChatDraftSurvivesExitingEditorAndKeepsRetryID(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.room = &googlechat.Space{Name: "spaces/example"}
	m.beginCompose()
	m.editor.SetValue("Hola!")
	if m.sendMessage() == nil {
		t.Fatal("expected a send command")
	}
	first := m.drafts[m.room.Name].requestID
	m.sending = false // simulate the result of an unsuccessful send
	room := *m.room
	m.Back()
	m.Handle(tea.KeyPressMsg{Code: 'y', Text: "y"})
	m.room = &room
	m.beginCompose()
	if m.editor.Value() != "Hola!" || m.sendMessage() == nil {
		t.Fatal("expected to recover and retry the draft")
	}
	if got := m.drafts[m.room.Name].requestID; first == "" || first != got {
		t.Fatalf("retry request ID changed: %q to %q", first, got)
	}
}

func TestChatShowsOlderMessagesFirstAndOwnMessagesOnRight(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(70, 18)
	m.self = "users/self"
	start := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	peer := googlechat.Message{Name: "peer", Text: "FROM_PEER", CreateTime: start, Sender: googlechat.User{Name: "users/peer"}}
	mine := googlechat.Message{Name: "mine", Text: "FROM_ME", CreateTime: start.Add(time.Second), Sender: googlechat.User{Name: "users/self"}}
	m.applyMessages([]googlechat.Message{mine, peer}, false, true)
	m.applyMessages([]googlechat.Message{mine}, false, false)
	view := ansi.Strip(m.body.View())
	if len(m.messages.Items) != 2 || strings.Index(view, "\nFROM_PEER") < 0 ||
		strings.Index(view, "FROM_ME") <= strings.Index(view, "FROM_PEER") {
		t.Fatalf("unexpected history order or left alignment: %q", view)
	}
	for _, line := range strings.Split(view, "\n") {
		if strings.HasSuffix(line, "FROM_ME") && ansi.StringWidth(line) == m.body.Width() {
			return
		}
	}
	t.Fatalf("own message is not aligned to the right: %q", view)
}

func TestNewChatMessagesPreserveReadingPosition(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(70, 9)
	start := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	var history []googlechat.Message
	for i := range 8 {
		history = append(history, googlechat.Message{Text: "Earlier", CreateTime: start.Add(time.Duration(i) * time.Minute)})
	}
	m.applyMessages(history, false, true)
	if !m.body.AtBottom() {
		t.Fatal("newly opened history should start at the latest message")
	}
	m.body.SetYOffset(2)
	m.applyMessages([]googlechat.Message{{Text: "Incoming", CreateTime: start.Add(time.Hour)}}, false, false)
	if m.body.YOffset() != 2 {
		t.Fatal("new reply moved the viewport while reading older messages")
	}
	m.body.GotoBottom()
	m.applyMessages([]googlechat.Message{{Text: "Latest", CreateTime: start.Add(2 * time.Hour)}}, false, false)
	if !m.body.AtBottom() {
		t.Fatal("the viewport should follow new replies at the bottom")
	}
}

func TestChatComposerFollowsMailOrderThenEnterSends(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(96, 22)
	m.room = &googlechat.Space{Name: "spaces/test"}
	m.beginCompose()
	if !strings.Contains(ansi.Strip(m.View().Content), "Write your message") {
		t.Fatal("opening a room should show its editor")
	}
	m.editor.SetValue("Hello")
	m.handleCompose(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.sending {
		t.Fatal("Enter in the editor should insert a line break")
	}
	for _, want := range []chatComposeFocus{chatAttachButton, chatEmojiButton, chatSendButton} {
		m.handleCompose(tea.KeyPressMsg{Code: tea.KeyTab})
		if m.composeFocus != want {
			t.Fatalf("focus %v, want %v", m.composeFocus, want)
		}
	}
	if m.composeFocus != chatSendButton || !strings.Contains(ansi.Strip(m.View().Content), "Send") {
		t.Fatal("Tab should focus the visible Send button")
	}
	if cmd := m.handleCompose(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd == nil || !m.sending {
		t.Fatal("Enter on Send should start sending")
	}
}

func TestChatEmojiButtonSearchesAndInserts(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(96, 22)
	m.room = &googlechat.Space{Name: "spaces/test"}
	m.service = &googlechat.Service{}
	m.beginCompose()
	m.editor.SetValue("Hello ")
	m.Handle(tea.KeyPressMsg{Code: tea.KeyTab})
	m.Handle(tea.KeyPressMsg{Code: tea.KeyTab})
	m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.emoji == nil || !strings.Contains(ansi.Strip(m.View().Content), "Find an emoji") {
		t.Fatal("Emojis should open a searchable picker")
	}
	m.Handle(tea.PasteMsg{Content: "smile"})
	m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.emoji != nil || m.composeFocus != chatEditor || m.editor.Value() != "Hello 😄" {
		t.Fatalf("picker did not insert the matching emoji: %q", m.editor.Value())
	}
}

func TestChatEmojiPickerOpensAboveButtonAndGroupsEmoji(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(100, 25)
	m.room = &googlechat.Space{Name: "spaces/test"}
	m.spaces.Items = []googlechat.Space{*m.room}
	m.service = &googlechat.Service{}
	m.beginCompose()

	panel := m.composePanel()
	left, top, width, rows := panel.Inner()
	_, buttons := m.composeButtons(width)
	var buttonX int
	buttonY := m.historyPanel().Height + top + rows - 1
	for _, button := range buttons {
		if button.focus == chatEmojiButton {
			buttonX = m.width - panel.Width + left + (button.x0+button.x1)/2
		}
	}
	m.Handle(tea.MouseClickMsg{X: buttonX, Y: buttonY, Button: tea.MouseLeft})
	if m.emoji == nil {
		t.Fatal("clicking Emojis should open the picker")
	}
	got := m.emojiLayout()
	if got.top+got.panel.Height != buttonY || buttonX < got.left || buttonX >= got.left+got.panel.Width {
		t.Fatalf("picker bounds do not meet the emoji button: %+v", got)
	}
	if !strings.Contains(ansi.Strip(m.View().Content), "Smileys and emotions") {
		t.Fatal("initial category should be shown by name")
	}
	m.Handle(tea.KeyPressMsg{Code: tea.KeyTab})
	if view := ansi.Strip(m.View().Content); !strings.Contains(view, "People and gestures") || !strings.Contains(view, "👋") {
		t.Fatal("Tab should reveal the next category and its emojis")
	}
}

func TestChatEmojiRecentsStayInTheirCategory(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(100, 25)
	m.room = &googlechat.Space{Name: "spaces/test"}
	m.emojiRecent = []emojiChoice{{Emoji: "🚀"}, {Emoji: "🚂"}, {Emoji: "🚙"}}
	m.beginCompose()
	m.openEmojiPicker()

	for _, step := range []struct {
		key  rune
		want string
	}{{tea.KeyDown, "›🚂"}, {tea.KeyRight, "›🚙"}, {tea.KeyUp, "›🚂"}, {tea.KeyLeft, "›🚀"}} {
		m.Handle(tea.KeyPressMsg{Code: step.key})
		if screen := ansi.Strip(m.View().Content); !strings.Contains(screen, step.want) {
			t.Fatalf("key %v did not show selection %q", step.key, step.want)
		}
	}
	m.Handle(tea.KeyPressMsg{Code: tea.KeyTab})
	screen := ansi.Strip(m.View().Content)
	if !strings.Contains(screen, "Smileys and emotions") || strings.Contains(screen, "🚀") || strings.Contains(screen, "🚂") || strings.Contains(screen, "🚙") {
		t.Fatal("the smileys grid should contain only smileys, without the recent travel emojis")
	}
	m.Handle(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	m.Handle(tea.KeyPressMsg{Code: tea.KeyRight})
	m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.emoji != nil || m.editor.Value() != "🚂" {
		t.Fatalf("selecting a recent emoji inserted %q", m.editor.Value())
	}
}

func TestChatEmojiArrowsMoveThroughSearchResults(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(100, 25)
	m.room = &googlechat.Space{Name: "spaces/test"}
	m.beginCompose()
	m.openEmojiPicker()
	m.Handle(tea.PasteMsg{Content: "smile"})
	m.Handle(tea.KeyPressMsg{Code: tea.KeyRight})
	if m.emoji.selected != 1 || m.emoji.query.Focused() || m.emoji.query.Value() != "smile" {
		t.Fatal("Right should move the grid selection and leave the query intact")
	}
}

func TestChatEmojiCategoriesAndSingleRecentAreKeyboardAccessible(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(100, 25)
	m.room = &googlechat.Space{Name: "spaces/test"}
	m.beginCompose()
	m.openEmojiPicker()
	press := func(code rune) { m.Handle(tea.KeyPressMsg{Code: code}) }
	contains := func(want string) {
		t.Helper()
		if view := ansi.Strip(m.View().Content); !strings.Contains(view, want) {
			t.Fatalf("emoji picker did not show %q", want)
		}
	}
	contains("🕒")
	press(tea.KeyUp)
	press(tea.KeyLeft)
	contains("›🕒")
	contains("No recent emojis yet.")
	press(tea.KeyRight)
	contains("›😀")
	press(tea.KeyDown)
	press(tea.KeyEnter)
	if m.emoji != nil || m.editor.Value() != "😀" {
		t.Fatalf("keyboard selection inserted %q", m.editor.Value())
	}

	m.openEmojiPicker()
	contains("Recent")
	contains("›😀")
	press(tea.KeyUp)
	contains("›🕒")
	press(tea.KeyDown)
	press(tea.KeyEnter)
	if m.emoji != nil || m.editor.Value() != "😀😀" {
		t.Fatalf("the sole recent emoji was not reinserted: %q", m.editor.Value())
	}
}

func TestChatOwnMessageLabelsUseLocalDateOrTime(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(92, 28)
	m.self = "users/self"
	mine := googlechat.User{Name: m.self, DisplayName: "Nombre propio", Email: "propio@example.test"}
	today := time.Now()
	old := today.AddDate(0, 0, -1)
	m.applyMessages([]googlechat.Message{
		{Name: "old", CreateTime: old, Sender: mine, Text: "Mensaje anterior"},
		{Name: "today", CreateTime: today, Sender: mine, Text: "Mensaje de hoy"},
	}, false, true)
	lines := strings.Split(ansi.Strip(m.body.View()), "\n")
	if strings.TrimSpace(lines[0]) != old.Format("2006-01-02") || strings.TrimSpace(lines[3]) != today.Format("15:04") {
		t.Fatalf("unexpected own-message headings: %q", lines)
	}
	body := strings.Join(lines, "\n")
	if strings.Contains(body, mine.DisplayName) || strings.Contains(body, mine.Email) {
		t.Fatal("the history exposed the local sender's name or address")
	}
}

func TestFindChatConversationUsesTheSelectedContact(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(96, 22)
	m.spaces = googlechat.Page[googlechat.Space]{Items: []googlechat.Space{
		{Name: "spaces/first", DisplayName: "Equipo"},
		{Name: "spaces/second", Peer: googlechat.User{DisplayName: "Ana", Email: "ana@example.test"}},
	}, Next: "next-page"}
	show := m.FindConversation()
	if show == nil {
		t.Fatal("conversation command did not open a picker")
	}
	picker, ok := show().(ChatPaletteMsg)
	if !ok || picker.View != m || len(picker.Commands) != 3 || picker.Commands[1].Title != "Ana <ana@example.test>" {
		t.Fatalf("unexpected picker: %+v", picker)
	}
	if cmd := m.Handle(picker.Commands[1].Action()); cmd == nil || m.room == nil || m.room.Name != "spaces/second" {
		t.Fatal("the selected contact did not open directly")
	}
}
