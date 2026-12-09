package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/config"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/zalando/go-keyring"
)

func TestChatSwitchAccountsKeepsDraftsAndWatchSeparate(t *testing.T) {
	keyring.MockInit()
	path := filepath.Join(t.TempDir(), "google-chat-client.json")
	if err := os.WriteFile(path, []byte(`{"installed":{"client_id":"test-chat","client_secret":"fixture"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	for id, subject := range map[string]string{"first": "101", "second": "202"} {
		if err := keyring.Set("buzon-google-chat", "test-chat:account:"+id,
			`{"refresh_token":"fixture-`+id+`","profile":{"subject":"`+subject+`"}}`); err != nil {
			t.Fatal(err)
		}
	}

	m := NewGoogleChat()
	defer m.Close()
	service, err := googlechat.OpenAccount(m.ctx, path, "first")
	if err != nil {
		t.Fatal(err)
	}
	m.service = service
	space := googlechat.Space{Name: "spaces/shared"}
	m.room = &space
	m.beginCompose()
	m.editor.SetValue("Borrador en primera cuenta")
	ctx, cancel := context.WithCancel(m.ctx)
	defer cancel()
	m.watch = &chatWatch{ctx: ctx, cancel: cancel}
	m.messages.Items = []googlechat.Message{{Text: "Mensaje privado de primera cuenta"}}

	switchTo := func(id string) {
		t.Helper()
		cmd := m.switchChatAccount(id)
		if cmd == nil || m.Handle(cmd()) == nil {
			t.Fatalf("switching to %s should queue that account's conversation list", id)
		}
		if m.service.Account().ID != id || m.room != nil || len(m.messages.Items) != 0 || m.watch != nil {
			t.Fatalf("switch to %s retained the previous session's data", id)
		}
		// Do not run the conversation fetch against Google.
		m.loading = false
		m.room = &space
		m.beginCompose()
	}

	switchTo("second")
	if ctx.Err() == nil || m.editor.Value() != "" {
		t.Fatal("the switch should cancel the old watch and start with this account's own draft")
	}
	m.editor.SetValue("Borrador en segunda cuenta")
	switchTo("first")
	if m.editor.Value() != "Borrador en primera cuenta" {
		t.Fatal("the first account's draft was not restored")
	}
	switchTo("second")
	if m.editor.Value() != "Borrador en segunda cuenta" {
		t.Fatal("the second account's draft was not restored")
	}
}

func TestChatTabsIncludeMailAccountsAndSwitchWithArrows(t *testing.T) {
	keyring.MockInit()
	path := filepath.Join(t.TempDir(), "client.json")
	if err := os.WriteFile(path, []byte(`{"installed":{"client_id":"tabs","client_secret":"fixture"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := keyring.Set("buzon-google-chat", "tabs:account:linked", `{"refresh_token":"fixture","profile":{"subject":"123","email":"First@example.test"}}`); err != nil {
		t.Fatal(err)
	}
	m := NewGoogleChat()
	defer m.Close()
	m.Resize(88, 24)
	m.SetEmailAccounts([]config.Account{
		{Email: "first@example.test", Password: "mail-only-secret"},
		{Email: "second@example.test"},
		{Email: "SECOND@example.test"},
	})
	service, err := googlechat.OpenAccount(m.ctx, path, "linked")
	if err != nil {
		t.Fatal(err)
	}
	m.activateChatAccount(service)
	m.loading = false
	firstLine, _, _ := strings.Cut(ansi.Strip(m.View().Content), "\n")
	if len(m.accountTabs) != 2 || m.activeChatAccountTab() != 0 || !strings.Contains(firstLine, "first@example.test") || !strings.Contains(firstLine, "second@example.test") || strings.Contains(firstLine, "mail-only-secret") {
		t.Fatalf("expected one visible tab per mail address: %q", firstLine)
	}
	if cmd := m.Handle(tea.KeyPressMsg{Code: tea.KeyRight}); cmd != nil {
		t.Fatal("navigating to an unlinked account must not start OAuth")
	}
	if m.activeChatAccountTab() != 1 || m.service.Connected() || !strings.Contains(ansi.Strip(m.View().Content), "Press Enter to connect second@example.test") {
		t.Fatal("the unlinked mail account should be selected and offer Google authorization")
	}
	if cmd := m.Handle(tea.KeyPressMsg{Code: tea.KeyLeft}); cmd == nil || m.Handle(cmd()) == nil || m.activeChatAccountTab() != 0 || !m.service.Connected() {
		t.Fatal("the left arrow should reopen the authorized account")
	}
	m.loading = false
	_, spans := m.chatTabSpans()
	m.Handle(tea.MouseClickMsg{Button: tea.MouseLeft, X: spans[1].x0, Y: 0})
	if m.activeChatAccountTab() != 1 {
		t.Fatal("clicking the top tab should select the second address")
	}
}
