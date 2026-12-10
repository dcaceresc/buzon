package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/dcaceresc/buzon/i18n"
)

func TestGuidedLoginRecognizesProvider(t *testing.T) {
	for _, tc := range []struct {
		domain, provider, auth, help string
	}{
		{"gmail.com", "gmail", "password", "support.google.com"},
		{"GOOGLEMAIL.COM", "gmail", "password", "support.google.com"},
		{"icloud.com", "icloud", "password", "support.apple.com"},
		{"me.com", "icloud", "password", "support.apple.com"},
		{"mac.com", "icloud", "password", "support.apple.com"},
		{"outlook.com", "outlook", "oauth2", "setup-guides/outlook"},
		{"hotmail.com", "outlook", "oauth2", "setup-guides/outlook"},
		{"live.com", "outlook", "oauth2", "setup-guides/outlook"},
		{"msn.com", "outlook", "oauth2", "setup-guides/outlook"},
	} {
		t.Run(tc.domain, func(t *testing.T) {
			m := NewLogin(false)
			m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
			email := "ana+work@" + tc.domain
			m.inputs[inputEmail].SetValue(" " + email + " ")
			_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd != nil {
				if _, submitted := cmd().(Credentials); submitted {
					t.Fatal("the email step submitted credentials")
				}
			}
			if tc.provider != "icloud" {
				if m.step != loginAuthMethodStep {
					t.Fatal("Gmail and Outlook should offer both authentication methods")
				}
				requireAuthMethodTip(t, m, "login.tip_guided_oauth")
				m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
				tip := "login.tip_google_app_password"
				if tc.provider == "outlook" {
					tip = "login.tip_outlook_app_password"
				}
				requireAuthMethodTip(t, m, tip)
				if tc.auth == "oauth2" {
					m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
				}
				m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			}
			view := m.View().Content
			if !strings.Contains(view, tc.help) {
				t.Fatalf("authentication screen is missing its help link: %s", ansi.Strip(view))
			}
			var password string
			if tc.auth == "password" {
				_, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
				if cmd != nil {
					t.Fatal("empty app password was accepted")
				}
				password = "test-app-password"
				m.inputs[inputPassword].SetValue(password)
				if strings.Contains(ansi.Strip(m.View().Content), password) {
					t.Fatal("app password was shown in clear text")
				}
			}
			_, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			if cmd == nil {
				t.Fatal("confirmation did not submit credentials")
			}
			got, ok := cmd().(Credentials)
			if !ok || got.Host != email || got.Provider != tc.provider || got.AuthMethod != tc.auth || got.Password != password || got.Protocol != protocolIMAP {
				t.Fatalf("unexpected credentials: %#v", got)
			}
		})
	}
}

func requireAuthMethodTip(t *testing.T, m *Login, key string) {
	t.Helper()
	view := strings.ReplaceAll(ansi.Strip(m.View().Content), "│", "")
	text := strings.Join(strings.Fields(view), " ")
	if tip := i18n.GetManager().T(key); !strings.Contains(text, tip) {
		t.Fatalf("missing authentication tip %q in %q", tip, text)
	}
}

