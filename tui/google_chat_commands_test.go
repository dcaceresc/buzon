package tui

import (
	"os"
	"path/filepath"
	"testing"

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
	if err := keyring.Set("buzon-google-chat", "chat-commands", `{"refresh_token":"fixture","scope":"https://www.googleapis.com/auth/chat.messages.create"}`); err != nil {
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
		Name: "spaces/one/messages/1", Text: "A message",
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
	if n != 1 || cmd.Hint != "r" {
		t.Fatal("the selected history message should offer React with its shortcut")
	}
	m.Handle(cmd.Action())
	if m.emoji == nil || m.emoji.reactionMessage != "spaces/one/messages/1" || m.editor.Value() != "draft" {
		t.Fatal("the palette did not react to the selected message or preserve the draft")
	}
	m.Back()
	m.Back()
	for _, title := range []string{"Send", "React", "Attach"} {
		if n, _ := find(title); n != 0 {
			t.Fatalf("%s should be hidden while choosing a conversation", title)
		}
	}
}
