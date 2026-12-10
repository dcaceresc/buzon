package app

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/config"
	"github.com/dcaceresc/buzon/i18n"
	"github.com/dcaceresc/buzon/tui"
)

func TestAccountSetupEntryPointsAndBack(t *testing.T) {
	keys := config.Keybinds
	t.Cleanup(func() { config.Keybinds = keys })
	config.Keybinds.Global.Cancel = "esc"
	model := NewModel(&config.Config{}, nil, nil, false, nil, nil)
	model.Update(tea.WindowSizeMsg{Width: 110, Height: 32})
	assertView := func(key string) {
		t.Helper()
		label := i18n.GetManager().T("login." + key)
		view := ansi.Strip(model.View().Content)
		if !strings.Contains(view, label) {
			t.Fatalf("current view is missing %q:\n%s", label, view)
		}
	}

	assertView("your_email")
	model.Update(tea.PasteMsg{Content: "ana@gmail.com"})
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assertView("auth_method_prompt")
	model.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	model.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	assertView("app_password")
	model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	assertView("auth_method_prompt")
	model.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	assertView("your_email")

	model.Update(tui.GoToAddAccountMsg{})
	assertView("your_email")
	model.Update(tea.KeyPressMsg{Code: tea.KeyF2})
	assertView("protocol_label")

	model.Update(tui.GoToEditAccountMsg{AccountID: "existing", Protocol: "imap", Provider: "gmail", Email: "ana@gmail.com", AuthMethod: "oauth2"})
	assertView("edit_account")
	assertView("auth_method_label")
}
