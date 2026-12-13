package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/config"
	"github.com/zalando/go-keyring"
)

func TestChatFooterKeepsTheConfiguredPaletteShortcutOnNarrowLayouts(t *testing.T) {
	old := config.Keybinds.Global.CommandPalette
	t.Cleanup(func() { config.Keybinds.Global.CommandPalette = old })
	config.Keybinds.Global.CommandPalette = "ctrl+g"
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	for _, width := range []int{44, 110} {
		m.Resize(width, 18)
		_, hits := m.footer()
		if len(hits) < 2 || hits[0].Press != "ctrl+g" || hits[1].Press != "esc" {
			t.Fatalf("at width %d the menu or escape shortcut was hidden: %+v", width, hits)
		}
	}
}

func TestChatCommandsFollowTheFocusedPane(t *testing.T) {
	keyring.MockInit()
	client := filepath.Join(t.TempDir(), "client.json")
	if err := os.WriteFile(client, []byte(`{"installed":{"client_id":"chat-commands","client_secret":"fixture"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := keyring.Set("buzon-google-chat", "chat-commands", `{"refresh_token":"fixture","scope":"https://www.googleapis.com/auth/chat.messages https://www.googleapis.com/auth/chat.spaces https://www.googleapis.com/auth/chat.memberships"}`); err != nil {
		t.Fatal(err)
	}
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	service, err := googlechat.OpenPath(m.ctx, client)
	if err != nil || !service.CanSend() {
		t.Fatalf("the fixture account could not send messages: %v", err)
	}
	m.service = service
	m.Resize(96, 24)
	m.room = &googlechat.Space{Name: "spaces/one"}
	m.spaces.Items = []googlechat.Space{*m.room}
	m.beginCompose()
	m.editor.SetValue("draft")
	m.applyMessages([]googlechat.Message{{
		Name: "spaces/one/messages/1", Text: "A message", LocalAuthor: true, CreateTime: time.Now(),
		Thread:      googlechat.Thread{Name: "spaces/one/threads/one"},
		Attachments: []googlechat.Attachment{{ContentName: "image.png"}},
	}}, false, true)

	find := func(title string) (matches int, command PaletteCommand) {
		for _, item := range m.PaletteCommands() {
			if item.Title == title {
				matches++
				command = item
			}
		}
		return matches, command
	}
	if n, _ := find("Send"); n != 1 {
		t.Fatal("the draft should offer one Send command")
	}
	if n, _ := find("React"); n != 0 {
		t.Fatal("the editor should not offer a reaction to an unselected message")
	}
	m.focusCompose(chatHistoryFocus)
	n, cmd := find("React")
	if n != 1 || cmd.Hint != "g" {
		t.Fatal("the selected history message should offer React in the palette")
	}
	m.Handle(cmd.Action())
	if m.emoji == nil || m.emoji.reactionMessage != "spaces/one/messages/1" || m.editor.Value() != "draft" {
		t.Fatal("the palette did not react to the selected message or preserve the draft")
	}
	m.Back()
	m.handleCompose(tea.KeyPressMsg{Code: '[', Text: "["})
	for _, title := range []string{"Send", "React", "Attach"} {
		if n, _ := find(title); n != 0 {
			t.Fatalf("%s should be hidden while choosing a conversation", title)
		}
	}
	for _, creation := range []struct {
		title, hint string
		key         tea.KeyPressMsg
	}{
		{"New direct message", "ctrl+n", tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl}},
		{"New group chat", "alt+g", tea.KeyPressMsg{Code: 'g', Mod: tea.ModAlt}},
		{"New space", "alt+n", tea.KeyPressMsg{Code: 'n', Mod: tea.ModAlt}},
	} {
		if n, cmd := find(creation.title); n != 1 || cmd.Hint != creation.hint {
			t.Fatalf("missing direct shortcut for %s: %+v", creation.title, cmd)
		}
		m.Handle(creation.key)
		if m.actionPrompt == nil || m.actionPrompt.title != creation.title {
			t.Fatalf("%s did not open the %s prompt", creation.hint, creation.title)
		}
		m.Back()
	}
	for _, title := range []string{"New conversation", "List options", "More actions"} {
		if n, _ := find(title); n != 0 {
			t.Fatalf("%s should not be in the command palette", title)
		}
	}

	checkFooter := func(hidden ...string) {
		t.Helper()
		for _, width := range []int{44, 110} {
			m.Resize(width, 24)
			for _, hint := range m.chatHints() {
				for _, key := range hidden {
					if hint.key == key {
						t.Fatalf("at width %d, %s belongs in the command palette only", width, key)
					}
				}
			}
		}
	}
	checkFooter("ctrl+n", "alt+g", "alt+n", "m")
	m.focusCompose(chatEditor)
	checkFooter("alt+a", "alt+e", "alt+m", "alt+s")
	m.focusCompose(chatHistoryFocus)
	checkFooter("g", "t", "c", "d", "e", "m", "v", "u")
	if n, _ := find("More actions"); n != 0 {
		t.Fatal("history should list the commands directly")
	}
	m.Handle(tea.KeyPressMsg{Code: 'd', Text: "d"})
	if m.actionPrompt == nil {
		t.Fatal("delete needs confirmation")
	}
	m.Back()
	old := config.Keybinds
	t.Cleanup(func() { config.Keybinds = old })
	config.Keybinds.Email.Reply = "t"
	if _, thread := find("Open thread"); thread.Hint != "" {
		t.Fatalf("thread shortcut conflicts with mail reply: %+v", thread)
	}
	config.Keybinds.Chat.Quote = "b"
	if count, quote := find("Quote message"); count != 1 || quote.Hint != "b" {
		t.Fatalf("missing personalized quote shortcut: %+v", quote)
	}
	m.Handle(tea.KeyPressMsg{Code: 'b', Text: "b"})
	if m.quote == nil || !m.editor.Focused() {
		t.Fatal("personalized quote shortcut did not start a reply")
	}
	m.editor.Reset()
	for _, letter := range "tcegu" {
		m.Handle(tea.KeyPressMsg{Code: letter, Text: string(letter)})
	}
	if got := m.editor.Value(); !strings.Contains(got, "tcegu") {
		t.Fatalf("shortcuts intercepted editor text: %q", got)
	}
}