func TestGuidedLoginValidatesEmailAndKeepsUnknownDomainForManualSetup(t *testing.T) {
	m := NewLogin(true)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	for _, bad := range []string{"", "ana", "ana@", "Ana <ana@gmail.com>"} {
		m.inputs[inputEmail].SetValue(bad)
		m.Update(enter)
		if m.step != loginEmailStep || m.focusIndex != inputEmail || m.inputError != "login.invalid_email" {
			t.Fatalf("accepted invalid address %q", bad)
		}
	}

	const email = "ana@gmail.com.example.org"
	m.inputs[inputEmail].SetValue(email)
	m.Update(enter)
	if m.step != loginProviderStep || !strings.Contains(ansi.Strip(m.View().Content), i18n.GetManager().T("login.work_provider_prompt")) {
		t.Fatal("unknown domain should prompt for the work or school provider")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	m.Update(enter)
	if m.step != loginManualStep || m.provider() != "custom" || m.layout().rowOf(inputIMAPServer) < 0 {
		t.Fatal("Other should open the custom IMAP form")
	}
	m.inputs[inputIMAPServer].SetValue("imap.example.org")
	m.inputs[inputSMTPServer].SetValue("smtp.example.org")
	m.focusField(inputInsecure)
	_, cmd := m.Update(enter)
	if cmd == nil {
		t.Fatal("custom server form did not submit")
	}
	got := cmd().(Credentials)
	if got.Host != email || got.Provider != "custom" || got.IMAPServer != "imap.example.org" || got.SMTPServer != "smtp.example.org" {
		t.Fatalf("unexpected custom account: %#v", got)
	}
}

func TestGuidedLoginWorkProvidersUseExistingOAuth(t *testing.T) {
	for _, tc := range []struct {
		choice   loginChoice
		provider string
		guide    string
	}{
		{loginGoogleWorkspace, "gmail", "setup-guides/gmail"},
		{loginMicrosoft365, "outlook", "setup-guides/outlook"},
	} {
		t.Run(tc.provider, func(t *testing.T) {
			m := NewLogin(true)
			m.Update(tea.WindowSizeMsg{Width: 88, Height: 20})
			const email = "ana@instituto.example"
			m.inputs[inputEmail].SetValue(email)
			enter := tea.KeyPressMsg{Code: tea.KeyEnter}
			m.Update(enter)
			if tc.choice == loginMicrosoft365 {
				m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
			}
			if m.step != loginProviderStep || m.providerChoice != tc.choice {
				t.Fatal("expected the work provider to be selected")
			}
			m.Update(enter)
			m.Update(enter)
			if view := m.View().Content; !strings.Contains(view, tc.guide) {
				t.Fatalf("authorization screen is missing its setup guide: %s", ansi.Strip(view))
			}
			_, cmd := m.Update(enter)
			if cmd == nil {
				t.Fatal("authorization did not submit credentials")
			}
			got := cmd().(Credentials)
			if got.Host != email || got.Provider != tc.provider || got.AuthMethod != "oauth2" || got.Protocol != protocolIMAP {
				t.Fatalf("unexpected work account credentials: %#v", got)
			}

			m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
			if m.step != loginAuthMethodStep || m.authChoice != loginOAuth {
				t.Fatal("back should return to the authentication choices")
			}
			m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
			if m.step != loginProviderStep || m.providerChoice != tc.choice || m.inputs[inputEmail].Value() != email || m.useOAuth2 {
				t.Fatal("back should return to the provider menu and preserve its choice and address")
			}
			m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
			if m.step != loginEmailStep || m.inputs[inputEmail].Value() != email {
				t.Fatal("back from the provider menu should return to the address")
			}
		})
	}
}

func TestGuidedLoginOutlookAppPasswordExplainsCompatibility(t *testing.T) {
	for _, tc := range []struct {
		email, help string
		work        bool
	}{
		{"ana@outlook.com", "how-to-get-and-use-app-passwords", false},
		{"ana@instituto.example", "manage-app-passwords-for-a-work-or-school-account", true},
	} {
		t.Run(tc.email, func(t *testing.T) {
			m := NewLogin(false)
			m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
			enter := tea.KeyPressMsg{Code: tea.KeyEnter}
			m.Update(tea.PasteMsg{Content: tc.email})
			m.Update(enter)
			if tc.work {
				m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
				m.Update(enter)
			}
			if !strings.Contains(ansi.Strip(m.View().Content), i18n.GetManager().T("login.microsoft_oauth_option")) {
				t.Fatal("Microsoft OAuth should be offered alongside the app password")
			}
			m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
			requireAuthMethodTip(t, m, "login.tip_outlook_app_password")
			m.Update(enter)
			requireAuthMethodTip(t, m, "login.tip_outlook_app_password")
			if !strings.Contains(m.View().Content, tc.help) {
				t.Fatal("Microsoft app password help is missing")
			}
			const password = "test-app-password"
			m.Update(tea.PasteMsg{Content: password})
			_, cmd := m.Update(enter)
			if cmd == nil {
				t.Fatal("app password did not submit credentials")
			}
			got := cmd().(Credentials)
			if got.Host != tc.email || got.Provider != "outlook" || got.AuthMethod != "password" || got.Password != password {
				t.Fatalf("unexpected credentials: %#v", got)
			}
		})
	}
}

func TestGuidedLoginGoogleWorkspaceAppPassword(t *testing.T) {
	m := NewLogin(true)
	m.Update(tea.WindowSizeMsg{Width: 84, Height: 20})
	const email = "ana@instituto.example"
	m.Update(tea.PasteMsg{Content: email})
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	m.Update(enter)
	m.Update(enter)
	if m.step != loginAuthMethodStep {
		t.Fatal("Google Workspace should ask which authentication method to use")
	}
	view := ansi.Strip(m.View().Content)
	for _, label := range []string{"login.google_oauth_option", "login.app_password"} {
		if !strings.Contains(view, i18n.GetManager().T(label)) {
			t.Fatalf("Google authentication choices are missing %s: %s", label, view)
		}
	}
	l := m.layout()
	for row, line := range l.lines[l.start : l.start+l.visible] {
		if line.choice == loginAppPassword {
			m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: l.innerX + 2, Y: l.innerY + row})
			break
		}
	}
	if m.step != loginAuthStep || m.focusIndex != inputPassword || m.useOAuth2 {
		t.Fatal("clicking App password should focus the password field")
	}
	if _, cmd := m.Update(enter); cmd != nil {
		t.Fatal("an empty app password was accepted")
	}
	const password = "test-app-password"
	m.Update(tea.PasteMsg{Content: password})
	if strings.Contains(ansi.Strip(m.View().Content), password) {
		t.Fatal("app password was shown in clear text")
	}
	_, cmd := m.Update(enter)
	if cmd == nil {
		t.Fatal("app password did not submit credentials")
	}
	got := cmd().(Credentials)
	if got.Host != email || got.Provider != "gmail" || got.AuthMethod != "password" || got.Password != password {
		t.Fatalf("unexpected credentials: %#v", got)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.step != loginAuthMethodStep || m.inputs[inputPassword].Value() != "" {
		t.Fatal("going back should clear the password and offer both methods again")
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	m.Update(enter)
	if m.step != loginAuthStep || !m.useOAuth2 {
		t.Fatal("switching to OAuth should open Google authorization")
	}
}

func TestGuidedLoginWorkProviderCanBeClicked(t *testing.T) {
	m := NewLogin(true)
	m.Update(tea.WindowSizeMsg{Width: 72, Height: 20})
	m.Update(tea.PasteMsg{Content: "ana@instituto.example"})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	l := m.layout()
	for row, line := range l.lines[l.start : l.start+l.visible] {
		if line.choice != loginOtherProvider {
			continue
		}
		x, y := l.innerX+2, l.innerY+row
		if !m.Hover(x, y) || m.PointerShape() != pointerShapeHand {
			t.Fatal("the provider option should react to hover")
		}
		m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: x, Y: y})
		if m.step != loginManualStep || m.provider() != "custom" {
			t.Fatal("clicking Other should open manual setup")
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		if m.step != loginProviderStep || m.providerChoice != loginOtherProvider {
			t.Fatal("back from manual setup should return to the provider menu")
		}
		return
	}
	t.Fatal("Other provider option is not visible")
}

