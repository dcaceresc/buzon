package app

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/config"
	"github.com/dcaceresc/buzon/i18n"
	"github.com/dcaceresc/buzon/internal/palette"
	"github.com/dcaceresc/buzon/tui"
)

func TestGoogleChatOpensFromPaletteAndReturns(t *testing.T) {
	t.Setenv("BUZON_GOOGLE_CHAT_CLIENT", filepath.Join(t.TempDir(), "missing.json"))
	m := newTestModel(t)
	initial := &recordingView{}
	m.current = initial
	binding := config.Keybinds.Global.CommandPalette
	m.Update(palette.KeyMsgFromBinding(binding))
	for _, char := range "google chat" {
		m.Update(tea.KeyPressMsg{Code: char, Text: string(char)})
	}
	_, action := m.Update(palette.KeyMsgFromBinding("enter"))
	if action == nil {
		t.Fatal("Google Chat command not found")
	}
	msg, ok := action().(tui.OpenGoogleChatMsg)
	if !ok {
		t.Fatal("unexpected Google Chat palette action")
	}
	m.Update(msg)
	if m.chat == nil || !strings.Contains(m.View().Content, "Google Chat") {
		t.Fatal("Chat view did not open")
	}
	m.Update(palette.KeyMsgFromBinding("esc"))
	if m.chat != nil || m.current != initial {
		t.Fatal("leaving Chat did not restore the previous view")
	}
}

func TestGoogleChatDirectConversationCommandIsAvailable(t *testing.T) {
	m := newTestModel(t)
	m.current = &recordingView{}
	m.Update(palette.KeyMsgFromBinding(config.Keybinds.Global.CommandPalette))
	for _, char := range "go to google chat conversation" {
		m.Update(tea.KeyPressMsg{Code: char, Text: string(char)})
	}
	_, cmd := m.Update(palette.KeyMsgFromBinding("enter"))
	if cmd == nil {
		t.Fatal("the command palette did not find the direct conversation command")
	}
	msg, ok := cmd().(tui.OpenGoogleChatMsg)
	if !ok || !msg.FindConversation {
		t.Fatal("the palette should request the chat conversation picker")
	}
	m.Update(msg)
	m.Update(tui.ChatPaletteMsg{View: m.chat, Commands: []tui.PaletteCommand{
		{Title: "Team", Action: func() tea.Msg { return "team" }},
		{Title: "Ana <ana@example.test>", Action: func() tea.Msg { return "ana" }},
	}})
	for _, char := range "ana@" {
		m.Update(tea.KeyPressMsg{Code: char, Text: string(char)})
	}
	_, cmd = m.Update(palette.KeyMsgFromBinding("enter"))
	if cmd == nil || cmd() != "ana" {
		t.Fatal("the active chat must route keyboard input to its conversation picker")
	}
}

func TestGoogleChatUsesTheSharedPaletteWithTheConfiguredBinding(t *testing.T) {
	original := config.Keybinds.Global
	t.Cleanup(func() { config.Keybinds.Global = original })
	config.Keybinds.Global.CommandPalette = "ctrl+g"
	config.Keybinds.Global.Cancel = "ctrl+q"
	m := newConfiguredModel(t)
	initial := &recordingView{}
	m.current = initial
	m.Update(tui.OpenGoogleChatMsg{})
	chat := m.chat
	m.Update(palette.KeyMsgFromBinding("ctrl+k"))
	if m.palette.IsOpen() {
		t.Fatal("Chat ignored the configured palette binding")
	}
	m.Update(palette.KeyMsgFromBinding("ctrl+g"))
	if !m.palette.IsOpen() || m.chat != chat || m.current != initial {
		t.Fatal("the configured shortcut did not open a palette over Chat")
	}
	m.Update(tea.PasteMsg{Content: i18n.GetManager().T("palette.settings")})
	m.Update(palette.KeyMsgFromBinding("esc"))
	if m.palette.IsOpen() || m.chat != chat || m.current != initial {
		t.Fatal("Escape should close just the palette")
	}
}

func TestGoogleChatPaletteCanNavigateOrQuit(t *testing.T) {
	for _, entry := range []struct {
		title string
		check func(*testing.T, *Model)
	}{
		{"palette.inbox", func(t *testing.T, m *Model) {
			if _, ok := m.current.(*tui.FolderInbox); !ok {
				t.Fatalf("the inbox command opened %T", m.current)
			}
		}},
		{"palette.settings", func(t *testing.T, m *Model) {
			if _, ok := m.current.(*tui.Settings); !ok {
				t.Fatalf("the settings command opened %T", m.current)
			}
		}},
		{"palette.quit", func(t *testing.T, m *Model) {
			if !m.quitting {
				t.Fatal("the quit command did not use the app's quit path")
			}
		}},
	} {
		t.Run(entry.title, func(t *testing.T) {
			m := newConfiguredModel(t)
			m.Update(tui.OpenGoogleChatMsg{})
			m.Update(palette.KeyMsgFromBinding(config.Keybinds.Global.CommandPalette))
			m.Update(tea.PasteMsg{Content: i18n.GetManager().T(entry.title)})
			_, action := m.Update(palette.KeyMsgFromBinding("enter"))
			if action == nil {
				t.Fatal("command was missing from the Chat palette")
			}
			m.Update(action())
			if m.chat != nil || m.palette.IsOpen() {
				t.Fatal("navigation away from Chat must close the Chat view and palette")
			}
			entry.check(t, m)
		})
	}
}
