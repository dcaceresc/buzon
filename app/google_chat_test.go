package app

import (
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/config"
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
