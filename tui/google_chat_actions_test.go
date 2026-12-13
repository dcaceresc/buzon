package tui

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

func TestChatThreadDraftDoesNotReplaceConversationDraft(t *testing.T) {
	m := chatNavigationFixture(t)
	m.focusCompose(chatEditor)
	m.editor.SetValue("conversation draft")
	parent := m.room.Name
	thread := parent + "/threads/test"
	m.changeThread(thread)
	m.focusCompose(chatEditor)
	m.editor.SetValue("thread draft")
	m.changeThread("")
	if m.editor.Value() != "conversation draft" {
		t.Fatalf("conversation draft = %q", m.editor.Value())
	}
	m.changeThread(thread)
	if m.editor.Value() != "thread draft" {
		t.Fatalf("thread draft = %q", m.editor.Value())
	}
}

func TestChatDeleteRequiresConfirmation(t *testing.T) {
	m := chatNavigationFixture(t)
	m.focusCompose(chatHistoryFocus)
	message, ok := m.selectedChatMessage()
	if !ok {
		t.Fatal("no selected message")
	}
	m.removeMessage(message)
	if m.actionPrompt == nil || !strings.Contains(ansi.Strip(m.View().Content), "Delete message") {
		t.Fatal("expected delete confirmation")
	}
	m.Handle(tea.KeyPressMsg{Code: 'n', Text: "n"})
	if m.actionPrompt != nil || m.actionBusy || len(m.messages.Items) != 1 {
		t.Fatal("cancel should leave the message alone")
	}
	m.removeMessage(message)
	cmd := m.Handle(tea.KeyPressMsg{Code: 'y', Text: "y"})
	if cmd == nil || !m.actionBusy {
		t.Fatal("confirmation should submit a command")
	}
}

func TestChatThreadHistoryShowsOnlyItsMessages(t *testing.T) {
	m := chatNavigationFixture(t)
	space := m.room.Name
	thread := googlechat.Thread{Name: space + "/threads/test"}
	now := time.Now()
	m.applyMessages([]googlechat.Message{
		{Name: space + "/messages/root", Thread: thread, CreateTime: now, Text: "root of thread"},
		{Name: space + "/messages/reply", Thread: thread, ThreadedReply: true, CreateTime: now.Add(time.Second), Text: "threaded reply"},
	}, false, true)
	m.focusCompose(chatHistoryFocus)
	frame := ansi.Strip(m.View().Content)
	if !strings.Contains(frame, "root of thread") || strings.Contains(frame, "threaded reply") {
		t.Fatal("main history should show the thread root only")
	}
	m.changeThread(thread.Name)
	m.loading = false // The root and reply in the fixture replace the HTTP fetch.
	frame = ansi.Strip(m.View().Content)
	if !strings.Contains(frame, "root of thread") || !strings.Contains(frame, "threaded reply") {
		t.Fatal("thread history should include its reply")
	}
}

func TestChatShowsServerQuoteAndThread(t *testing.T) {
	m := chatNavigationFixture(t)
	var messages []googlechat.Message
	err := json.Unmarshal([]byte(`[
   {"name":"spaces/a/messages/root","text":"Original note","sender":{"displayName":"Ada"},"thread":{"name":"spaces/a/threads/root"}},
   {"name":"spaces/a/messages/reply","text":"Thread response","thread":{"name":"spaces/a/threads/root"},"threadReply":true},
   {"name":"spaces/a/messages/quote","text":"Discussing the note","quotedMessageMetadata":{"name":"spaces/a/messages/root"}}
 ]`), &messages)
	if err != nil {
		t.Fatal(err)
	}
	m.applyMessages(messages, false, true)
	frame := ansi.Strip(m.View().Content)
	for _, want := range []string{"↳ Thread", "Quote · Ada · Original note", "Discussing the note"} {
		if !strings.Contains(frame, want) {
			t.Fatalf("main history is missing %q: %s", want, frame)
		}
	}
	if strings.Contains(frame, "Thread response") || strings.Contains(frame, "Open thread") {
		t.Fatal("a thread reply leaked into the main history")
	}
	m.focusCompose(chatHistoryFocus)
	m.restoreHistorySelection(chatHistoryKey{message: messages[0].Name})
	if cmd := m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd != nil || m.thread != "" {
		t.Fatal("Enter should leave the thread closed")
	}
	var open func() tea.Cmd
	m.addMessageCommands(func(label, shortcut, keywords string, action func() tea.Cmd) {
		if label == "google_chat.thread" {
			open = action
		}
	})
	if open == nil || open() == nil || m.thread != messages[0].Thread.Name {
		t.Fatal("the contextual command should open the selected thread")
	}
	m.loading = false
	frame = ansi.Strip(m.View().Content)
	if !strings.Contains(frame, "↳ Original note") || m.selectedConversationName() != m.thread {
		t.Fatal("active thread should have its own selected row")
	}
	if !strings.Contains(frame, "Thread response") || strings.Contains(frame, "Discussing the note") {
		t.Fatalf("wrong thread history: %s", frame)
	}
}

func TestChatReopensThreadFromConversationList(t *testing.T) {
	m := chatNavigationFixture(t)
	thread := m.room.Name + "/threads/test"
	m.applyMessages([]googlechat.Message{{Name: m.room.Name + "/messages/root", Text: "Thread topic", Thread: googlechat.Thread{Name: thread}}}, false, true)
	if strings.Contains(ansi.Strip(m.View().Content), "↳") {
		t.Fatal("unopened threads should have no indicator")
	}
	m.changeThread(thread)
	m.loading = false
	m.changeThread("")
	m.focusCompose(chatConversationList)
	m.moveSelection(1)
	if m.selectedConversationName() != thread {
		t.Fatal("expected the thread under its conversation")
	}
	if m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter}) == nil || m.thread != thread {
		t.Fatal("enter should reopen the listed thread")
	}
}

func TestChatEnterOpensFilesOnMessageWithThread(t *testing.T) {
	m := chatNavigationFixture(t)
	thread := m.room.Name + "/threads/test"
	name := m.room.Name + "/messages/with-files"
	m.applyMessages([]googlechat.Message{{
		Name: name, Thread: googlechat.Thread{Name: thread}, Text: "Files",
		Attachments: []googlechat.Attachment{{ContentName: "one.txt"}, {ContentName: "two.txt"}},
	}}, false, true)
	m.rememberOpenThread(thread, m.messages.Items)
	m.focusCompose(chatHistoryFocus)
	m.restoreHistorySelection(chatHistoryKey{message: name})
	m.Handle(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !m.OpenAttachmentDialog() || m.thread != "" {
		t.Fatal("Enter should list the files and keep the current conversation")
	}
}

func TestChatShowsQuoteAfterSendingWithSparseResponse(t *testing.T) {
	m := chatNavigationFixture(t)
	m.focusCompose(chatEditor)
	original := m.messages.Items[0]
	q := &googlechat.Quote{Name: original.Name, LastUpdateTime: time.Now()}
	sent := googlechat.Message{Name: "spaces/a/messages/sent", Text: "Sent reply"}
	m.finishChatSend(m.room.Name, chatDraft{quote: q}, nil, sent, nil)
	frame := ansi.Strip(m.View().Content)
	if !strings.Contains(frame, "Quote · Lucía Rojas · Hola") || !strings.Contains(frame, "Sent reply") {
		t.Fatalf("sent quote was not shown: %s", frame)
	}
}
