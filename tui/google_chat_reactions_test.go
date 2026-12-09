package tui

import (
	"context"
	"encoding/json"
	"net/http"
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
	react := tea.KeyPressMsg{Code: 'r', Text: "r"}
	m.Handle(react)
	if m.emoji == nil || m.emoji.reactionMessage != "spaces/one/messages/first" {
		t.Fatal("reaction picker did not target the selected message")
	}
	if !m.Back() || m.emoji != nil || m.composeFocus != chatHistoryFocus {
		t.Fatal("Escape did not return to the selected message")
	}
	m.Handle(react)
	if cmd := m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd == nil || !m.reacting || m.emoji != nil ||
		m.editor.Value() != "unsent draft" || m.composeFocus != chatHistoryFocus {
		t.Fatal("choosing an emoji should queue a reaction and preserve focus and draft")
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
