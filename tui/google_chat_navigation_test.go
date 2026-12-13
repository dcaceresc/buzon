package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/backend/googlechat"
	"github.com/dcaceresc/buzon/config"
)

func chatNavigationFixture(t *testing.T) *GoogleChat {
	t.Helper()
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	m.service = &googlechat.Service{}
	m.Resize(110, 24)
	m.spaces.Items = []googlechat.Space{
		{Name: "spaces/a", Peer: googlechat.User{DisplayName: "Lucía Rojas", Email: "lucia@example.org"}, LastActiveTime: time.Now()},
		{Name: "spaces/b", DisplayName: "Equipo"},
	}
	m.room = &m.spaces.Items[0]
	m.applyMessages([]googlechat.Message{{Name: "spaces/a/messages/1", Text: "Hola", Sender: m.room.Peer}}, false, true)
	m.focusCompose(chatConversationList)
	return m
}

func TestChatUsesMailBindingsByFocus(t *testing.T) {
	previous := config.Keybinds
	t.Cleanup(func() { config.Keybinds = previous })
	kb := &config.Keybinds
	kb.Inbox.Open = "o"
	kb.Inbox.Filter = "g"
	kb.Global.NavDown = "s"
	kb.Global.NavUp = "w"
	kb.Email.Reply = "e"
	kb.Composer.NextField = "ctrl+n"
	kb.Composer.PrevField = "ctrl+p"
	m := chatNavigationFixture(t)
	press := func(key string) {
		t.Helper()
		msg, ok := keyPressFromString(key)
		if !ok {
			t.Fatal(key)
		}
		m.Handle(msg)
	}
	press("s")
	if m.selected != 1 || m.room.Name != "spaces/a" {
		t.Fatal("moving the cursor changed the open room")
	}
	press("w")
	press("g")
	m.Handle(tea.PasteMsg{Content: "equipo"})
	press("enter")
	if m.selectedSpaceName() != "spaces/b" || len(m.conversationRows()) != 1 {
		t.Fatal("filter failed")
	}
	m.Back()
	press("w")
	press("o")
	if m.composeFocus != chatHistoryFocus || m.editor.Focused() {
		t.Fatal("opening a conversation should focus history")
	}
	press("r")
	if m.emoji != nil || m.composeFocus != chatHistoryFocus {
		t.Fatal("legacy reaction shortcut is active")
	}
	press("e")
	if !m.editor.Focused() {
		t.Fatal("reply should focus the editor")
	}
	for _, r := range "rdews[]/" {
		m.Handle(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	if m.editor.Value() != "rdews[]/" {
		t.Fatalf("editor captured navigation keys: %q", m.editor.Value())
	}
	press("ctrl+n")
	if m.composeFocus != chatAttachButton {
		t.Fatal("next field should focus Attach")
	}
	press("ctrl+p")
	if !m.editor.Focused() {
		t.Fatal("previous field should return to editor")
	}
	m.Back()
	if m.exitDialog == nil || !strings.Contains(ansi.Strip(m.View().Content), "draft") {
		t.Fatal("missing mail exit dialog")
	}
	press("n")
	if !m.editor.Focused() || m.exitDialog != nil {
		t.Fatal("cancel should resume composing")
	}
	m.Back()
	press("y")
	if m.drafts[m.room.Name].text != "rdews[]/" || m.composeFocus != chatHistoryFocus {
		t.Fatal("exit should preserve the draft and return to history")
	}
}

func TestSnapshotChatNavigation(t *testing.T) {
	for _, background := range testBackgrounds[:2] {
		for _, profile := range []colorprofile.Profile{colorprofile.TrueColor, colorprofile.ANSI} {
			t.Run(fmt.Sprintf("%s-%v", background.name, profile), func(t *testing.T) {
				useTerminalBackground(t, background.bg, background.dark)
				useColorProfile(t, profile)
				RebuildStyles()
				m := chatNavigationFixture(t)
				for _, width := range []int{44, 75, 76, 100, 140} {
					m.Resize(width, 22)
					check := func(want string) {
						t.Helper()
						frame := ansi.Strip(m.View().Content)
						if !strings.Contains(frame, want) || len(strings.Split(frame, "\n")) != 22 {
							t.Fatalf("missing %q at %d:\n%s", want, width, frame)
						}
						for _, line := range strings.Split(frame, "\n") {
							if ansi.StringWidth(line) != width {
								t.Fatalf("invalid row at %d: %q", width, line)
							}
						}
					}
					m.focusCompose(chatConversationList)
					check("Equipo")
					m.focusCompose(chatHistoryFocus)
					check("Hola")
					h := m.historyPanel().Height
					m.focusCompose(chatEditor)
					check("Send")
					if m.historyPanel().Height != h {
						t.Fatal("history jumped on reply")
					}
					m.openMessageSearch()
					check("Search Chat")
					m.Back()
					if !m.editor.Focused() {
						t.Fatal("search changed focus")
					}
				}
			})
		}
	}
}

func TestChatPointerAndHiddenButtons(t *testing.T) {
	m := chatNavigationFixture(t)
	before := m.View().Content
	if !m.Hover(3, 2) || m.PointerShape() != "pointer" || m.View().Content == before || m.selected != 0 {
		t.Fatal("hover should highlight without moving selection")
	}
	m.Hover(-1, -1)
	m.focusCompose(chatEmojiButton)
	m.Resize(17, 16)
	if m.composeFocus != chatEditor {
		t.Fatal("hidden button retained focus")
	}
	m.Handle(tea.KeyPressMsg{Code: tea.KeyTab})
	if m.composeFocus != chatSendButton {
		t.Fatal("Tab must skip hidden buttons")
	}
}

func TestChatDeletesOnlySelectedDraftFile(t *testing.T) {
	m := chatNavigationFixture(t)
	m.focusCompose(chatAttachButton)
	m.drafts[m.room.Name] = chatDraft{files: []string{"first.txt", "second.txt", "third.txt"}}
	m.Handle(tea.KeyPressMsg{Code: tea.KeyDown})
	if !strings.Contains(ansi.Strip(m.View().Content), "2/3 second.txt") {
		t.Fatal("focused file should be visible")
	}
	m.Handle(tea.KeyPressMsg{Code: 'd', Text: "d"})
	if got := strings.Join(m.drafts[m.room.Name].files, ","); got != "first.txt,third.txt" {
		t.Fatalf("wrong attachment removed: %s", got)
	}
}
