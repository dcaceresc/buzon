package tui

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/i18n"
)

func TestChatReactsToSelectedMessageWithoutEditingDraft(t *testing.T) {
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	m.Resize(95, 24)
	m.room = &googlechat.Space{Name: "spaces/one"}
	m.service = &googlechat.Service{}
	m.editor.SetValue("unsent draft")
	m.applyMessages([]googlechat.Message{
		{Name: "spaces/one/messages/first", Text: "First message"},
		{Name: "spaces/one/messages/last", Text: "Latest message"},
	}, false, true)
	m.focusCompose(chatHistoryFocus)
	m.historySelected = 0
	m.openChatReactionPicker()
	if m.emoji == nil || m.emoji.reactionMessage != "spaces/one/messages/first" {
		t.Fatal("reaction picker did not target the selected message")
	}
	if !m.Back() || m.emoji != nil || m.composeFocus != chatHistoryFocus {
		t.Fatal("Escape did not return to the selected message")
	}
	m.openChatReactionPicker()
	cmd := m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil || !m.reacting || m.emoji != nil ||
		m.editor.Value() != "unsent draft" || m.composeFocus != chatHistoryFocus {
		t.Fatal("choosing an emoji should queue a reaction and preserve focus and draft")
	}
	m.Handle(cmd())
	if m.reacting || !strings.Contains(m.reactionStatus, "Choose Authorize in the command palette") {
		t.Fatalf("missing permission should only show authorization guidance, got %q", m.reactionStatus)
	}
}

func TestReactionUpdateReusesHistoryTextAndEditsInvalidateIt(t *testing.T) {
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	m.room = &googlechat.Space{Name: "spaces/one"}
	m.Resize(100, 24)
	message := googlechat.Message{
		Name: "spaces/one/messages/m1",
		Text: strings.Repeat("Text that wraps in the conversation. ", 5),
	}
	m.applyMessages([]googlechat.Message{message}, false, true)
	key := chatHistoryKey{message: message.Name}
	initial := m.historyText.rows[key].lines
	if len(initial) == 0 {
		t.Fatal("history text was not cached")
	}

	message.Reactions = []googlechat.ReactionSummary{{
		Emoji: googlechat.ReactionEmoji{Unicode: "👍"}, ReactionCount: 2,
	}}
	m.applyMessages([]googlechat.Message{message}, false, false)
	if got := m.historyText.rows[key].lines; len(got) == 0 || &got[0] != &initial[0] {
		t.Fatal("reaction update discarded unchanged wrapped text")
	}
	if got := ansi.Strip(m.body.GetContent()); !strings.Contains(got, "👍 2") {
		t.Fatal("new reaction count did not render")
	}

	message.Text = "Edited message. " + message.Text
	m.applyMessages([]googlechat.Message{message}, false, false)
	edited := m.historyText.rows[key].lines
	if len(edited) == 0 || &edited[0] == &initial[0] || !strings.Contains(ansi.Strip(m.body.GetContent()), "Edited message.") {
		t.Fatal("edited text did not invalidate its cached rows")
	}

	m.Resize(48, 24)
	if got := m.historyText.rows[key].lines; len(got) <= len(edited) || &got[0] == &edited[0] {
		t.Fatal("narrower viewport did not rewrap the message")
	}
}

func TestClickingReactionInScrolledHistoryOpensPeopleForThatEmoji(t *testing.T) {
	original := fetchChatReactionUsers
	t.Cleanup(func() { fetchChatReactionUsers = original })
	var requests int
	fetchChatReactionUsers = func(_ *googlechat.Service, _ context.Context, space, message string, emoji googlechat.ReactionEmoji) ([]googlechat.User, error) {
		requests++
		if space != "spaces/one" || message != "spaces/one/messages/latest" || emoji.Unicode != "👀" {
			t.Fatalf("clicked wrong reaction: %s %s %+v", space, message, emoji)
		}
		return []googlechat.User{{Name: "users/one", DisplayName: "Ana"}, {Name: "users/two"}}, nil
	}
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	m.Resize(95, 15)
	m.room = &googlechat.Space{Name: "spaces/one"}
	m.service = &googlechat.Service{}
	m.editor.SetValue("unsent draft")
	var message googlechat.Message
	if err := json.Unmarshal([]byte(`{"name":"spaces/one/messages/latest","text":"Latest message","emojiReactionSummaries":[{"emoji":{"unicode":"👍"},"reactionCount":2},{"emoji":{"unicode":"👀"},"reactionCount":1}]}`), &message); err != nil {
		t.Fatal(err)
	}
	message.LocalAuthor = true
	m.applyMessages([]googlechat.Message{
		{Name: "spaces/one/messages/older", Text: strings.Repeat("Earlier line\n", 30)},
		message,
	}, false, true)
	m.body.GotoBottom()
	m.loading, m.loadingSpaces = true, true
	rows := strings.Split(ansi.Strip(m.View().Content), "\n")
	y := slices.IndexFunc(rows, func(row string) bool { return strings.Contains(row, "👍 2 · 👀 1") })
	if y < 0 {
		t.Fatalf("expected two reactions in the rendered history: %q", rows)
	}
	separator := strings.Index(rows[y], " · ")
	if cmd := m.Handle(tea.MouseClickMsg{Button: tea.MouseLeft, X: ansi.StringWidth(rows[y][:separator]) + 1, Y: y}); cmd != nil || m.reactionPeople != nil {
		t.Fatal("clicking the separator opened a reaction")
	}
	count := strings.Index(rows[y], "👀 1") + len("👀 ")
	cmd := m.Handle(tea.MouseClickMsg{Button: tea.MouseLeft, X: ansi.StringWidth(rows[y][:count]), Y: y})
	if cmd == nil || m.reactionPeople == nil || m.reactionPeople.emoji != "👀" {
		t.Fatal("clicking the rendered count while refreshing conversations did not open the matching reaction")
	}
	result := cmd()
	m.Handle(result)
	screen := ansi.Strip(m.View().Content)
	if requests != 1 || !strings.Contains(screen, "Ana") || !strings.Contains(screen, "users/two") {
		t.Fatalf("got %d requests and screen %q", requests, screen)
	}
	if !m.Back() || m.reactionPeople != nil || m.editor.Value() != "unsent draft" {
		t.Fatal("closing the list did not restore the chat and preserve the draft")
	}
	m.Handle(result)
	if m.reactionPeople != nil {
		t.Fatal("a late response reopened the list")
	}
	m.loading, m.loadingSpaces = false, false
	menu := m.Handle(tea.KeyPressMsg{Code: 'v', Text: "v"})
	if menu == nil {
		t.Fatal("selected message has no keyboard access to its reactions")
	}
	picker, ok := menu().(ChatPaletteMsg)
	if !ok || len(picker.Commands) != 2 || picker.Commands[1].Title != "👀" {
		t.Fatal("keyboard picker did not show the available reactions")
	}
}

