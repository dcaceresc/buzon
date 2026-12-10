package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/config"
	"github.com/dcaceresc/buzon/i18n"
	"github.com/zalando/go-keyring"
)

func TestGoogleChatSetupChecksClientAndStartsAuthorization(t *testing.T) {
	keyring.MockInit()
	path := filepath.Join(t.TempDir(), "desktop-client.json")
	t.Setenv("BUZON_GOOGLE_CHAT_CLIENT", path)
	m := NewGoogleChat()
	t.Cleanup(m.Close)
	m.Resize(180, 24)
	m.SetEmailAccounts([]config.Account{{Email: "person@example.com"}})

	m.Handle(m.Init(false, true)())
	if m.setup == nil || m.loading || m.CanOpenCommands() {
		t.Fatal("missing client should open the setup guide")
	}
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	for range len(chatSetupSteps) - 1 {
		if cmd := m.Handle(enter); cmd != nil {
			t.Fatal("advancing a guide step unexpectedly scheduled work")
		}
	}
	screen := ansi.Strip(m.View().Content)
	if !strings.Contains(screen, path) || !strings.Contains(screen, i18n.GetManager().T("google_chat.setup_check")) {
		t.Fatalf("missing path or connection action in %q", screen)
	}
	if m.Handle(tea.KeyPressMsg{Code: 'p', Text: "p"}) == nil {
		t.Fatal("could not copy the destination path")
	}
	if err := os.WriteFile(path, []byte(`{"web":{"client_id":"fixture","client_secret":"fixture"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	verify := m.Handle(enter)
	if verify == nil {
		t.Fatal("verify action did not schedule a client check")
	}
	m.Handle(verify())
	if m.setup == nil || m.setup.status != i18n.GetManager().T("google_chat.setup_client_invalid") || m.loading {
		t.Fatal("a web client should keep the guide open with a validation error")
	}
	if err := os.WriteFile(path, []byte(`{"installed":{"client_id":"fixture","client_secret":"fixture"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	verify = m.Handle(enter)
	if auth := m.Handle(verify()); auth == nil || m.setup != nil || !m.waitingForGoogle ||
		m.pendingChatEmail != "" || !m.useDaemon {
		t.Fatal("a valid desktop client should allow choosing a Google account without leaving the view")
	}
}
