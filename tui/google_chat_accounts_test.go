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

func TestChatTabsIncludeMailAccountsAndSwitchWithMouse(t *testing.T) {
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
	commands := m.PaletteCommands()
	want := []string{"Switch account", "Disconnect", "Authorize", "Refresh", "Search Chat messages", "Unread only", "Message search filters", "Mentions of me"}
	if len(commands) != len(want) {
		t.Fatalf("unexpected commands: %+v", commands)
	}
	for i, title := range want {
		if commands[i].Title != title {
			t.Fatalf("command %d = %q, want %q", i, commands[i].Title, title)
		}
	}
	if cmd := m.Handle(tea.KeyPressMsg{Code: 'd', Text: "d"}); cmd != nil || m.loading || !m.service.Connected() {
		t.Fatal("mail delete key must never disconnect Chat")
	}
	firstLine, _, _ := strings.Cut(ansi.Strip(m.View().Content), "\n")
	if len(m.accountTabs) != 2 || m.activeChatAccountTab() != 0 || !strings.Contains(firstLine, "first@example.test") || !strings.Contains(firstLine, "second@example.test") || strings.Contains(firstLine, "mail-only-secret") {
		t.Fatalf("expected one visible tab per mail address: %q", firstLine)
	}
	for _, key := range []tea.KeyPressMsg{
		{Code: tea.KeyRight, Mod: tea.ModAlt}, {Code: 's', Mod: tea.ModAlt},
	} {
		if cmd := m.Handle(key); cmd != nil || m.activeChatAccountTab() != 0 {
			t.Fatalf("removed account shortcut %q still switched accounts", key.String())
		}
	}
	for _, key := range []tea.KeyPressMsg{{Code: tea.KeyRight}, {Code: 'l', Text: "l"}} {
		if cmd := m.Handle(key); cmd != nil || m.activeChatAccountTab() != 1 {
			t.Fatal("next tab should select the unlinked account without starting OAuth")
		}
		cmd := m.Handle(tea.KeyPressMsg{Code: 'h', Text: "h"})
		if cmd == nil || m.Handle(cmd()) == nil || m.activeChatAccountTab() != 0 {
			t.Fatal("previous tab should reopen the linked account")
		}
		m.loading = false
	}
	_, spans := m.chatTabSpans()
	if cmd := m.Handle(tea.MouseClickMsg{Button: tea.MouseLeft, X: spans[1].x0, Y: 0}); cmd != nil {
		t.Fatal("navigating to an unlinked account must not start OAuth")
	}
	if m.activeChatAccountTab() != 1 || m.service.Connected() || !strings.Contains(ansi.Strip(m.View().Content), "Press enter to connect second@example.test") {
		t.Fatal("the unlinked mail account should be selected and offer Google authorization")
	}
	_, spans = m.chatTabSpans()
	if cmd := m.Handle(tea.MouseClickMsg{Button: tea.MouseLeft, X: spans[0].x0, Y: 0}); cmd == nil ||
		m.Handle(cmd()) == nil || m.activeChatAccountTab() != 0 || !m.service.Connected() {
		t.Fatal("clicking the linked account should reopen its conversations")
	}
	m.loading = false
	picker := m.chatAccountPalette()().(ChatPaletteMsg)
	if len(picker.Commands) != 3 || picker.Commands[0].Hint != "✓" || picker.Commands[1].Hint != "" {
		t.Fatalf("the selector did not distinguish the active account: %+v", picker.Commands)
	}
	m.Handle(picker.Commands[1].Action())
	if m.activeChatAccountTab() != 1 {
		t.Fatal("the account selector did not switch to the second address")
	}
}