func TestChatReactionReplacesCountWithServerSummary(t *testing.T) {
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	m.Resize(90, 24)
	name := "spaces/one/messages/first"
	m.applyMessages([]googlechat.Message{{Name: name, Text: "Keep this text"}}, false, true)
	var updated googlechat.Message
	if err := json.Unmarshal([]byte(`{"name":"spaces/one/messages/first","emojiReactionSummaries":[{"emoji":{"unicode":"👍"},"reactionCount":2}]}`), &updated); err != nil {
		t.Fatal(err)
	}
	duplicate := &googlechat.ResponseError{Kind: googlechat.ErrRejected, Status: http.StatusConflict, Code: "ALREADY_EXISTS"}
	m.finishChatReaction(name, updated, duplicate, reactionAlreadyExists(duplicate))
	if got := ansi.Strip(m.body.View()); !strings.Contains(got, "Keep this text") || !strings.Contains(got, "👍 2") {
		t.Fatalf("expected the original text and provider count in %q", got)
	}
	if m.reactionStatus != i18n.GetManager().T("google_chat.reaction_exists") {
		t.Fatalf("missing already reacted feedback: %q", m.reactionStatus)
	}
}

func TestChatKeepsLatestReactionVisibleInShortWindow(t *testing.T) {
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	name := "spaces/one/messages/latest"
	m.room = &googlechat.Space{Name: "spaces/one"}
	m.spaces.Items = []googlechat.Space{*m.room}
	m.Resize(100, 15)
	m.applyMessages([]googlechat.Message{{Name: name, Text: strings.Repeat("Long message\n", 12) + "End of message"}}, false, true)
	m.focusCompose(chatHistoryFocus)

	var updated googlechat.Message
	if err := json.Unmarshal([]byte(`{"name":"spaces/one/messages/latest","emojiReactionSummaries":[{"emoji":{"unicode":"👍"},"reactionCount":2}]}`), &updated); err != nil {
		t.Fatal(err)
	}
	m.finishChatReaction(name, updated, nil, false)
	if screen := ansi.Strip(m.View().Content); !strings.Contains(screen, "👍 2") {
		t.Fatalf("new reaction fell below the history pane:\n%s", screen)
	}
	m.Resize(48, 9)
	if screen := ansi.Strip(m.View().Content); !strings.Contains(screen, "👍 2") || !strings.Contains(screen, "End of message") {
		t.Fatalf("resizing clipped the end of the message:\n%s", screen)
	}
	m.body.SetYOffset(0)
	updated.Reactions[0].ReactionCount++
	m.finishChatReaction(name, updated, nil, false)
	if offset := m.body.YOffset(); offset != 0 {
		t.Fatalf("a reaction moved the viewport while reading the start of the message: %d", offset)
	}
}

func TestChatShowsAReactionReceivedByTheLiveWatch(t *testing.T) {
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	name := "spaces/one/messages/latest"
	m.room = &googlechat.Space{Name: "spaces/one"}
	m.Resize(52, 10)
	latest := googlechat.Message{Name: name, Text: strings.Repeat("Earlier text\n", 10) + "Last message"}
	m.applyMessages([]googlechat.Message{latest}, false, true)
	m.focusCompose(chatHistoryFocus)

	ctx, cancel := context.WithCancel(m.ctx)
	watch := &chatWatch{ctx: ctx, cancel: cancel, updates: make(chan []googlechat.Message, 1)}
	m.watch = watch
	var update googlechat.Message
	if err := json.Unmarshal([]byte(`{"emojiReactionSummaries":[{"emoji":{"unicode":"👍"},"reactionCount":2}]}`), &update); err != nil {
		t.Fatal(err)
	}
	latest.Reactions = update.Reactions
	watch.updates <- []googlechat.Message{latest}
	m.Handle(m.awaitWatch(watch)())
	if screen := ansi.Strip(m.View().Content); !strings.Contains(screen, "Last message") || !strings.Contains(screen, "👍 2") {
		t.Fatalf("reaction from the live watch was not visible:\n%s", screen)
	}
}
