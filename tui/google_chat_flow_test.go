package tui

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/config"
	"github.com/zalando/go-keyring"
)

func TestChatActivityKeepsSelectionAndUnreadAfterOpeningOlderResult(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(100, 14)
	m.SetActivity(&ChatActivity{})
	old := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	newer := old.Add(time.Minute)
	m.service = &googlechat.Service{}
	m.spaces.Items = []googlechat.Space{{Name: "spaces/one"}, {Name: "spaces/two"}}
	m.room = &m.spaces.Items[1]
	m.focusCompose(chatConversationList)
	m.ApplyActivity([]googlechat.Notification{{Space: "spaces/two", Created: newer}})
	if m.spaces.Items[0].Name != "spaces/two" || m.selectedSpaceName() != "spaces/one" || !m.unread("spaces/two") {
		t.Fatalf("unexpected sort, selection or unread state: %+v", m.spaces.Items)
	}
	room := m.spaces.Items[0]
	m.room = &room
	m.toggleUnread()
	if len(m.conversationRows()) != 1 || m.selectedSpaceName() != room.Name {
		t.Fatal("unread filter did not show the pending conversation")
	}
	m.readLimit = old
	m.applyMessages([]googlechat.Message{
		{Name: "spaces/two/messages/old", Text: "old", CreateTime: old},
		{Name: "spaces/two/messages/new", Text: "new", CreateTime: newer},
	}, false, true)
	m.composeFocus = chatHistoryFocus
	m.resizeHistory()
	m.readVisibleHistory()
	if !m.unread(room.Name) {
		t.Fatal("opening an older target cleared newer activity")
	}
	m.moveHistorySelection(1)
	if m.unread(room.Name) || len(m.conversationRows()) != 0 {
		t.Fatal("moving through the visible history should clear pending activity")
	}
}

func TestChatDraftSurvivesCloseWithImportedGIFAndMissingFile(t *testing.T) {
	keyring.MockInit()
	path := filepath.Join(t.TempDir(), "client.json")
	if err := os.WriteFile(path, []byte(`{"installed":{"client_id":"draft-test","client_secret":"fixture"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"one", "two"} {
		if err := keyring.Set("buzon-google-chat", "draft-test:account:"+id, `{"refresh_token":"fixture","profile":{"subject":"123"}}`); err != nil {
			t.Fatal(err)
		}
	}
	room := googlechat.Space{Name: "spaces/draft-flow"}
	t.Cleanup(func() {
		for _, id := range []string{"one", "two"} {
			_ = config.SaveChatDraft(id, room.Name, config.ChatDraft{})
		}
	})
	m := NewGoogleChat()
	defer m.Close()
	one, err := googlechat.OpenAccount(m.ctx, path, "one")
	if err != nil {
		t.Fatal(err)
	}
	m.service, m.room = one, &room
	m.draftLoaded[m.draftKey(room.Name)] = true
	m.beginCompose()
	m.editor.SetValue("unsent")
	gif := chatTestGIF(t)
	temporary, stop, err := stageChatGIF(m.ctx, gif)
	if err != nil || !stop() {
		t.Fatalf("stage GIF: %v", err)
	}
	m.importedGIFs = map[string]struct{}{temporary: {}}
	m.importedGIFData[temporary] = gif
	missing := filepath.Join(t.TempDir(), "missing.pdf")
	m.drafts[room.Name] = chatDraft{files: []string{missing, temporary}, requestID: "stable"}
	stale := m.draftSave(room.Name, chatDraft{text: "stale"})
	m.Close()
	if err := stale(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(temporary); !os.IsNotExist(err) {
		t.Fatalf("previous temporary GIF remains: %v", err)
	}

	reopened := NewGoogleChat()
	defer reopened.Close()
	one, err = googlechat.OpenAccount(reopened.ctx, path, "one")
	if err != nil {
		t.Fatal(err)
	}
	reopened.service, reopened.room = one, &room
	key := reopened.draftKey(room.Name)
	reopened.applyLoadedChatDraft(key, loadChatDraft(reopened.ctx, key))
	draft := reopened.drafts[room.Name]
	if reopened.editor.Value() != "unsent" || len(draft.files) != 2 || !draft.missing[missing] || draft.requestID != "stable" {
		t.Fatalf("draft was not restored: %+v", draft)
	}
	if data, err := os.ReadFile(draft.files[1]); err != nil || !bytes.Equal(data, gif) {
		t.Fatalf("import was not restored: %v", err)
	}
	other, err := config.LoadChatDraft("two", room.Name)
	if err != nil || other.Text != "" {
		t.Fatalf("draft leaked into another account: %+v, %v", other, err)
	}
	reopened.finishChatSend(room.Name, draft, nil, googlechat.Message{}, googlechat.ErrNetwork)
	if reopened.drafts[room.Name].text != "unsent" {
		t.Fatal("failed send discarded the draft")
	}
	reopened.saveChatDraftNow()
	if err := finishPersistedChatSend(key, reopened.draftWriters[key]); err != nil {
		t.Fatal(err)
	}
	reopened.finishChatSend(room.Name, draft, nil, googlechat.Message{}, nil)
	if saved, err := config.LoadChatDraft("one", room.Name); err != nil || len(saved.Files) != 0 || saved.Text != "" {
		t.Fatalf("successful send left a stored draft: %+v, %v", saved, err)
	}
}

func TestChatSearchCancelsCurrentRequestOnScopeChangeAndEscape(t *testing.T) {
	m := NewGoogleChat()
	defer m.Close()
	m.room = &googlechat.Space{Name: "spaces/one"}
	m.openMessageSearch()
	m.search.input.SetValue("message")
	cmd := m.handleMessageSearch(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil || !m.search.loading {
		t.Fatal("Enter should start searching")
	}
	m.handleMessageSearch(tea.KeyPressMsg{Code: tea.KeyTab})
	if m.search.loading || m.search.query != "" || m.search.space != m.room.Name || m.search.input.Value() != "message" {
		t.Fatal("changing scope should keep the input and cancel the old query")
	}
	if !m.Back() || m.search != nil || m.room == nil {
		t.Fatal("Escape should dismiss search and leave the conversation")
	}
}