func TestGuidedLoginBackClearsPasswordAndRedetectsProvider(t *testing.T) {
	m := NewLogin(true)
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	m.inputs[inputEmail].SetValue("ana@gmail.com")
	m.Update(enter)
	m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m.Update(enter)
	m.inputs[inputPassword].SetValue("test-app-password")
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.step != loginEmailStep || m.inputs[inputEmail].Value() != "ana@gmail.com" || m.inputs[inputPassword].Value() != "" {
		t.Fatal("going back should preserve the email and discard its password")
	}

	m.inputs[inputEmail].SetValue("ana@outlook.com")
	m.Update(enter)
	m.Update(enter)
	_, cmd := m.Update(enter)
	if cmd == nil {
		t.Fatal("Outlook authorization did not submit")
	}
	creds := cmd().(Credentials)
	if creds.Provider != "outlook" || creds.AuthMethod != "oauth2" || creds.Password != "" {
		t.Fatalf("unexpected Outlook credentials: %#v", creds)
	}
	m.AddOAuthStatus("Waiting for authorization")
	_, cmd = m.Update(enter)
	if cmd != nil || m.step != loginAuthStep {
		t.Fatal("another authorization was started while OAuth was running")
	}
}

func TestGuidedLoginAdvancedSetupIsClickable(t *testing.T) {
	m := NewLogin(true)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	l := m.layout()
	for _, hit := range l.screen.hits {
		if hit.Press != "f2" {
			continue
		}
		_, cmd := m.Update(tea.MouseClickMsg{Button: tea.MouseLeft, X: l.screen.footerX + hit.X0, Y: l.screen.footerY})
		m.Update(hintKey(t, cmd))
		if m.step != loginManualStep || m.focusIndex != inputProtocol || m.layout().rowOf(inputProtocol) < 0 {
			t.Fatal("advanced setup should open the full form focused on its protocol")
		}
		m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
		if m.step != loginEmailStep {
			t.Fatal("back from manual setup should return to the email step")
		}
		return
	}
	t.Fatal("advanced setup hint is missing")
}

func TestGuidedLoginFitsNarrowTerminal(t *testing.T) {
	const width, height = 32, 10
	m := NewLogin(false)
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	for _, email := range []string{"", "ana@gmail.com", "ana@icloud.com", "ana@outlook.com", "ana@instituto.example"} {
		m.inputs[inputEmail].SetValue(email)
		m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
		view := m.View().Content
		rows := strings.Split(view, "\n")
		if len(rows) > height {
			t.Fatalf("view for %q has %d rows, want at most %d", email, len(rows), height)
		}
		for _, row := range rows {
			if columns := ansi.StringWidth(row); columns > width {
				t.Fatalf("view for %q has a %d-column row, want at most %d", email, columns, width)
			}
		}
		m.returnToEmail()
	}
}
