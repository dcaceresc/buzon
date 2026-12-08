package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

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
	m.Back()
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
